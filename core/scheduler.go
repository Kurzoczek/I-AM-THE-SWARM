package main

// Scheduler – działa na urządzeniu, które jest akurat koordynatorem.
// Przydziela zadania, pilnuje dzierżaw, przenosi pracę po zniknięciu urządzenia,
// stosuje modele zapasowe i dzielenie modelu, dobiera „radę” głosujących.

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Scheduler struct {
	cl           *Cluster
	mu           sync.Mutex
	lastProgress map[string]time.Time
	online       map[string]bool
	pausedNoted  map[string]string
	lastVoters   time.Time
	lastTransfer time.Time
	betterSince  map[string]time.Time
	blockedSince map[string]time.Time
	leaderSince  time.Time
}

func newScheduler(cl *Cluster) *Scheduler {
	return &Scheduler{cl: cl, lastProgress: map[string]time.Time{}, online: map[string]bool{}, pausedNoted: map[string]string{}, betterSince: map[string]time.Time{}, blockedSince: map[string]time.Time{}}
}

func (s *Scheduler) Run() {
	t := time.NewTicker(interval("schedule"))
	defer t.Stop()
	for range t.C {
		t.Reset(interval("schedule"))
		if !s.cl.IsLeader() {
			s.mu.Lock()
			s.leaderSince = time.Time{}
			s.mu.Unlock()
			continue
		}
		s.tick()
	}
}

func (s *Scheduler) touch(job string) {
	s.mu.Lock()
	s.lastProgress[job] = time.Now()
	s.mu.Unlock()
}

type schedAction func(st *State)

func (s *Scheduler) tick() {
	since := s.cl.LeaderSince()
	s.mu.Lock()
	if !s.leaderSince.Equal(since) {
		// nowa kadencja: dajemy wszystkim chwilę na zgłoszenie się, dzierżawy liczymy od nowa
		s.leaderSince = since
		s.lastProgress = map[string]time.Time{}
		s.online = map[string]bool{}
	}
	s.mu.Unlock()
	reports := s.cl.Reports()
	grace := time.Since(since) < 8*time.Second
	alive := func(id string) bool {
		r := reports[id]
		if r == nil {
			return false
		}
		return time.Since(r.ReceivedAt) < 7*time.Second || (grace && time.Since(r.ReceivedAt) < 20*time.Second)
	}

	var actions []schedAction
	s.cl.View(func(st *State) {
		actions = append(actions, s.nodeEvents(st, reports, alive, grace)...)
		actions = append(actions, s.jobs(st, reports, alive, grace)...)
		if !grace {
			actions = append(actions, s.routines(st)...)
		}
		if time.Since(s.lastVoters) > 5*time.Second && !grace {
			s.lastVoters = time.Now()
			if a := s.voters(st, reports, alive); a != nil {
				actions = append(actions, a)
			}
		}
	})
	s.maybeTransfer(reports, alive, grace)
	if len(actions) > 0 {
		s.cl.Apply(func(st *State) {
			for _, a := range actions {
				a(st)
			}
			st.pruneJobs()
			st.pruneTombs()
			st.pruneWake()
		})
	}
}

func (s *Scheduler) nodeEvents(st *State, reports map[string]*Report, alive func(string) bool, grace bool) []schedAction {
	var out []schedAction
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, n := range st.Nodes {
		a := alive(id)
		prev, known := s.online[id]
		s.online[id] = a
		if !known {
			continue
		}
		if prev != a && !grace {
			name := n.Name
			if a {
				nid := id
				out = append(out, func(st *State) {
					st.addEvent("ok", "Urządzenie "+name+" jest znowu dostępne")
					delete(st.WakeRequests, nid)
				})
			} else {
				out = append(out, func(st *State) { st.addEvent("warn", "Urządzenie "+name+" rozłączone") })
			}
		}
		// aktualizacja nazwy/adresu z raportu
		if r := reports[id]; r != nil && a && (r.Name != n.Name || r.HTTP != n.HTTP || (r.MAC != "" && r.MAC != n.MAC)) {
			nid, nm, h, mac := id, r.Name, r.HTTP, r.MAC
			out = append(out, func(st *State) {
				if x := st.Nodes[nid]; x != nil {
					x.Name, x.HTTP = nm, h
					if mac != "" {
						x.MAC = mac
					}
				}
			})
		}
	}
	return out
}

// busyCounts – how many running jobs use each device (as the main device or as an RPC helper).
// Computed once per scheduler round instead of scanning all jobs for every comparison.
func busyCounts(st *State, reports map[string]*Report) map[string]int {
	busy := map[string]int{}
	for _, j := range st.Jobs {
		if j.Status != "running" {
			continue
		}
		busy[j.Node]++
		for i, id := range rpcOwners(j, reports) {
			if id != "" && id != j.Node && !containsStr(j.RPC[:i], j.RPC[i]) {
				busy[id]++
			}
		}
	}
	return busy
}

func containsStr(l []string, x string) bool {
	for _, v := range l {
		if v == x {
			return true
		}
	}
	return false
}

func nodeScore(r *Report, loaded bool, busy int) float64 {
	b := 10.0
	if r.Bench != nil && r.Bench.Score > 0 {
		b = r.Bench.Score
	}
	sc := b * (0.5 + r.Suitability)
	if loaded {
		sc *= 3 // bez przeładowywania modelu
	}
	if r.Metrics.CPUPercent >= 0 {
		sc *= 1 - r.Metrics.CPUPercent/250
	}
	return sc / float64(1+busy)
}

// Memory a model needs on one device: file size × factor + fixed overhead (context, buffers).
const (
	modelRAMFactor   = 1.15
	modelRAMOverhead = 256 << 20
	// a model split between devices needs a bit more (per-device buffers)
	shardRAMFactor   = 1.2
	shardRAMOverhead = 512 << 20
)

// modelFits – does a model file of the given size fit into room bytes.
func modelFits(size int64, room uint64) bool {
	return uint64(float64(size)*modelRAMFactor)+modelRAMOverhead <= room
}

type pickResult struct {
	node, model, note, tool string
	rpc                     []string
	split                   []float64
}

// pickCtx – everything pick() needs about the current round; built once per round.
type pickCtx struct {
	samples  map[sampleKey]speedSample
	st       *State
	reports  map[string]*Report // reports with the reservations of this round applied
	alive    func(string) bool
	busy     map[string]int
	purposes map[string][]string // cache of modelPurposes for this round
}

func newPickCtx(st *State, reports map[string]*Report, alive func(string) bool) *pickCtx {
	return &pickCtx{st: st, reports: reports, alive: alive, busy: busyCounts(st, reports), purposes: map[string][]string{}}
}

func (c *pickCtx) purposesOf(model string) []string {
	ps, ok := c.purposes[model]
	if !ok {
		ps = modelPurposes(model, c.st.Settings.ModelPurposes)
		c.purposes[model] = ps
	}
	return ps
}

