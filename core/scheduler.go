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
	for range time.Tick(700 * time.Millisecond) {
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
			actions = append(actions, s.assignServices(st, reports, alive)...)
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

func busyCount(st *State, node string) int {
	n := 0
	for _, j := range st.Jobs {
		if j.Status == "running" && (j.Node == node || containsStr(j.RPC, node)) {
			n++
		}
	}
	return n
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

type pickResult struct {
	node, model, note, tool string
	rpc                     []string
	split                   []float64
}

func (s *Scheduler) pick(st *State, j *Job, reports map[string]*Report, alive func(string) bool, degradeOK bool) (pickResult, string) {
	var cands []candRef
	for id := range st.Nodes {
		r := reports[id]
		if r == nil || !alive(id) || !r.Accepting {
			continue
		}
		if busyCount(st, id) >= maxInt(1, r.Slots) {
			continue
		}
		cands = append(cands, candRef{id, r})
	}
	if len(cands) == 0 {
		return pickResult{}, "wszystkie urządzenia zajęte lub niedostępne"
	}
	if j.Kind == "tool" {
		best, bs := "", -1.0
		missing := ""
		for _, c := range cands {
			for _, t := range c.r.Tools {
				if t.Name == j.Tool && t.Missing != "" {
					missing = t.Missing
					continue
				}
				if t.Name == j.Tool && (t.MinRAMMB == 0 || c.r.RAMBudget>>20 >= uint64(t.MinRAMMB)) {
					if sc := nodeScore(c.r, false, busyCount(st, c.id)); sc > bs {
						best, bs = c.id, sc
					}
				}
			}
		}
		if best != "" {
			return pickResult{node: best}, ""
		}
		// za mało RAM – urządzenie, na którym narzędzie zmieści się razem ze swapem (wolniej)
		for _, c := range cands {
			for _, t := range c.r.Tools {
				if t.Name == j.Tool && t.Missing == "" && t.MinRAMMB > 0 && (c.r.RAMBudget+c.r.SwapBudget)>>20 >= uint64(t.MinRAMMB) {
					if sc := nodeScore(c.r, false, busyCount(st, c.id)); sc > bs {
						best, bs = c.id, sc
					}
				}
			}
		}
		if best != "" {
			return pickResult{node: best, note: "za mało RAM – korzysta ze swapu (wolniej)"}, ""
		}
		if !degradeOK {
			if missing != "" {
				return pickResult{}, "brakuje programu " + missing + " na urządzeniach z tym narzędziem – zainstaluj go w Narzędzia → Programy; zadanie poczeka"
			}
			return pickResult{}, "czekam na urządzenie z narzędziem „" + j.Tool + "”, potem zastępstwo"
		}
		// zastępstwo: inne narzędzie o tym samym przeznaczeniu (najpierw „najmocniejsze”)
		purpose := ""
		for _, r := range reports {
			for _, t := range r.Tools {
				if t.Name == j.Tool && t.Purpose != "" {
					purpose = t.Purpose
				}
			}
		}
		if purpose == "" || purpose == "other" {
			return pickResult{}, "brak wolnego urządzenia z narzędziem „" + j.Tool + "”"
		}
		alt, altNode, altRAM := "", "", -1
		for _, c := range cands {
			for _, t := range c.r.Tools {
				if t.Purpose == purpose && t.Name != j.Tool && t.Missing == "" && (t.MinRAMMB == 0 || c.r.RAMBudget>>20 >= uint64(t.MinRAMMB)) && t.MinRAMMB > altRAM {
					alt, altNode, altRAM = t.Name, c.id, t.MinRAMMB
				}
			}
		}
		if alt == "" {
			if missing != "" {
				return pickResult{}, "brakuje programu " + missing + " na urządzeniach z tym narzędziem – zainstaluj go w Narzędzia → Programy; zadanie poczeka"
			}
			return pickResult{}, "brak urządzenia z narzędziem do: " + purposeName(purpose)
		}
		return pickResult{node: altNode, tool: alt, note: "zastępstwo: " + alt + " zamiast " + j.Tool}, ""
	}

	// --- czat: lista modeli do wypróbowania ---
	want := j.Model
	purpose := "chat"
	if p, ok := virtualPurpose(want); ok {
		purpose, want = p, "auto"
	}
	if (want == "" || want == "auto") && purpose == "chat" {
		want = st.Settings.DefaultModel
	}
	// tryb „klaster modelu”: jeden duży model na wielu urządzeniach
	if mc := st.Settings.ModelCluster; mc.Enabled && mc.Model != "" && (want == mc.Model || ((want == "" || want == "auto") && purpose == "chat")) {
		plan := planCluster(st, reports, alive, mc.Model, mc.Head, mc.Workers)
		if plan.OK {
			if r := reports[plan.Head]; r != nil && r.Accepting && busyCount(st, plan.Head) < maxInt(1, r.Slots) {
				return pickResult{node: plan.Head, model: mc.Model, rpc: plan.Endpoints, split: plan.Split,
					note: fmt.Sprintf("klaster modelu: %d urządzeń", len(plan.Devices))}, ""
			}
			if !degradeOK {
				return pickResult{}, "urządzenie główne klastra jest zajęte"
			}
		}
		if !degradeOK {
			return pickResult{}, "czekam na mocniejsze urządzenia (klaster modelu: " + plan.Reason + "), potem mniejszy model"
		}
		return s.ladder(st, cands, mc.Model, purpose)
	}
	var models []string
	if want == "" || want == "auto" {
		// najlepszy dostępny: załadowany > największy mieszczący się
		type mc struct {
			name   string
			size   int64
			loaded bool
		}
		seen := map[string]mc{}
		matchingName := func(name string) bool { return hasPurpose(modelPurposes(name, st.Settings.ModelPurposes), purpose) }
		// obrazy: lokalny model musi mieć projektor (mmproj) – sama nazwa „vision” nie wystarczy
		matchingModel := func(m ModelInfo) bool {
			if purpose == "vision" && m.Source == "local" {
				return m.Vision
			}
			return matchingName(m.Name)
		}
		anyMatch := false
		for _, c := range cands {
			for _, m := range c.r.Models {
				if matchingModel(m) {
					anyMatch = true
				}
			}
		}
		if purpose == "vision" && !anyMatch {
			return pickResult{}, "żaden model w roju nie rozumie obrazów – pobierz model multimodalny razem z plikiem mmproj (Modele → Modele multimodalne)"
		}
		withSwap := false // gdy żaden model nie mieści się w RAM – drugi przebieg ze swapem (najmniejszy model pierwszy)
	collect:
		for _, c := range cands {
			for _, m := range c.r.Models {
				room := c.r.RAMBudget
				if withSwap {
					room += c.r.SwapBudget
				}
				fits := m.Source != "local" || uint64(float64(m.Size)*1.15)+256<<20 <= room
				if !fits {
					continue
				}
				if anyMatch && !matchingModel(m) {
					continue
				}
				if hasPurpose(modelPurposes(m.Name, st.Settings.ModelPurposes), "embedding") && purpose != "embedding" {
					continue
				}
				x := seen[m.Name]
				x.name, x.size, x.loaded = m.Name, m.Size, x.loaded || m.Loaded
				seen[m.Name] = x
			}
		}
		var all []mc
		for _, v := range seen {
			all = append(all, v)
		}
		if len(all) == 0 && !withSwap {
			withSwap = true
			goto collect
		}
		sort.Slice(all, func(a, b int) bool {
			if all[a].loaded != all[b].loaded {
				return all[a].loaded
			}
			if withSwap {
				return all[a].size < all[b].size
			}
			return all[a].size > all[b].size
		})
		for _, m := range all {
			models = append(models, m.name)
		}
		if len(models) == 0 {
			return pickResult{}, "żadne dostępne urządzenie nie ma modelu, który się zmieści"
		}
	} else {
		models = []string{want}
	}

	for i, model := range models {
		best, bs := "", -1.0
		var headForShard *candRef
		var headSize int64
		var reuse *candRef // urządzenie, które ten model już ma w pamięci (albo właśnie wczytuje) podzielony z innymi
		for _, c := range cands {
			inMem := c.r.LoadedModel == model || c.r.LoadingModel == model
			if inMem && len(c.r.RPCUse) > 0 && (reuse == nil || c.r.LoadedModel == model) {
				cc := c
				reuse = &cc
			}
			for _, m := range c.r.Models {
				if m.Name != model {
					continue
				}
				here := (m.Loaded || c.r.LoadingModel == model) && len(c.r.RPCUse) == 0 // cały model w pamięci tego urządzenia
				fits := m.Source != "local" || here || uint64(float64(m.Size)*1.15)+256<<20 <= c.r.RAMBudget
				if fits {
					if sc := nodeScore(c.r, here, busyCount(st, c.id)); sc > bs {
						best, bs = c.id, sc
					}
				} else if m.Source == "local" && (headForShard == nil || c.r.RAMBudget > headForShard.r.RAMBudget) {
					cc := c
					headForShard, headSize = &cc, m.Size
				}
			}
		}
		note := ""
		if i > 0 {
			note = fmt.Sprintf("wariant zapasowy: %s zamiast %s", model, models[0])
		}
		// model już jest (albo właśnie się wczytuje) w pamięci kilku urządzeń – zadanie idzie tam, z tym samym
		// podziałem, zamiast wczytywać go od nowa
		if reuse != nil && st.Settings.AllowSharding {
			n2 := note
			if n2 != "" {
				n2 += "; "
			}
			if reuse.r.LoadingModel == model {
				n2 += fmt.Sprintf("czeka na wczytanie modelu na %s (%d%%)", reuse.r.Name, reuse.r.LoadingPct)
			} else {
				n2 += fmt.Sprintf("model podzielony na %d urządzenia (już w pamięci)", len(reuse.r.RPCUse)+1)
			}
			return pickResult{node: reuse.id, model: model, rpc: append([]string(nil), reuse.r.RPCUse...), note: n2}, ""
		}
		if best != "" {
			return pickResult{node: best, model: model, note: note}, ""
		}
		// dzielenie modelu między urządzenia (llama.cpp RPC)
		if headForShard != nil && st.Settings.AllowSharding {
			need := uint64(float64(headSize)*1.2) + 512<<20
			have := headForShard.r.RAMBudget
			type rc struct {
				addr string
				mem  uint64
				id   string
			}
			var rpcs []rc
			for _, c := range cands {
				if c.id != headForShard.id && c.r.RPC != "" {
					rpcs = append(rpcs, rc{c.r.RPC, uint64(c.r.RPCMemMB) << 20, c.id})
				}
			}
			// także urządzenia zajęte innymi zadaniami mogą użyczyć RAM, jeśli rpc-server działa
			for id, r := range reports {
				if alive(id) && r.RPC != "" && id != headForShard.id {
					dup := false
					for _, x := range rpcs {
						if x.id == id {
							dup = true
						}
					}
					if !dup && r.Accepting {
						rpcs = append(rpcs, rc{r.RPC, uint64(r.RPCMemMB) << 20, id})
					}
				}
			}
			sort.Slice(rpcs, func(a, b int) bool { return rpcs[a].mem > rpcs[b].mem })
			var chosen []string
			for _, x := range rpcs {
				if have >= need {
					break
				}
				chosen = append(chosen, x.addr)
				have += x.mem
			}
			if have >= need && len(chosen) > 0 {
				n2 := note
				if n2 != "" {
					n2 += "; "
				}
				n2 += fmt.Sprintf("model podzielony na %d urządzenia", len(chosen)+1)
				return pickResult{node: headForShard.id, model: model, rpc: chosen, note: n2}, ""
			}
		}
		// za mało RAM nawet po podzieleniu – urządzenie, na którym model zmieści się razem ze swapem
		// (model jest czytany z pliku – mmap – więc system dociąga jego części z dysku; wolniej)
		swapBest, swapScore := "", -1.0
		for _, c := range cands {
			for _, m := range c.r.Models {
				if m.Name == model && m.Source == "local" && c.r.SwapBudget > 0 &&
					uint64(float64(m.Size)*1.15)+256<<20 <= c.r.RAMBudget+c.r.SwapBudget {
					if sc := nodeScore(c.r, false, busyCount(st, c.id)) + float64(c.r.RAMBudget>>30); sc > swapScore {
						swapBest, swapScore = c.id, sc
					}
				}
			}
		}
		if swapBest != "" {
			n2 := note
			if n2 != "" {
				n2 += "; "
			}
			return pickResult{node: swapBest, model: model, note: n2 + "za mało RAM – model korzysta ze swapu (wolniej)"}, ""
		}
	}
	if want != "" && want != "auto" {
		if !degradeOK {
			return pickResult{}, "czekam na mocniejsze urządzenia dla „" + want + "”, potem mniejszy model"
		}
		return s.ladder(st, cands, want, purpose)
	}
	return pickResult{}, "brak urządzenia, na którym zmieści się „" + models[0] + "”"
}

// ladder – „drabina”: modele zapasowe z ustawień, potem coraz mniejsze modele tego samego
// przeznaczenia, które mieszczą się na dostępnych urządzeniach (na końcu model awaryjny).
func (s *Scheduler) ladder(st *State, cands []candRef, primary, purpose string) (pickResult, string) {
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
	for _, c := range cands {
		for _, m := range c.r.Models {
			if seen[m.Name] {
				continue
			}
			ps := modelPurposes(m.Name, st.Settings.ModelPurposes)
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
		best, bs := "", -1.0
		for _, c := range cands {
			for _, m := range c.r.Models {
				if m.Name != model {
					continue
				}
				here := (m.Loaded || c.r.LoadingModel == model) && len(c.r.RPCUse) == 0
				fits := m.Source != "local" || here || uint64(float64(m.Size)*1.15)+256<<20 <= c.r.RAMBudget
				if fits {
					if sc := nodeScore(c.r, here, busyCount(st, c.id)); sc > bs {
						best, bs = c.id, sc
					}
				}
			}
		}
		if best != "" {
			note := "mniejszy model: " + model + " zamiast " + primary
			if model == st.Settings.EmergencyModel.Name {
				note = "model awaryjny: " + model + " (mocniejsze urządzenia niedostępne)"
			}
			return pickResult{node: best, model: model, note: note}, ""
		}
	}
	return pickResult{}, "żadne dostępne urządzenie nie ma modelu, który się zmieści – czekam"
}

func (s *Scheduler) jobs(st *State, reports map[string]*Report, alive func(string) bool, grace bool) []schedAction {
	var out []schedAction
	now := time.Now()
	// kolejność: najstarsze pierwsze
	var list []*Job
	for _, j := range st.Jobs {
		list = append(list, j)
	}
	sort.Slice(list, func(a, b int) bool { return list[a].Created.Before(list[b].Created) })
	reserved := map[string]int{}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, j := range list {
		id := j.ID
		switch j.Status {
		case "running":
			lp, ok := s.lastProgress[id]
			if !ok {
				s.lastProgress[id] = now
				lp = now
			}
			lease := 60 * time.Second
			if j.Kind == "tool" {
				lease = 150 * time.Second
			}
			reason := ""
			if !grace && !alive(j.Node) {
				reason = "urządzenie " + st.nodeName(j.Node) + " rozłączone"
			} else if now.Sub(lp) > lease {
				reason = "brak postępu od " + st.nodeName(j.Node)
			}
			for _, r := range j.RPC {
				_ = r // utrata węzła RAM wychodzi jako błąd silnika → ponowienie
			}
			if reason != "" {
				rsn := reason
				out = append(out, func(st *State) {
					x := st.Jobs[id]
					if x == nil || x.Status != "running" {
						return
					}
					x.Attempts++
					x.Updated = time.Now()
					if x.Attempts > 6 {
						x.Status, x.Error = "failed", "zbyt wiele prób: "+rsn
						st.addEvent("error", "Zadanie „"+x.Title+"” przerwane: "+rsn)
						return
					}
					x.Status, x.Node, x.RPC, x.Split = "queued", "", nil, nil
					x.Note = "przeniesione: " + rsn
					st.addEvent("warn", "Zadanie „"+x.Title+"” przenoszone ("+rsn+"), postęp zachowany")
				})
				delete(s.lastProgress, id)
			}
		case "queued", "paused":
			if grace {
				continue
			}
			// uwzględnij przydziały z tej samej rundy
			wait := st.Settings.DegradeWaitSec
			if j.WaitSec > 0 {
				wait = j.WaitSec
			}
			since, blocked := s.blockedSince[id]
			degradeOK := !j.Strict && blocked && now.Sub(since) >= time.Duration(wait)*time.Second
			res, why := s.pick(st, j, reportsWithReserve(reports, reserved), alive, degradeOK)
			if res.node == "" {
				if !blocked {
					s.blockedSince[id] = now
				}
				if j.Strict {
					why += " (tylko pełny model – czekam do skutku)"
				}
				if j.Status != "paused" || s.pausedNoted[id] != why {
					s.pausedNoted[id] = why
					w := why
					out = append(out, func(st *State) {
						x := st.Jobs[id]
						if x == nil || (x.Status != "queued" && x.Status != "paused") {
							return
						}
						if x.Status != "paused" {
							st.addEvent("warn", "Zadanie „"+x.Title+"” czeka: "+w)
						}
						x.Status, x.Note, x.Updated = "paused", "czeka: "+w, time.Now()
					})
				}
				continue
			}
			delete(s.pausedNoted, id)
			delete(s.blockedSince, id)
			reserved[res.node]++
			s.lastProgress[id] = now
			r := res
			out = append(out, func(st *State) {
				x := st.Jobs[id]
				if x == nil || (x.Status != "queued" && x.Status != "paused") {
					return
				}
				x.Status, x.Node, x.RPC, x.Split = "running", r.node, r.rpc, r.split
				if r.model != "" {
					x.RunModel = r.model
				}
				if r.tool != "" {
					x.Tool = r.tool
				}
				if x.Started.IsZero() {
					x.Started = time.Now()
				}
				x.Updated = time.Now()
				x.History = append(x.History, r.node)
				x.Note = r.note
				msg := "Zadanie „" + x.Title + "” → " + st.nodeName(r.node)
				if r.note != "" {
					msg += " (" + r.note + ")"
				}
				st.addEvent("info", msg)
			})
		}
	}
	return out
}

// reportsWithReserve – kopia raportów z doliczonymi przydziałami w bieżącej rundzie.
func reportsWithReserve(reports map[string]*Report, reserved map[string]int) map[string]*Report {
	if len(reserved) == 0 {
		return reports
	}
	out := make(map[string]*Report, len(reports))
	for k, v := range reports {
		if n := reserved[k]; n > 0 {
			c := *v
			c.Slots = v.Slots - n
			if c.Slots <= 0 {
				c.Accepting = false
			}
			out[k] = &c
		} else {
			out[k] = v
		}
	}
	return out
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
		if j == nil || j.Node != p.Node || j.Status != "running" {
			code = 409
		}
	})
	if code != 200 {
		return code
	}
	s.touch(p.Job)
	s.cl.Apply(func(st *State) {
		j := st.Jobs[p.Job]
		if j == nil || j.Node != p.Node || j.Status != "running" {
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
		if j == nil || j.Node != d.Node || j.Status != "running" {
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
		if j == nil || j.Node != d.Node || j.Status != "running" {
			return
		}
		j.Updated = time.Now()
		if d.Log != "" {
			j.Log = d.Log
		}
		if d.Error != "" {
			j.Attempts++
			if d.Retry && j.Attempts <= 6 {
				st.addEvent("warn", "Zadanie „"+j.Title+"” – błąd na "+st.nodeName(d.Node)+", ponawiam: "+shorten(d.Error, 160))
				j.Status, j.Node, j.RPC, j.Split, j.Note = "queued", "", nil, nil, "ponowienie po błędzie: "+shorten(d.Error, 200)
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
		j.Ctx, j.Tokens = d.Ctx, d.Tokens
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
	Enabled bool     `json:"enabled"`
	Model   string   `json:"model"`
	Head    string   `json:"head"`    // urządzenie główne (ma plik modelu); "" = wybierz samo
	Workers []string `json:"workers"` // pomocnicy; puste = wszyscy dostępni
}

type PlanDev struct {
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

// planCluster – podział modelu wg wolnej pamięci i szybkości (szybsze urządzenia dostają więcej).
func planCluster(st *State, reports map[string]*Report, alive func(string) bool, model, head string, workers []string) ClusterPlan {
	p := ClusterPlan{Model: model}
	// urządzenie główne: musi mieć plik modelu
	var size int64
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
			size, p.Head = sz, head
		}
	}
	if p.Head == "" {
		var best uint64
		for id := range st.Nodes {
			if sz, ok := hasModel(id); ok && reports[id].RAMBudget >= best {
				size, p.Head, best = sz, id, reports[id].RAMBudget
			}
		}
	}
	if p.Head == "" {
		p.Reason = "żadne dostępne urządzenie nie ma pliku modelu " + model
		return p
	}
	p.ModelSize = size
	// uczestnicy: urządzenie główne + pomocnicy z działającym rpc-server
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
		if id != p.Head && len(workers) > 0 && !allow[id] {
			continue
		}
		mem := r.RAMBudget
		if r.Metrics.RAMAvail > 0 && r.Metrics.RAMAvail < mem {
			mem = r.Metrics.RAMAvail
		}
		if id == p.Head && mem > 768<<20 {
			mem -= 768 << 20 // miejsce na pamięć podręczną kontekstu i bufory na urządzeniu głównym
		}
		speed := 2.0
		if r.Bench != nil && r.Bench.MemGBs > 0 {
			speed = r.Bench.MemGBs
		}
		devs = append(devs, PlanDev{Node: id, Name: n.Name, Endpoint: r.RPC, Mem: mem, Speed: speed, Head: id == p.Head})
	}
	if len(devs) == 0 {
		p.Reason = "brak urządzeń udostępniających pamięć (rpc-server) – włącz „Udostępniaj RAM” albo dołącz pomocników kodem QR"
		return p
	}
	sort.Slice(devs, func(a, b int) bool {
		if devs[a].Head != devs[b].Head {
			return devs[a].Head
		}
		return devs[a].Speed > devs[b].Speed
	})
	need := uint64(float64(size)*1.1) + uint64(len(devs))*(128<<20)
	p.Need = need
	var total uint64
	for _, d := range devs {
		total += d.Mem
	}
	p.Total = total
	if total < need {
		p.Devices = devs
		p.Reason = fmt.Sprintf("za mało pamięci: model potrzebuje ok. %s, urządzenia mają %s – dołącz więcej urządzeń albo wybierz mniejszy model", humanBytes(need), humanBytes(total))
		return p
	}
	// Liczenie idzie warstwa po warstwie przez kolejne urządzenia, więc czas tokenu to SUMA
	// czasów części. Najszybciej: najpierw zapełnić najszybsze urządzenia, wolniejsze dokładać
	// tylko wtedy, gdy brakuje pamięci (mniej urządzeń = też mniej przeskoków przez Wi‑Fi).
	order := make([]int, len(devs))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return devs[order[a]].Speed > devs[order[b]].Speed })
	rest := need
	for _, i := range order {
		if rest == 0 {
			break
		}
		take := devs[i].Mem
		if take > rest {
			take = rest
		}
		devs[i].Bytes = take
		rest -= take
	}
	// urządzenia bez przydziału nie biorą udziału
	var used []PlanDev
	for _, d := range devs {
		if d.Bytes > 64<<20 {
			used = append(used, d)
		}
	}
	devs = used
	var weightSum float64
	for _, d := range devs {
		weightSum += float64(d.Bytes)
	}
	// wolniejsze urządzenie spowalnia całość: czas ≈ suma(bajty/prędkość)
	tPerTok := 0.0
	for i := range devs {
		devs[i].Share = float64(devs[i].Bytes) / weightSum
		p.Split = append(p.Split, devs[i].Share)
		p.Endpoints = append(p.Endpoints, devs[i].Endpoint)
		tPerTok += float64(devs[i].Bytes) / (devs[i].Speed * 0.6 * 1e9)
	}
	if tPerTok > 0 {
		p.EstTokS = 1 / (tPerTok + 0.004*float64(len(devs))) // + opóźnienia Wi‑Fi
	}
	p.Devices = devs
	p.OK = true
	return p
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