// candidates – devices that are alive, accept work and have a free slot.
func (c *pickCtx) candidates() []candRef {
	var cands []candRef
	for id := range c.st.Nodes {
		r := c.reports[id]
		if r == nil || !c.alive(id) || !r.Accepting {
			continue
		}
		if c.busy[id] >= maxInt(1, r.Slots) {
			continue
		}
		cands = append(cands, candRef{id, r})
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].id < cands[j].id })
	return cands
}

// withNote joins a scheduling note with an extra remark ("a; b").
func withNote(note, extra string) string {
	if note == "" {
		return extra
	}
	return note + "; " + extra
}

// pick – chooses a device (and model or tool) for a job; returns the reason when nothing fits.
func (s *Scheduler) pick(st *State, j *Job, reports map[string]*Report, alive func(string) bool, degradeOK bool) (pickResult, string) {
	return s.pickWith(newPickCtx(st, reports, alive), j, degradeOK)
}

func (s *Scheduler) pickWith(c *pickCtx, j *Job, degradeOK bool) (pickResult, string) {
	cands := c.candidates()
	if len(cands) == 0 {
		return pickResult{}, "wszystkie urządzenia zajęte lub niedostępne"
	}
	if j.Kind == "tool" {
		return c.pickTool(cands, j, degradeOK)
	}
	return s.pickChat(c, cands, j, degradeOK)
}

// pickTool – the best device with the tool; then one where it fits with swap; then (after waiting)
// another tool with the same purpose.
func (c *pickCtx) pickTool(cands []candRef, j *Job, degradeOK bool) (pickResult, string) {
	best, bs := "", -1.0
	missing := ""
	for _, cd := range cands {
		for _, t := range cd.r.Tools {
			if t.Name == j.Tool && t.Missing != "" {
				missing = t.Missing
				continue
			}
			if t.Name == j.Tool && (t.MinRAMMB == 0 || cd.r.RAMBudget>>20 >= uint64(t.MinRAMMB)) {
				if sc := c.score(cd.id, ModelInfo{}, false); sc > bs {
					best, bs = cd.id, sc
				}
			}
		}
	}
	if best != "" {
		return pickResult{node: best}, ""
	}
	// za mało RAM – urządzenie, na którym narzędzie zmieści się razem ze swapem (wolniej)
	for _, cd := range cands {
		for _, t := range cd.r.Tools {
			if t.Name == j.Tool && t.Missing == "" && t.MinRAMMB > 0 && (cd.r.RAMBudget+cd.r.SwapBudget)>>20 >= uint64(t.MinRAMMB) {
				if sc := c.score(cd.id, ModelInfo{}, false); sc > bs {
					best, bs = cd.id, sc
				}
			}
		}
	}
	if best != "" {
		return pickResult{node: best, note: "za mało RAM – korzysta ze swapu (wolniej)"}, ""
	}
	missingMsg := "brakuje programu " + missing + " na urządzeniach z tym narzędziem – zainstaluj go w Narzędzia → Programy; zadanie poczeka"
	if !degradeOK {
		if missing != "" {
			return pickResult{}, missingMsg
		}
		return pickResult{}, "czekam na urządzenie z narzędziem „" + j.Tool + "”, potem zastępstwo"
	}
	// zastępstwo: inne narzędzie o tym samym przeznaczeniu (najpierw „najmocniejsze”)
	purpose := c.toolPurpose(j.Tool)
	if purpose == "" || purpose == "other" {
		return pickResult{}, "brak wolnego urządzenia z narzędziem „" + j.Tool + "”"
	}
	alt, altNode, altRAM := "", "", -1
	for _, cd := range cands {
		for _, t := range cd.r.Tools {
			if t.Purpose == purpose && t.Name != j.Tool && t.Missing == "" && (t.MinRAMMB == 0 || cd.r.RAMBudget>>20 >= uint64(t.MinRAMMB)) && t.MinRAMMB > altRAM {
				alt, altNode, altRAM = t.Name, cd.id, t.MinRAMMB
			}
		}
	}
	if alt == "" {
		if missing != "" {
			return pickResult{}, missingMsg
		}
		return pickResult{}, "brak urządzenia z narzędziem do: " + purposeName(purpose)
	}
	return pickResult{node: altNode, tool: alt, note: "zastępstwo: " + alt + " zamiast " + j.Tool}, ""
}

// toolPurpose – the purpose of a tool as reported by any device.
func (c *pickCtx) toolPurpose(tool string) string {
	purpose := ""
	for _, r := range c.reports {
		for _, t := range r.Tools {
			if t.Name == tool && t.Purpose != "" {
				purpose = t.Purpose
			}
		}
	}
	return purpose
}

// pickChat – a device and model for a chat job: model cluster, then the wanted model (or the best
// automatic choice), and after waiting smaller models ("ladder").
func (s *Scheduler) pickChat(c *pickCtx, cands []candRef, j *Job, degradeOK bool) (pickResult, string) {
	st := c.st
	want := j.Model
	purpose := "chat"
	if p, ok := virtualPurpose(want); ok {
		purpose, want = p, "auto"
	}
	auto := want == "" || want == "auto"
	if auto && purpose == "chat" && !(st.Settings.AllowSharding && st.Settings.ModelCluster.Enabled && st.Settings.ModelCluster.Model != "") {
		want = st.Settings.DefaultModel
		auto = want == "" || want == "auto"
	}
	// tryb „klaster modelu”: jeden duży model na wielu urządzeniach
	if mc := st.Settings.ModelCluster; st.Settings.AllowSharding && mc.Enabled && mc.Model != "" && (want == mc.Model || (auto && purpose == "chat")) {
		return s.pickModelCluster(c, cands, mc, purpose, degradeOK)
	}
	var models []string
	if auto {
		var why string
		if models, why = c.autoModels(cands, purpose); len(models) == 0 {
			return pickResult{}, why
		}
	} else {
		models = []string{want}
	}
	for i, model := range models {
		note := ""
		if i > 0 {
			note = fmt.Sprintf("wariant zapasowy: %s zamiast %s", model, models[0])
		}
		if res, ok := c.placeModel(cands, model, note); ok {
			return res, ""
		}
	}
	if !auto {
		if !degradeOK {
			return pickResult{}, "czekam na mocniejsze urządzenia dla „" + want + "”, potem mniejszy model"
		}
		return s.ladder(c, cands, want, purpose)
	}
	return pickResult{}, "brak urządzenia, na którym zmieści się „" + models[0] + "”"
}

func (s *Scheduler) pickModelCluster(c *pickCtx, cands []candRef, mc ModelCluster, purpose string, degradeOK bool) (pickResult, string) {
	plan := previewCluster(c.st, availableReports(c.reports, c.busy), c.alive, mc.Model, mc.Head, mc.Workers, mc.Force)
	if plan.OK {
		if r := c.reports[plan.Head]; r != nil && r.Accepting && c.busy[plan.Head] < maxInt(1, r.Slots) {
			return pickResult{node: plan.Head, model: mc.Model, rpc: plan.Endpoints, split: plan.Split,
				note: fmt.Sprintf("klaster modelu: %d urządzeń", len(plan.Devices))}, ""
		}
		if !degradeOK {
			return pickResult{}, "urządzenie główne klastra jest zajęte"
		}
	}
	if c.st.Settings.Compute.Mode == "manual" {
		return pickResult{}, "ręczny podział: " + firstNonEmpty(plan.Reason, "urządzenie zajęte")
	}
	if !degradeOK {
		return pickResult{}, "czekam na mocniejsze urządzenia (klaster modelu: " + plan.Reason + "), potem mniejszy model"
	}
	fallback, reason := s.ladder(c, cands, mc.Model, purpose)
	if fallback.node == "" && plan.Reason != "" {
		reason = "klaster modelu: " + plan.Reason
	}
	return fallback, reason
}

// autoMinTokS – "auto" prefers models expected to answer at least this fast (from the device test).
const autoMinTokS = 2.0

// autoModels – models to try for "auto": loaded first, then the largest that fits in RAM;
// when none fits, a second pass with swap (smallest first).
func (c *pickCtx) autoModels(cands []candRef, purpose string) ([]string, string) {
	// obrazy: lokalny model musi mieć projektor (mmproj) – sama nazwa „vision” nie wystarczy
	matching := func(m ModelInfo) bool {
		if purpose == "vision" && m.Source == "local" {
			return m.Vision
		}
		return hasPurpose(c.purposesOf(m.Name), purpose)
	}
	anyMatch := false
	for _, cd := range cands {
		for _, m := range cd.r.Models {
			if matching(m) {
				anyMatch = true
			}
		}
	}
	if purpose == "vision" && !anyMatch {
		return nil, "żaden model w roju nie rozumie obrazów – pobierz model multimodalny razem z plikiem mmproj (Modele → Modele multimodalne)"
	}
	type modelChoice struct {
		name   string
		size   int64
		loaded bool
		fast   bool // fast enough on at least one device where it fits (or speed unknown)
	}
	collect := func(withSwap bool) []modelChoice {
		seen := map[string]modelChoice{}
		for _, cd := range cands {
			room := cd.r.RAMBudget
			if withSwap {
				room += cd.r.SwapBudget
			}
			for _, m := range cd.r.Models {
				if m.Source == "local" && !modelFits(m.Size, room) {
					continue
				}
				if anyMatch && !matching(m) {
					continue
				}
				if purpose != "embedding" && hasPurpose(c.purposesOf(m.Name), "embedding") {
					continue
				}
				x := seen[m.Name]
				tokS := estTokS(cd.r.Bench, m)
				x.name, x.size, x.loaded, x.fast = m.Name, m.Size, x.loaded || m.Loaded, x.fast || tokS == 0 || tokS >= autoMinTokS
				seen[m.Name] = x
			}
		}
		all := make([]modelChoice, 0, len(seen))
		for _, v := range seen {
			all = append(all, v)
		}
		return all
	}
	withSwap := false
	all := collect(false)
	if len(all) == 0 {
		withSwap = true
		all = collect(true)
	}
	sort.Slice(all, func(a, b int) bool {
		if all[a].loaded != all[b].loaded {
			return all[a].loaded
		}
		if withSwap {
			return all[a].size < all[b].size
		}
		if all[a].fast != all[b].fast { // a big dense model crawling at 1 tok/s loses to a MoE or smaller one
			return all[a].fast
		}
		return all[a].size > all[b].size
	})
	models := make([]string, 0, len(all))
	for _, m := range all {
		models = append(models, m.name)
	}
	if len(models) == 0 {
		return nil, "żadne dostępne urządzenie nie ma modelu, który się zmieści"
	}
	return models, ""
}

// placeModel – where to run one model: a device that already has it split in memory, the best
// device where it fits, a split between devices (llama.cpp RPC), or a device with swap.
func (c *pickCtx) placeModel(cands []candRef, model, note string) (pickResult, bool) {
	best, bs := "", -1.0
	var headForShard *candRef
	var headSize int64
	var reuse *candRef // urządzenie, które ten model już ma w pamięci (albo właśnie wczytuje) podzielony z innymi
	for i := range cands {
		cd := &cands[i]
		inMem := cd.r.LoadedModel == model || cd.r.LoadingModel == model
		if inMem && len(cd.r.RPCUse) > 0 && !c.validLayout(cd.id, cd.r.RPCUse) {
			continue
		}
		if inMem && len(cd.r.RPCUse) > 0 && (reuse == nil || cd.r.LoadedModel == model) {
			reuse = cd
		}
		for _, m := range cd.r.Models {
			if m.Name != model {
				continue
			}
			here := (m.Loaded || cd.r.LoadingModel == model) && len(cd.r.RPCUse) == 0 // cały model w pamięci tego urządzenia
			if m.Source != "local" || here || modelFits(m.Size, cd.r.RAMBudget) {
				if sc := c.score(cd.id, m, here); sc > bs {
					best, bs = cd.id, sc
				}
			} else if m.Source == "local" && (headForShard == nil || cd.r.RAMBudget > headForShard.r.RAMBudget) {
				headForShard, headSize = cd, m.Size
			}
		}
	}
	sharding := c.st.Settings.AllowSharding
	// model już jest (albo właśnie się wczytuje) w pamięci kilku urządzeń – zadanie idzie tam, z tym samym
	// podziałem, zamiast wczytywać go od nowa
	if reuse != nil && sharding {
		extra := fmt.Sprintf("model podzielony na %d urządzenia (już w pamięci)", len(reuse.r.RPCUse)+1)
		if reuse.r.LoadingModel == model {
			extra = fmt.Sprintf("czeka na wczytanie modelu na %s (%d%%)", reuse.r.Name, reuse.r.LoadingPct)
		}
		return pickResult{node: reuse.id, model: model, rpc: append([]string(nil), reuse.r.RPCUse...), split: append([]float64(nil), reuse.r.RPCSplit...), note: withNote(note, extra)}, true
	}
	if best != "" {
		return pickResult{node: best, model: model, note: note}, true
	}
	if headForShard != nil && sharding {
		if rpc := c.shardHelpers(cands, headForShard, headSize); rpc != nil {
			return pickResult{node: headForShard.id, model: model, rpc: rpc,
				note: withNote(note, fmt.Sprintf("model podzielony na %d urządzenia", len(rpc)+1))}, true
		}
	}
	// za mało RAM nawet po podzieleniu – urządzenie, na którym model zmieści się razem ze swapem
	// (model jest czytany z pliku – mmap – więc system dociąga jego części z dysku; wolniej)
	swapBest, swapScore := "", -1.0
	for _, cd := range cands {
		for _, m := range cd.r.Models {
			if m.Name == model && m.Source == "local" && cd.r.SwapBudget > 0 && modelFits(m.Size, cd.r.RAMBudget+cd.r.SwapBudget) {
				if sc := c.score(cd.id, m, false) + float64(cd.r.RAMBudget>>30); sc > swapScore {
					swapBest, swapScore = cd.id, sc
				}
			}
		}
	}
	if swapBest != "" {
		return pickResult{node: swapBest, model: model, note: withNote(note, "za mało RAM – model korzysta ze swapu (wolniej)")}, true
	}
	return pickResult{}, false
}

// shardHelpers – rpc-servers that, together with the head device, give enough memory for the
// model (largest first); nil when even all of them are not enough.
func (c *pickCtx) shardHelpers(cands []candRef, head *candRef, size int64) []string {
	need := uint64(float64(size)*shardRAMFactor) + shardRAMOverhead
	have := head.r.RAMBudget
	type helper struct {
		addr string
		mem  uint64
		id   string
	}
	var helpers []helper
	for _, cd := range cands {
		if cd.id == head.id || cd.r.RPC == "" || cd.r.RPCMemMB <= 0 {
			continue
		}
		mem := min(cd.r.RAMBudget, uint64(cd.r.RPCMemMB)<<20)
		if cd.r.Metrics.RAMTotal > 0 || cd.r.Metrics.RAMAvail > 0 {
			mem = min(mem, cd.r.Metrics.RAMAvail)
		}
		if mem > clusterPerDevice {
			helpers = append(helpers, helper{cd.r.RPC, mem - clusterPerDevice, cd.id})
		}
	}
	sort.SliceStable(helpers, func(i, j int) bool {
		a, b := helpers[i], helpers[j]
		return c.score(a.id, ModelInfo{Name: "rpc"}, false)/(1+head.r.RTT[a.id]/50) > c.score(b.id, ModelInfo{Name: "rpc"}, false)/(1+head.r.RTT[b.id]/50)
	})
	var chosen []string
	for _, h := range helpers {
		if have >= need {
			break
		}
		chosen = append(chosen, h.addr)
		have += h.mem
	}
	if have >= need && len(chosen) > 0 {
		return chosen
	}
	return nil
}

// ladder – „drabina”: modele zapasowe z ustawień, potem coraz mniejsze modele tego samego
// przeznaczenia, które mieszczą się na dostępnych urządzeniach (na końcu model awaryjny).
func (s *Scheduler) ladder(c *pickCtx, cands []candRef, primary, purpose string) (pickResult, string) {
	st := c.st
	type opt struct {
		name string
		size int64
	}
	seen := map[string]bool{primary: true}
	var order []string
	for _, f := range st.Settings.Fallbacks[primary] {
		if !seen[f] {
			seen[f] = true
			order = append(order, f)
		}
	}
	var rest []opt
	for _, cd := range cands {
		for _, m := range cd.r.Models {
			if seen[m.Name] {
				continue
			}
			ps := c.purposesOf(m.Name)
			if hasPurpose(ps, "embedding") || !(hasPurpose(ps, purpose) || purpose == "chat" || purpose == "code") {
				continue
			}
			seen[m.Name] = true
			rest = append(rest, opt{m.Name, m.Size})
		}
	}
	sort.Slice(rest, func(a, b int) bool { return rest[a].size > rest[b].size })
	for _, o := range rest {
		order = append(order, o.name)
	}
	for _, model := range order {
		if best := c.bestFit(cands, model); best != "" {
			note := "mniejszy model: " + model + " zamiast " + primary
			if model == st.Settings.EmergencyModel.Name {
				note = "model awaryjny: " + model + " (mocniejsze urządzenia niedostępne)"
			}
			return pickResult{node: best, model: model, note: note}, ""
		}
	}
	return pickResult{}, "żadne dostępne urządzenie nie ma modelu, który się zmieści – czekam"
}

// bestFit – the best device on which the whole model fits (or already is in memory).
func (c *pickCtx) bestFit(cands []candRef, model string) string {
	best, bs := "", -1.0
	for _, cd := range cands {
		for _, m := range cd.r.Models {
			if m.Name != model {
				continue
			}
			here := (m.Loaded || cd.r.LoadingModel == model) && len(cd.r.RPCUse) == 0
			if m.Source != "local" || here || modelFits(m.Size, cd.r.RAMBudget) {
				if sc := c.score(cd.id, m, here); sc > bs {
					best, bs = cd.id, sc
				}
			}
		}
	}
	return best
}

// Leases: a running job that reports no progress for this long is moved to another device.
const (
	chatLease      = 60 * time.Second
	toolLease      = 150 * time.Second
	maxJobAttempts = 6
)

// jobs – one scheduler round over active jobs (oldest first): requeues running jobs whose device
// vanished or stopped reporting progress, and assigns queued/paused jobs to devices.
func (s *Scheduler) jobs(st *State, reports map[string]*Report, alive func(string) bool, grace bool) []schedAction {
	var out []schedAction
	now := time.Now()
	list := activeJobs(st)
	r := &round{ctx: newPickCtx(st, reports, alive), orig: reports, reserved: map[string]int{}}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, j := range list {
		var a schedAction
		switch j.Status {
		case "running":
			a = s.checkLease(st, j, alive, grace, now, reports)
		case "queued", "paused":
			if grace {
				continue
			}
			a = s.assign(r, j, now)
		}
		if a != nil {
			out = append(out, a)
		}
	}
	return out
}

// activeJobs – running, queued and paused jobs, oldest first (finished jobs need no work).
func activeJobs(st *State) []*Job {
	var list []*Job
	for _, j := range st.Jobs {
		switch j.Status {
		case "running", "queued", "paused":
			list = append(list, j)
		}
	}
	sort.Slice(list, func(a, b int) bool { return list[a].Created.Before(list[b].Created) })
	return list
}

// round – state shared by the jobs assigned in one scheduler round.
type round struct {
	ctx        *pickCtx
	orig       map[string]*Report
	reserved   map[string]int // jobs assigned to each device in this round
	viewCopied bool
}

// reserve – later jobs of this round see one free slot less on the device.
func (r *round) reserve(node string) {
	r.reserved[node]++
	o := r.orig[node]
	if o == nil {
		return
	}
	if !r.viewCopied {
		r.ctx.reports, r.viewCopied = cloneReportMap(r.orig), true
	}
	r.ctx.reports[node] = withReservedSlots(o, r.reserved[node])
}

// checkLease – requeue a running job whose device is gone or silent for longer than its lease.
func (s *Scheduler) checkLease(st *State, j *Job, alive func(string) bool, grace bool, now time.Time, snapshots ...map[string]*Report) schedAction {
	id, assignment := j.ID, j.Lease
	lp, ok := s.lastProgress[id]
	if !ok {
		s.lastProgress[id] = now
		lp = now
	}
	lease := chatLease
	if j.Kind == "tool" {
		lease = toolLease
	}
	reason := ""
	if !grace && !alive(j.Node) {
		reason = "urządzenie " + st.nodeName(j.Node) + " rozłączone"
	} else if now.Sub(lp) > lease {
		reason = "brak postępu od " + st.nodeName(j.Node)
	}
	if !grace && reason == "" && len(snapshots) > 0 && len(j.RPC) > 0 {
		reason = lostHelper(st, j, snapshots[0], alive)
	}
	if reason == "" {
		return nil
	}
	delete(s.lastProgress, id)
	return func(st *State) {
		x := st.Jobs[id]
		if x == nil || x.Status != "running" || x.Lease != assignment {
			return
		}
		x.Attempts++
		x.Updated = time.Now()
		if x.Warmup {
			x.Status, x.Error, x.Finished = "failed", reason, now
			st.addEvent("warn", "Przerwano ładowanie modelu "+x.Model+" bez ponawiania: "+reason)
			return
		}
		if x.Attempts > maxJobAttempts {
			x.Finished = now
			x.Status, x.Error = "failed", "zbyt wiele prób: "+reason
			st.addEvent("error", "Zadanie „"+x.Title+"” przerwane: "+reason)
			return
		}
		x.Status, x.Node, x.RPC, x.Split, x.RPCNodes = "queued", "", nil, nil, nil
		x.Note = "przeniesione: " + reason
		st.addEvent("warn", "Zadanie „"+x.Title+"” przenoszone ("+reason+"), postęp zachowany")
	}
}

// assign – pick a device for a waiting job; after DegradeWaitSec of waiting smaller models or
// substitute tools are allowed (unless the job is strict).
func (s *Scheduler) assign(r *round, j *Job, now time.Time) schedAction {
	id := j.ID
	wait := r.ctx.st.Settings.DegradeWaitSec
	if j.WaitSec > 0 {
		wait = j.WaitSec
	}
	since, blocked := s.blockedSince[id]
	degradeOK := !j.Strict && blocked && now.Sub(since) >= time.Duration(wait)*time.Second
	res, why := s.pickWith(r.ctx, j, degradeOK)
	if res.node == "" {
		if !blocked {
			s.blockedSince[id] = now
		}
		if j.Strict {
			why += " (tylko pełny model – czekam do skutku)"
		}
		if j.Status == "paused" && s.pausedNoted[id] == why {
			return nil // already paused for the same reason
		}
		s.pausedNoted[id] = why
		return func(st *State) {
			x := st.Jobs[id]
			if x == nil || (x.Status != "queued" && x.Status != "paused") {
				return
			}
			if x.Status != "paused" {
				st.addEvent("warn", "Zadanie „"+x.Title+"” czeka: "+why)
			}
			x.Status, x.Note, x.Updated = "paused", "czeka: "+why, time.Now()
		}
	}
	delete(s.pausedNoted, id)
	delete(s.blockedSince, id)
	owners := rpcOwners(&Job{RPC: res.rpc}, r.orig)
	lease := ""
	if host := r.orig[res.node]; host != nil && host.LeaseAware {
		lease = newID()
	}
	r.reserve(res.node)
	for i, owner := range owners {
		if owner != "" && owner != res.node && !containsStr(owners[:i], owner) {
			r.reserve(owner)
		}
	}
	s.lastProgress[id] = now
	return func(st *State) {
		x := st.Jobs[id]
		if x == nil || (x.Status != "queued" && x.Status != "paused") {
			return
		}
		x.Lease, x.RPCNodes = lease, owners
		x.Status, x.Node, x.RPC, x.Split = "running", res.node, res.rpc, res.split
		if res.model != "" {
			x.RunModel = res.model
		}
		if res.tool != "" {
			x.Tool = res.tool
		}
		if x.Started.IsZero() {
			x.Started = time.Now()
		}
		x.Updated = time.Now()
		x.History = append(x.History, res.node)
		x.Note = res.note
		msg := "Zadanie „" + x.Title + "” → " + st.nodeName(res.node)
		if res.note != "" {
			msg += " (" + res.note + ")"
		}
		st.addEvent("info", msg)
	}
}

// cloneReportMap – a shallow copy of the reports map (reports themselves are shared).
func cloneReportMap(reports map[string]*Report) map[string]*Report {
	out := make(map[string]*Report, len(reports))
	for k, v := range reports {
		out[k] = v
	}
	return out
}

// withReservedSlots – a copy of the report with n slots taken by this round's assignments.
func withReservedSlots(r *Report, n int) *Report {
	c := *r
	c.Slots = r.Slots - n
	if c.Slots <= 0 {
		c.Accepting = false
	}
	return &c
}

// voters – dobiera do MaxVoters najstabilniejszych urządzeń (liczba nieparzysta).
func (s *Scheduler) voters(st *State, reports map[string]*Report, alive func(string) bool) schedAction {
	self := s.cl.self.ID
	type cand struct {
		id string
		sc float64
	}
	var elig []cand
	for id := range st.Nodes {
		r := reports[id]
		if r == nil || !alive(id) || !r.Limits.AllowCoordinator {
			continue
		}
		elig = append(elig, cand{id, r.Suitability})
	}
	sort.Slice(elig, func(a, b int) bool { return elig[a].sc > elig[b].sc })
	want := minInt(maxInt(1, st.Settings.MaxVoters), len(elig))
	if want%2 == 0 && want > 1 {
		want--
	}
	cur := append([]string(nil), st.Voters...)
	// 1) usuń jednego martwego głosującego
	for _, v := range cur {
		if v != self && !alive(v) {
			dead := v
			return func(st *State) {
				st.Voters = removeStr(st.Voters, dead)
				st.addEvent("info", "Rada koordynatorów: "+votersNames(st))
			}
		}
	}
	// 2) dodaj najlepszego brakującego
	if len(cur) < want {
		for _, c := range elig {
			if !containsStr(cur, c.id) {
				add := c.id
				// dodajemy parami, by liczba była nieparzysta
				var add2 string
				if (len(cur)+1)%2 == 0 {
					for _, c2 := range elig {
						if c2.id != add && !containsStr(cur, c2.id) {
							add2 = c2.id
							break
						}
					}
					if add2 == "" {
						break
					}
				}
				return func(st *State) {
					st.Voters = append(st.Voters, add)
					if add2 != "" {
						st.Voters = append(st.Voters, add2)
					}
					st.addEvent("info", "Rada koordynatorów: "+votersNames(st))
				}
			}
		}
	}
	// 3) za dużo (lub parzyście) – usuń najsłabszego (nie siebie)
	if len(cur) > want || (len(cur)%2 == 0 && len(cur) > 1) {
		worst, ws := "", 2.0
		for _, v := range cur {
			if v == self {
				continue
			}
			sc := 0.0
			if r := reports[v]; r != nil {
				sc = r.Suitability
			}
			if sc < ws {
				worst, ws = v, sc
			}
		}
		if worst != "" {
			w := worst
			return func(st *State) {
				st.Voters = removeStr(st.Voters, w)
				st.addEvent("info", "Rada koordynatorów: "+votersNames(st))
			}
		}
	}
	return nil
}

func removeStr(l []string, x string) []string {
	var out []string
	for _, v := range l {
		if v != x {
			out = append(out, v)
		}
	}
	return out
}

func votersNames(st *State) string {
	var n []string
	for _, v := range st.Voters {
		n = append(n, st.nodeName(v))
	}
	return strings.Join(n, ", ")
}

// ---------- operacje wykonywane u koordynatora ----------

func (s *Scheduler) onProgress(p progressReq) int {
	code := 200
	s.cl.View(func(st *State) {
		j := st.Jobs[p.Job]
		if j == nil || j.Node != p.Node || j.Status != "running" || j.Lease != p.Lease {
			code = 409
		}
	})
	if code != 200 {
		return code
	}
	s.touch(p.Job)
	s.cl.Apply(func(st *State) {
		j := st.Jobs[p.Job]
		if j == nil || j.Node != p.Node || j.Status != "running" || j.Lease != p.Lease {
			return
		}
		if j.Kind == "chat" && len(p.Partial) >= len(j.Partial) {
			j.Partial = p.Partial
		}
		if len(p.Thinking) > len(j.Thinking) {
			j.Thinking = p.Thinking
		}
		// wczytywanie modelu – w Zdarzeniach start, co 25% i koniec (nie co 10 s)
		if strings.HasPrefix(p.Note, "wczytuję model") || strings.HasPrefix(p.Note, "wczytano model") {
			oldB, newB := loadBucket(j.Note), loadBucket(p.Note)
			if strings.HasPrefix(p.Note, "wczytano") || !strings.HasPrefix(j.Note, "wczytuję model") || newB != oldB {
				st.addEvent("info", st.nodeName(p.Node)+": "+p.Note+" (zadanie „"+j.Title+"”)")
			}
		}
		if p.Log != "" {
			j.Log = p.Log
		}
		if p.Progress > 0 {
			j.Progress = p.Progress
		}
		if p.Note != "" {
			j.Note = p.Note
		}
		j.Updated = time.Now()
	})
	return 200
}

func (s *Scheduler) onDone(d doneReq) (int, uint64) {
	code := 200
	s.cl.View(func(st *State) {
		j := st.Jobs[d.Job]
		if j == nil || j.Node != d.Node || j.Status != "running" || j.Lease != d.Lease {
			code = 409
		}
	})
	if code != 200 {
		return code, 0
	}
	s.mu.Lock()
	delete(s.lastProgress, d.Job)
	s.mu.Unlock()
	v, _ := s.cl.Apply(func(st *State) {
		j := st.Jobs[d.Job]
		if j == nil || j.Node != d.Node || j.Status != "running" || j.Lease != d.Lease {
			return
		}
		j.Updated = time.Now()
		if d.Log != "" {
			j.Log = d.Log
		}
		if d.Error != "" {
			j.Attempts++
			if d.Retry && !j.Warmup && j.Attempts <= maxJobAttempts {
				st.addEvent("warn", "Zadanie „"+j.Title+"” – błąd na "+st.nodeName(d.Node)+", ponawiam: "+shorten(d.Error, 160))
				j.Status, j.Node, j.RPC, j.Split, j.RPCNodes, j.Note = "queued", "", nil, nil, nil, "ponowienie po błędzie: "+shorten(d.Error, 200)
				return
			}
			j.Status, j.Error, j.Finished = "failed", d.Error, time.Now()
			st.addEvent("error", "Zadanie „"+j.Title+"” nieudane: "+shorten(d.Error, 200))
			return
		}
		j.Status, j.Result, j.Finish, j.Finished, j.Progress = "done", d.Result, d.Finish, time.Now(), 100
		if len(d.Thinking) > len(j.Thinking) {
			j.Thinking = d.Thinking
		}
		j.Ctx, j.Tokens, j.Speed = d.Ctx, d.Tokens, d.Speed
		if j.Kind == "chat" {
			j.Partial = ""
		}
		target := j.SaveTo
		if target == "" {
			target = st.Settings.OutputPolicy
		}
		var targets []string
		switch target {
		case "worker", "":
		case "origin":
			if j.Origin != "" && j.Origin != d.Node {
				targets = []string{j.Origin}
			}
		case "node":
			if st.Settings.OutputNode != "" && st.Settings.OutputNode != d.Node {
				targets = []string{st.Settings.OutputNode}
			}
		default:
			if st.Nodes[target] != nil && target != d.Node {
				targets = []string{target}
			}
		}
		for _, f := range d.Files {
			fid := newID()
			st.Files[fid] = &FileEntry{ID: fid, Name: f.Name, Job: j.ID, Kind: "output", Size: f.Size,
				Replicas: []string{d.Node}, Paths: map[string]string{d.Node: f.Path}, Targets: targets, Created: time.Now()}
			j.Files = append(j.Files, fid)
		}
		msg := "Zadanie „" + j.Title + "” zakończone na " + st.nodeName(d.Node)
		if len(d.Files) > 0 {
			msg += fmt.Sprintf(" (%d plików)", len(d.Files))
		}
		st.addEvent("ok", msg)
	})
	return 200, v
}

func shorten(s string, n int) string {
	s = strings.TrimSpace(s)
	if len([]rune(s)) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}

// maybeTransfer – automatyczny wybór roli: jeśli w radzie jest urządzenie wyraźnie
// lepsze na koordynatora (np. PC na zasilaczu zamiast telefonu na baterii) i jest
// stabilne od minuty, przekazujemy mu rolę.
func (s *Scheduler) maybeTransfer(reports map[string]*Report, alive func(string) bool, grace bool) {
	if grace || time.Since(s.lastTransfer) < 2*time.Minute || time.Since(s.cl.LeaderSince()) < 60*time.Second {
		return
	}
	self := s.cl.self.ID
	me := reports[self]
	if me == nil {
		return
	}
	var cands []string
	isVoter := map[string]bool{}
	s.cl.View(func(st *State) {
		for id := range st.Nodes {
			cands = append(cands, id)
		}
		for _, v := range st.Voters {
			isVoter[v] = true
		}
	})
	best, bs := "", me.Suitability+0.25
	for _, v := range cands {
		r := reports[v]
		if v == self || r == nil || !alive(v) || !r.Limits.AllowCoordinator || r.Metrics.Uptime < 60 {
			continue
		}
		if r.Suitability > bs {
			best, bs = v, r.Suitability
		}
	}
	s.mu.Lock()
	if best == "" {
		s.betterSince = map[string]time.Time{}
		s.mu.Unlock()
		return
	}
	since, ok := s.betterSince[best]
	if !ok {
		s.betterSince = map[string]time.Time{best: time.Now()}
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
	if time.Since(since) < 60*time.Second {
		return
	}
	s.lastTransfer = time.Now()
	name := reports[best].Name
	s.cl.Apply(func(st *State) {
		st.addEvent("info", "Automatyczny wybór roli: koordynatorem zostanie "+name+" (lepiej się nadaje)")
	})
	go func() {
		// następca musi być w radzie, zanim przejmie rolę
		if !isVoter[best] {
			v, err := s.cl.Apply(func(st *State) {
				if !containsStr(st.Voters, best) {
					st.Voters = append(st.Voters, best)
				}
			})
			if err != nil || !s.cl.WaitCommit(v, 5*time.Second) {
				return
			}
			time.Sleep(time.Second)
		}
		s.cl.TransferTo(best)
	}()
}

// ---------- przeznaczenie modeli ----------

// Wirtualne modele API: swarm-chat, swarm-code, swarm-vision – rój dobiera właściwy model.
func virtualPurpose(model string) (string, bool) {
	m := strings.ToLower(model)
	if strings.HasPrefix(m, "swarm-") {
		return strings.TrimPrefix(m, "swarm-"), true
	}
	if strings.HasPrefix(m, "auto:") {
		return strings.TrimPrefix(m, "auto:"), true
	}
	return "", false
}

// modelPurposes – do czego nadaje się model (ręczne ustawienie albo rozpoznanie po nazwie).
func modelPurposes(name string, overrides map[string][]string) []string {
	if p, ok := overrides[name]; ok && len(p) > 0 {
		return p
	}
	n := strings.ToLower(name)
	has := func(xs ...string) bool {
		for _, x := range xs {
			if strings.Contains(n, x) {
				return true
			}
		}
		return false
	}
	switch {
	case has("embed", "bge-", "e5-", "nomic", "gte-", "minilm"):
		return []string{"embedding"}
	case has("coder", "codestral", "devstral", "starcoder", "codegemma", "codellama", "code-"):
		return []string{"code", "chat"}
	case has("-vl", "vl-", "vision", "llava", "minicpm-v", "moondream", "pixtral", "gemma-3", "gemma3", "smolvlm", "internvl", "mistral-small-3.1", "qwen2.5-omni", "omni"):
		return []string{"vision", "chat"}
	}
	return []string{"chat", "code"}
}

func hasPurpose(ps []string, p string) bool {
	for _, x := range ps {
		if x == p {
			return true
		}
	}
	return false
}

// ---------- klaster modelu (jak PrivateLM: master + pomocnicy) ----------

type ModelCluster struct {
	Force   bool     `json:"force,omitempty"`
	Enabled bool     `json:"enabled"`
	Model   string   `json:"model"`
	Head    string   `json:"head"`    // urządzenie główne (ma plik modelu); "" = wybierz samo
	Workers []string `json:"workers"` // pomocnicy; puste = wszyscy dostępni
}

type PlanDev struct {
	Weight   float64 `json:"-"`
	Rate     float64 `json:"effectiveGBs"`
	Samples  int     `json:"samples,omitempty"`
	Latency  float64 `json:"rttMs,omitempty"`
	Node     string  `json:"node"`
	Name     string  `json:"name"`
	Endpoint string  `json:"endpoint"`
	Mem      uint64  `json:"mem"`
	Speed    float64 `json:"speed"`
	Bytes    uint64  `json:"bytes"`
	Share    float64 `json:"share"`
	Head     bool    `json:"head"`
}

type ClusterPlan struct {
	Mode  string `json:"mode"`
	Reuse string `json:"reuse,omitempty"` // "loaded" or "loading": no second allocation

	OK        bool      `json:"ok"`
	Reason    string    `json:"reason,omitempty"`
	Model     string    `json:"model"`
	ModelSize int64     `json:"modelSize"`
	Need      uint64    `json:"need"`
	Total     uint64    `json:"total"`
	Head      string    `json:"head"`
	Devices   []PlanDev `json:"devices"`
	Endpoints []string  `json:"-"`
	Split     []float64 `json:"split"`
	EstTokS   float64   `json:"estTokS"`
}

// Model-cluster planning constants.
const (
	clusterSizeFactor   = 1.1       // model file → memory needed across devices
	clusterPerDevice    = 128 << 20 // extra memory per participating device
	clusterHeadReserve  = 768 << 20 // context cache and buffers kept free on the main device
	clusterMinShare     = 64 << 20  // devices with a smaller part do not take part
	clusterDefaultSpeed = 2.0       // GB/s when the device has no memory benchmark
	clusterSpeedUse     = 0.6       // part of the memory bandwidth used in practice
	clusterHopDelay     = 0.004     // seconds of Wi‑Fi delay per device and token
)

// planCluster – podział modelu wg wolnej pamięci i szybkości (szybsze urządzenia dostają więcej).
func planCluster(st *State, reports map[string]*Report, alive func(string) bool, model, head string, workers []string) ClusterPlan {
	policy := st.Settings.Compute
	p := ClusterPlan{Model: model, Mode: firstNonEmpty(policy.Mode, "auto")}
	size, headID := clusterHead(st, reports, alive, model, head)
	if headID == "" {
		p.Reason = "żadne dostępne urządzenie nie ma pliku modelu " + model
		return p
	}
	p.Head, p.ModelSize = headID, size
	if !reports[headID].Accepting {
		p.Reason = "urządzenie główne nie przyjmuje zadań"
		if reason := reports[headID].Reason; reason != "" {
			p.Reason += ": " + reason
		}
		return p
	}
	devs := clusterDevices(st, reports, alive, headID, workers)
	if len(devs) == 0 {
		p.Reason = "brak urządzeń udostępniających pamięć (rpc-server) – włącz „Udostępniaj RAM” albo dołącz pomocników kodem QR"
		return p
	}
	for _, d := range devs {
		if d.Mem >= clusterPerDevice+clusterMinShare {
			p.Total += d.Mem
		}
	}
	prepareRates(st, reports, headID, model, size, devs)
	// EnsureFull keeps a model when the RPC endpoints (including their order)
	// match. Its occupied pages are no longer in MemAvailable. Do not try to
	// reserve the same model a second time or credit its size to other models.
	if active, state := activeClusterLayout(reports[headID], model, devs); state != "" {
		p.Reuse = state
		for i := range active {
			active[i].Bytes = uint64(float64(size) * active[i].Share)
		}
		devs = active
	} else {
		weights := uint64(float64(size) * clusterSizeFactor)
		assigned, need, why := assignClusterBytes(devs, weights, reports[headID].Metrics.Platform == "android", policy)
		if why != "" {
			p.Reason = why
			p.Devices = devs
			return p
		}
		p.Need = need
		if len(assigned) == 0 {
			p.Devices = devs
			p.Reason = fmt.Sprintf("za mało pamięci: model potrzebuje ok. %s, urządzenia mają %s – dołącz więcej urządzeń albo wybierz mniejszy model", humanBytes(need), humanBytes(p.Total))
			return p
		}
		devs = assigned
	}
	var weightSum float64
	for _, d := range devs {
		weightSum += float64(d.Bytes)
	}
	// wolniejsze urządzenie spowalnia całość: czas ≈ suma(bajty/prędkość)
	for i := range devs {
		if p.Reuse == "" {
			devs[i].Share = float64(devs[i].Bytes) / weightSum
		}
		p.Split = append(p.Split, devs[i].Share)
		p.Endpoints = append(p.Endpoints, devs[i].Endpoint)
	}
	if seconds := tokenTime(devs); seconds > 0 {
		p.EstTokS = 1 / seconds
	}
	p.Devices = devs
	p.OK = true
	return p
}

// clusterHead – the main device: the chosen one if it has the model file, otherwise the device
// with the file and the most RAM.
func clusterHead(st *State, reports map[string]*Report, alive func(string) bool, model, head string) (int64, string) {
	hasModel := func(id string) (int64, bool) {
		r := reports[id]
		if r == nil || !alive(id) {
			return 0, false
		}
		for _, m := range r.Models {
			if m.Name == model && m.Source == "local" {
				return m.Size, true
			}
		}
		return 0, false
	}
	if head != "" {
		if sz, ok := hasModel(head); ok {
			return sz, head
		}
	}
	var size int64
	headID := ""
	// Prefer a usable copy, then a live split, then the largest budget.
	// Keep an unavailable owner only to report its actual block reason.
	rank := func(r *Report) int {
		if !r.Accepting {
			return 0
		}
		if (r.LoadedModel == model || r.LoadingModel == model) && len(r.RPCUse) > 0 && len(r.RPCUse) == len(r.RPCSplit) {
			return 2
		}
		return 1
	}
	for id := range st.Nodes {
		sz, ok := hasModel(id)
		if !ok {
			continue
		}
		r, best := reports[id], reports[headID]
		if best == nil || rank(r) > rank(best) || (rank(r) == rank(best) && (r.RAMBudget > best.RAMBudget || r.RAMBudget == best.RAMBudget && id < headID)) {
			size, headID = sz, id
		}
	}
	return size, headID
}

// clusterDevices – the main device and helpers with a running rpc-server, main device first,
// then the fastest.
func clusterDevices(st *State, reports map[string]*Report, alive func(string) bool, head string, workers []string) []PlanDev {
	allow := map[string]bool{}
	for _, w := range workers {
		allow[w] = true
	}
	var devs []PlanDev
	for id, n := range st.Nodes {
		r := reports[id]
		if r == nil || !alive(id) || r.RPC == "" || !r.Accepting {
			continue
		}
		if id != head && len(workers) > 0 && !allow[id] {
			continue
		}
		mem := r.RAMBudget
		if (r.Metrics.RAMTotal > 0 || r.Metrics.RAMAvail > 0) && r.Metrics.RAMAvail < mem {
			mem = r.Metrics.RAMAvail
		}
		if id == head {
			mem -= min(mem, uint64(clusterHeadReserve))
		}
		// A non-default sharing limit is an upper bound, even in force mode.
		if r.RPCMemMB > 0 && uint64(r.RPCMemMB) < r.RAMBudget>>20 {
			mem = min(mem, uint64(r.RPCMemMB)<<20)
		}
		speed := clusterDefaultSpeed
		if r.Bench != nil && r.Bench.MemGBs > 0 {
			speed = r.Bench.MemGBs
		}
		devs = append(devs, PlanDev{Node: id, Name: n.Name, Endpoint: r.RPC, Mem: mem, Speed: speed, Head: id == head})
	}
	sort.Slice(devs, func(a, b int) bool {
		if devs[a].Head != devs[b].Head {
			return devs[a].Head
		}
		if devs[a].Speed == devs[b].Speed {
			return devs[a].Node < devs[b].Node
		}
		return devs[a].Speed > devs[b].Speed
	})
	return devs
}

// A running split can be reused only if every endpoint still belongs to
// a live, accepting, selected device. Never add file sizes to free RAM.
func activeClusterLayout(r *Report, model string, devs []PlanDev) ([]PlanDev, string) {
	if !r.Accepting || len(r.RPCUse) == 0 || len(r.RPCUse) != len(r.RPCSplit) {
		return nil, ""
	}
	state := "loaded"
	if r.LoadedModel != model {
		if r.LoadingModel != model {
			return nil, ""
		}
		state = "loading"
	}
	byEndpoint := make(map[string]PlanDev, len(devs))
	for _, d := range devs {
		byEndpoint[d.Endpoint] = d
	}
	var active []PlanDev
	var sum float64
	for i, ep := range r.RPCUse {
		d, ok := byEndpoint[ep]
		share := r.RPCSplit[i]
		if !ok || !(share > 0 && share <= 1) {
			return nil, ""
		}
		delete(byEndpoint, ep)
		d.Share = share
		sum += share
		active = append(active, d)
	}
	if sum < 0.999 || sum > 1.001 {
		return nil, ""
	}
	return active, state
}

type candRef struct {
	id string
	r  *Report
}

var rePct = regexp.MustCompile(`(\d+)%`)

// loadBucket – ćwiartka postępu wczytywania z notatki („… 45% …” → 1), -1 gdy brak procentu.
func loadBucket(note string) int {
	m := rePct.FindStringSubmatch(note)
	if m == nil {
		return -1
	}
	n, _ := strconv.Atoi(m[1])
	return n / 25
}

// Force ignores the instantaneous free-memory estimate, never a device's
// sharing cap, thermal refusal, missing RPC endpoint or crash backoff.
func previewCluster(st *State, reports map[string]*Report, alive func(string) bool, model, head string, workers []string, force bool) ClusterPlan {
	if !st.Settings.AllowSharding {
		return ClusterPlan{Model: model, Reason: "Włącz podział w zakładce Moc obliczeniowa"}
	}
	if force {
		adjusted := make(map[string]*Report, len(reports))
		for id, r := range reports {
			if r == nil {
				continue
			}
			cp := *r
			if cp.ForceStep == 0 && cp.Limits.Mode != "force" && cp.RAMLimit > cp.RAMBudget && (cp.RPCMemMB == 0 || uint64(cp.RPCMemMB) >= cp.RAMBudget>>20) {
				cp.RAMBudget = cp.RAMLimit
			}
			if cp.RPCShareLimit > 0 {
				cp.RAMBudget = min(cp.RAMBudget, uint64(cp.RPCShareLimit)<<20)
			}
			cp.Metrics.RAMAvail = cp.RAMBudget
			adjusted[id] = &cp
		}
		reports = adjusted
	}
	return planCluster(st, reports, alive, model, head, workers)
}
