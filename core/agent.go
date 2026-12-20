package main

// Agent – część aplikacji, która liczy: raportuje stan urządzenia,
// dostosowuje wydajność (bateria, temperatura, obciążenie), wykonuje zadania
// i kopiuje pliki wynikowe tam, gdzie mają trafić.

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type ToolInfo struct {
	Name     string      `json:"name"`
	Title    string      `json:"title"`
	Params   []ToolParam `json:"params"`
	MinRAMMB int         `json:"minRamMb"`
	Purpose  string      `json:"purpose"`
	Missing  string      `json:"missing,omitempty"` // brak programu na urządzeniu (nazwa programu)
}

type Report struct {
	LeaseAware    bool               `json:"leaseAware,omitempty"`
	ID            string             `json:"id"`
	Name          string             `json:"name"`
	HTTP          string             `json:"http"`
	MAC           string             `json:"mac,omitempty"`
	Update        UpdateStatus       `json:"update"`
	AppVersion    string             `json:"appVersion"`
	Metrics       Metrics            `json:"metrics"`
	Accepting     bool               `json:"accepting"`
	Reason        string             `json:"reason"`
	Threads       int                `json:"threads"`
	RAMBudget     uint64             `json:"ramBudget"`
	RAMLimit      uint64             `json:"ramLimit,omitempty"`
	RPCShareLimit int                `json:"rpcShareLimit,omitempty"`
	RAMNote       string             `json:"ramNote,omitempty"`
	SwapBudget    uint64             `json:"swapBudget,omitempty"` // swap, z którego rój skorzysta, gdy zabraknie RAM
	ForceStep     int                `json:"forceStep,omitempty"`  // tryb Wymuś: o ile kroków złagodzony
	RPCSplit      []float64          `json:"rpcSplit,omitempty"`   // udziały urządzeń z RPCUse w wczytanym modelu
	Slots         int                `json:"slots"`
	Running       []string           `json:"running"`
	Models        []ModelInfo        `json:"models"`
	LoadedModel   string             `json:"loadedModel"`
	Tools         []ToolInfo         `json:"tools"`
	RPCEnabled    bool               `json:"rpcEnabled"`
	RPCIssue      string             `json:"rpcIssue,omitempty"`
	RPC           string             `json:"rpc,omitempty"`
	RPCMemMB      int                `json:"rpcMemMb,omitempty"`
	RPCUse        []string           `json:"rpcUse,omitempty"`       // rpc-servery innych urządzeń z częścią wczytanego tu modelu
	LoadingModel  string             `json:"loadingModel,omitempty"` // model właśnie wczytywany do pamięci
	LoadingPct    int                `json:"loadingPct,omitempty"`
	LoadingSec    int                `json:"loadingSec,omitempty"`
	Bench         *BenchResult       `json:"bench,omitempty"`
	RTT           map[string]float64 `json:"rtt"`
	Limits        Limits             `json:"limits"`
	Dirs          Dirs               `json:"dirs"`
	Downloads     []*DownloadInfo    `json:"downloads,omitempty"`
	DLKeepHours   int                `json:"dlKeepHours,omitempty"` // finished downloads stay listed (0 – 24 h, -1 – until removed)
	Suitability   float64            `json:"suitability"`
	Caps          []string           `json:"caps"`
	Web           WebStatus          `json:"web"`
	LinkedModels  []ModelFile        `json:"linkedModels,omitempty"`
	ModelFiles    []ModelFile        `json:"modelFiles"`
	ReceivedAt    time.Time          `json:"receivedAt"`
}

type Agent struct {
	notInSwarm atomic.Bool // the coordinator answered that it does not know this device (removed while running)
	cfg        *Config
	cl         *Cluster
	mc         *metricsCollector
	be         *Backend
	dl         *Downloader
	caps       capsCache
	web        *WebHost
	self       NodeInfo

	draining atomic.Bool // przed aktualizacją: nie przyjmuje nowych zadań

	mu             sync.Mutex
	active         map[string]activeRun
	threads        int
	accepting      bool
	reason         string
	ramBudget      uint64
	ramLimit       uint64 // ustawiony limit (procent RAM) – budżet bywa mniejszy w trybie automatycznym
	ramNote        string
	lastM          Metrics
	rtt            map[string]float64
	pulling        map[string]bool
	upd            *updater
	lastOrphanScan time.Time
}

func newAgent(cfg *Config, cl *Cluster, self NodeInfo) *Agent {
	a := &Agent{cfg: cfg, cl: cl, self: self, mc: newMetricsCollector(), be: newBackend(cfg), upd: newUpdater(),
		active: map[string]activeRun{}, rtt: map[string]float64{}, pulling: map[string]bool{}, accepting: true}
	a.mc.backend = a.be
	a.dl = newDownloader(cfg, a.be)
	a.dl.hfToken = func() string {
		var t string
		a.cl.View(func(s *State) { t = s.Settings.HFToken })
		return t
	}
	a.dl.onModel = func(name, u string) {
		a.cl.forwardJSON("/internal/model-source", map[string]string{"name": name, "url": u}, nil)
	}
	a.web = &WebHost{ag: a}
	cl.penalty = a.electionPenalty
	return a
}

func (a *Agent) Run(ctx context.Context) {
	a.adapt()
	go a.reportLoop(ctx)
	go a.timedLoop(ctx, "adapt", a.adapt)
	go a.timedLoop(ctx, "files", a.syncFiles)
	go a.timedLoop(ctx, "ping", a.measureRTT)
	go a.timedLoop(ctx, "models", a.syncModels)
	go a.loop(ctx, 60*time.Second, a.cleanFiles)
	go a.loop(ctx, 5*time.Second, func() {
		if a.cfg.Snapshot().SetupDone {
			a.web.Reconcile()
		}
	})
	sub := a.cl.Subscribe()
	t := time.NewTicker(time.Second)
	for {
		select {
		case <-ctx.Done():
			a.be.Stop()
			a.be.EnsureRPC(false)
			return
		case <-sub:
		case <-t.C:
		}
		a.reconcileJobs(ctx)
	}
}

func (a *Agent) timedLoop(ctx context.Context, key string, fn func()) {
	ticker := time.NewTicker(interval(key))
	defer ticker.Stop()
	for {
		fn()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			ticker.Reset(interval(key))
		}
	}
}
func (a *Agent) loop(ctx context.Context, d time.Duration, fn func()) {
	t := time.NewTicker(d)
	defer t.Stop()
	for {
		fn()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// ---------- dostosowywanie wydajności ----------

func (a *Agent) adapt() {
	cfg := a.cfg.Snapshot()
	m := a.mc.Collect(cfg.Dirs)
	L := cfg.Limits
	cores := m.Cores
	threads := autoThreads(cores)                    // fast cores only on phones and hybrid CPUs
	fixed := L.Mode == "manual" || L.Mode == "force" // stałe wartości, bez dopasowywania do baterii i obciążenia
	if L.MaxThreads > 0 {                            // ustawione w panelu – w trybie automatycznym i ręcznym, najwyżej tyle, ile rdzeni
		threads = minInt(L.MaxThreads, cores)
	}
	autoThreads := threads
	step := forceStep(L)
	if L.Mode == "force" { // Wymuś: dokładnie ustawiona liczba (także więcej niż rdzeni), 0 – wszystkie rdzenie
		want := cores
		if L.MaxThreads > 0 {
			want = L.MaxThreads
		}
		threads = maxInt(autoThreads, want-step) // po siłowym zamknięciu procesu – o krok lżej
	}
	threads = maxInt(1, threads)
	pct := L.MaxRAMPercent
	if pct <= 0 {
		pct = 60
	}
	budget := m.RAMTotal * uint64(pct) / 100
	// nie zabieraj więcej niż realnie wolne (+ to, co już trzyma nasz model)
	held := uint64(0)
	if lm := a.be.Current(); lm != "" { // wczytany albo właśnie wczytywany – jego pamięć to nie „inne programy”
		if mi, ok := a.be.find(lm); ok {
			held = uint64(mi.Size)
		}
	}
	limit := budget
	ramNote := ""
	autoBudget := budget
	if avail := m.RAMAvail + held; avail < budget {
		autoBudget = avail
	}
	if !fixed && autoBudget < budget {
		budget = autoBudget // tryb automatyczny: nie więcej, niż jest teraz wolne (resztę zajmują inne programy)
		ramNote = "ograniczone wolną pamięcią"
	}
	if L.Mode == "force" && step > 0 {
		cut := uint64(step) << 30
		if budget > autoBudget+cut {
			budget -= cut
		} else {
			budget = autoBudget
		}
		ramNote = fmt.Sprintf("tryb Wymuś złagodzony po siłowym zamknięciu procesu (krok %d)", step)
		forceAtFloor = budget <= autoBudget && threads <= autoThreads
	} else {
		forceAtFloor = false
	}
	accepting, reason := true, ""
	onBattery := m.Battery >= 0 && !m.Charging
	switch {
	case onBattery && L.RequireCharging:
		accepting, reason = false, "czeka na ładowarkę"
	case onBattery && m.Battery < L.MinBattery:
		accepting, reason = false, fmt.Sprintf("bateria %d%% < %d%%", m.Battery, L.MinBattery)
	case m.TempC > 0 && L.MaxTempC > 0 && m.TempC >= float64(L.MaxTempC):
		accepting, reason = false, fmt.Sprintf("za gorąco (%.0f°C)", m.TempC)
	case m.Thermal >= 3:
		accepting, reason = false, "system zgłasza przegrzanie"
	case cfg.Paused:
		accepting, reason = false, "praca wstrzymana zdalnie"
	case a.draining.Load():
		accepting, reason = false, "aktualizacja – kończy bieżące zadania"
	case modelsMoving.Load():
		accepting, reason = false, "przenosi modele do nowego folderu"
	}
	if !fixed && accepting {
		if onBattery && m.Battery < L.MinBattery+20 {
			threads, reason = maxInt(1, threads/2), "oszczędzanie baterii"
		}
		if m.Thermal == 2 || (m.TempC > 0 && L.MaxTempC > 0 && m.TempC >= float64(L.MaxTempC-5)) {
			threads, reason = maxInt(1, threads/2), "chłodzenie"
		}
		a.mu.Lock()
		busy := len(a.active) > 0
		a.mu.Unlock()
		// obciążenie od własnego silnika albo rpc-servera liczącego dla innych urządzeń to nie „inne programy”
		if !busy && m.CPUScope == "" && m.CPUPercent > 85 && !a.rpcNeeded(cfg) && !a.be.UsedWithin(time.Minute) {
			threads, reason = maxInt(1, threads/2), "urządzenie zajęte przez inne programy"
		}
	}
	a.mu.Lock()
	if a.threads != 0 && len(a.active) > 0 {
		// w trakcie pracy nie restartujemy silnika – zmiana wątków dopiero po zadaniu
		threads = a.threads
	}
	a.threads, a.accepting, a.reason, a.ramBudget, a.lastM = threads, accepting, reason, budget, m
	a.ramLimit, a.ramNote = limit, ramNote
	busy := len(a.active) > 0
	a.mu.Unlock()
	a.be.IdleCheck(busy)
	a.be.SetRAMBudget(budget)
	if !busy {
		a.releaseRPCPeers()
	}
	a.be.mu.Lock()
	a.be.rpcThreads = threads
	a.be.mu.Unlock()
	// rpc-server zatrzymany w chwili, gdy inne urządzenie trzyma w nim część modelu, wywraca tamten
	// silnik (llama-server: ggml_backend_rpc_buffer_set_tensor) – zostaje, dopóki model go używa
	a.be.EnsureRPC(cfg.SetupDone && (accepting || a.rpcNeeded(cfg)))
}

// swapBudget – wolny swap (z zapasem 20%), gdy urządzenie pozwala z niego korzystać.
func swapBudget(L Limits, m Metrics) uint64 {
	if L.NoSwap {
		return 0
	}
	return m.SwapFree / 5 * 4
}

func rpcEndpoint(cfg Config) string {
	return net.JoinHostPort(strings.Split(selfHTTP(), ":")[0], strconv.Itoa(cfg.Llama.RPCPort))
}

// rpcNeeded – czy któreś urządzenie ma wczytany model z częścią w rpc-serverze tego urządzenia.
func (a *Agent) rpcNeeded(cfg Config) bool {
	a.be.mu.Lock()
	me := a.be.rpcEndpointLocked(cfg)
	a.be.mu.Unlock()
	if containsStr(a.be.RPCInUse(), me) { // model prowadzony przez to urządzenie trzyma część we własnym rpc-serverze
		return true
	}
	for id, r := range a.cl.Reports() {
		if id != a.self.ID && time.Since(r.ReceivedAt) < 30*time.Second && containsStr(r.RPCUse, me) {
			return true
		}
	}
	return false
}

// releaseRPCPeers – bezczynny model podzielony między urządzenia jest zwalniany, gdy któreś z nich
// przestało udostępniać pamięć (bateria, temperatura, wstrzymanie) – wtedy może zatrzymać rpc-server.
func (a *Agent) releaseRPCPeers() {
	use := a.be.RPCInUse()
	if len(use) == 0 {
		return
	}
	for id, r := range a.cl.Reports() {
		if id == a.self.ID || r.Accepting || time.Since(r.ReceivedAt) > 30*time.Second {
			continue
		}
		if r.RPC != "" && containsStr(use, r.RPC) {
			logf("Zwalniam model %s – urządzenie %s przestało udostępniać pamięć (%s)", a.be.Loaded(), r.Name, r.Reason)
			a.be.Stop()
			return
		}
	}
}

// suitability – jak dobrze urządzenie nadaje się na koordynatora / do pracy (0..1).
func (a *Agent) suitability() float64 {
	a.mu.Lock()
	m := a.lastM
	a.mu.Unlock()
	s := 0.5
	if m.Battery < 0 {
		s += 0.3 // zasilanie sieciowe
	} else if m.Charging {
		s += 0.15
	} else {
		s -= 0.2
	}
	if isAndroid() {
		s -= 0.1
	}
	if m.RAMTotal > 6<<30 {
		s += 0.1
	}
	if m.Uptime > 600 {
		s += 0.1
	}
	switch a.cfg.Snapshot().Limits.Role {
	case "prefer":
		s += 0.35
	case "agent":
		s = 0
	}
	if s < 0 {
		s = 0
	}
	if s > 1.5 {
		s = 1.5
	}
	return s
}

func (a *Agent) electionPenalty() time.Duration {
	p := (1.5 - a.suitability()) * 3000
	return time.Duration(p) * time.Millisecond
}

// ---------- raport do koordynatora ----------

func (a *Agent) buildReport() *Report {
	cfg := a.cfg.Snapshot()
	a.mu.Lock()
	r := &Report{LeaseAware: true, ID: a.self.ID, Name: cfg.Name, HTTP: selfHTTP(), MAC: localMAC(), AppVersion: appVersion, Metrics: a.lastM,
		Accepting: a.accepting, Reason: a.reason, Threads: a.threads, RAMBudget: a.ramBudget, RAMLimit: a.ramLimit, RAMNote: a.ramNote,
		ForceStep: forceStep(cfg.Limits), SwapBudget: swapBudget(cfg.Limits, a.lastM),
		Slots: maxInt(1, cfg.Limits.Slots), RTT: map[string]float64{}, Limits: cfg.Limits, Dirs: cfg.Dirs, Bench: cfg.Bench}
	for id := range a.active {
		r.Running = append(r.Running, id)
	}
	for k, v := range a.rtt {
		r.RTT[k] = v
	}
	a.mu.Unlock()
	r.Models = a.be.Models()
	r.LoadedModel = a.be.Loaded()
	if lm, frac, took := a.be.Loading(); lm != "" {
		r.LoadingModel, r.LoadingPct, r.LoadingSec = lm, int(frac*100), int(took.Seconds())
	}
	for _, t := range cfg.Tools {
		ti := ToolInfo{Name: t.Name, Title: t.Title, Params: t.Params, MinRAMMB: t.MinRAMMB, Purpose: t.Purpose}
		if _, ok := toolCommand(t); !ok {
			ti.Missing = missingName(t)
		}
		r.Tools = append(r.Tools, ti)
	}
	r.RPCUse, r.RPCSplit = a.be.RPCInUse(), a.be.RPCShares()
	r.RPCShareLimit = cfg.Llama.ShareRAMMB
	r.RPCEnabled = cfg.Llama.ShareRAM
	port, issue := a.be.rpcStatus()
	r.RPCIssue = issue
	if port != 0 && r.RPCEnabled {
		cfg.Llama.RPCPort = port
		r.RPC = rpcEndpoint(cfg)
		r.RPCMemMB = cfg.Llama.ShareRAMMB
		if r.RPCMemMB == 0 {
			r.RPCMemMB = int(r.RAMBudget >> 20)
		}
	}
	r.Downloads = a.dl.List()
	r.DLKeepHours = cfg.DownloadsKeepHours
	var rel *Release
	a.cl.View(func(s *State) { rel = s.channelRelease() })
	r.Update = a.upd.status(rel)
	r.Caps = a.caps.Get()
	r.Web = a.web.Status()
	r.ModelFiles = scanModelFiles(cfg.Dirs.Models)
	for _, path := range cfg.LinkedModels {
		if m, err := diskModelAt(path, false); err == nil {
			r.LinkedModels = append(r.LinkedModels, m.ModelFile)
		}
	}
	r.Suitability = a.suitability()
	return r
}

// Never let a slow filesystem scan block presence reports. Only one scan
// runs at a time. While delayed, decline new work instead of claiming free RAM.
func (a *Agent) reportLoop(ctx context.Context) {
	a.pulse(ctx, func() time.Duration { return interval("report") }, a.buildReport, a.sendReport)
}
func (a *Agent) pulse(ctx context.Context, every func() time.Duration, build func() *Report, send func(*Report)) {
	tick := time.NewTicker(every())
	defer tick.Stop()
	done := make(chan *Report, 1)
	var last *Report
	pending := false
	for {
		if !pending && a.cfg.Snapshot().SetupDone {
			pending = true
			go func() { done <- build() }()
		}
		select {
		case <-ctx.Done():
			return
		case r := <-done:
			pending = false
			last = r
			send(r)
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				tick.Reset(every())
			}
		case <-tick.C:
			tick.Reset(every())
			if !pending {
				continue
			}
			r := Report{ID: a.self.ID, Name: a.self.Name, HTTP: selfHTTP()}
			if last != nil {
				r = *last
			}
			r.Accepting = false
			r.Reason = "Odświeżanie raportu urządzenia"
			if a.be != nil {
				port, issue := a.be.rpcStatus()
				r.RPCIssue = issue
				if port == 0 {
					r.RPC = ""
					r.RPCMemMB = 0
				}
			}
			a.mu.Lock()
			r.Running = nil
			for id := range a.active {
				r.Running = append(r.Running, id)
			}
			a.mu.Unlock()
			send(&r)
		}
	}
}
func (a *Agent) sendReport(r *Report) {
	addr, self := a.cl.LeaderHTTP(0)
	if self {
		a.cl.SubmitReport(r)
		return
	}
	if addr == "" {
		return
	}
	var resp struct {
		Known *bool `json:"known"`
	}
	if callJSON(context.Background(), "POST", "http://"+addr+"/internal/report", a.cfg.Snapshot().ClusterKey, r, &resp, 3*time.Second) == nil &&
		resp.Known != nil {
		a.notInSwarm.Store(!*resp.Known)
	}
}

func (a *Agent) measureRTT() {
	key := a.cfg.Snapshot().ClusterKey
	peers := map[string]string{}
	a.cl.View(func(s *State) {
		for id, n := range s.Nodes {
			if id != a.self.ID && n.HTTP != "" {
				peers[id] = n.HTTP
			}
		}
	})
	res := map[string]float64{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for id, addr := range peers {
		wg.Add(1)
		go func(id, addr string) {
			defer wg.Done()
			t := time.Now()
			if callJSON(context.Background(), "GET", "http://"+addr+"/internal/ping", key, nil, nil, interval("pingTimeout")) == nil {
				mu.Lock()
				res[id] = float64(time.Since(t).Microseconds()) / 1000
				mu.Unlock()
			}
		}(id, addr)
	}
	wg.Wait()
	a.mu.Lock()
	a.rtt = res
	a.mu.Unlock()
}

// ---------- zadania ----------

type activeRun struct {
	cancel context.CancelFunc
	lease  string
}

func (a *Agent) reconcileJobs(ctx context.Context) {
	var start []*Job
	a.mu.Lock()
	activeIDs := map[string]bool{}
	for id := range a.active {
		activeIDs[id] = true
	}
	a.mu.Unlock()
	keep := map[string]string{}
	a.cl.View(func(s *State) {
		for _, j := range s.Jobs {
			if j.Node == a.self.ID && j.Status == "running" {
				keep[j.ID] = j.Lease
				if !activeIDs[j.ID] {
					b, _ := json.Marshal(j)
					var cp Job
					json.Unmarshal(b, &cp)
					start = append(start, &cp)
				}
			}
		}
	})
	a.mu.Lock()
	for id, run := range a.active {
		if lease, ok := keep[id]; !ok || lease != run.lease {
			// Let the old goroutine wind down before starting the next attempt.
			run.cancel()
		}
	}
	for _, j := range start {
		jctx, cancel := context.WithCancel(ctx)
		a.active[j.ID] = activeRun{cancel, j.Lease}
		go a.runJob(jctx, j)
	}
	a.mu.Unlock()
}

type progressReq struct {
	Lease    string  `json:"lease,omitempty"`
	Job      string  `json:"job"`
	Node     string  `json:"node"`
	Partial  string  `json:"partial,omitempty"`
	Thinking string  `json:"thinking,omitempty"`
	Log      string  `json:"log,omitempty"`
	Progress float64 `json:"progress"`
	Note     string  `json:"note,omitempty"`
}

type doneReq struct {
	Lease    string     `json:"lease,omitempty"`
	Job      string     `json:"job"`
	Node     string     `json:"node"`
	Result   string     `json:"result"`
	Thinking string     `json:"thinking,omitempty"`
	Finish   string     `json:"finish"`
	Error    string     `json:"error,omitempty"`
	Retry    bool       `json:"retry,omitempty"`
	Log      string     `json:"log,omitempty"`
	Files    []doneFile `json:"files,omitempty"`
	Ctx      int        `json:"ctx,omitempty"`    // kontekst modelu (tokeny)
	Tokens   int        `json:"tokens,omitempty"` // rozmowa razem z odpowiedzią (tokeny)
	Speed    *genSpeed  `json:"speed,omitempty"`  // generation speed (tok/s)
}

type doneFile struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Size int64  `json:"size"`
}

func (a *Agent) finishJob(id, lease string) {
	a.mu.Lock()
	if c, ok := a.active[id]; ok && c.lease == lease {
		c.cancel()
		delete(a.active, id)
	}
	a.mu.Unlock()
}

// sendDone – wynik musi dotrzeć do koordynatora (ponawiamy także po zmianie koordynatora).
func (a *Agent) sendDone(d doneReq) {
	id := d.Job
	if len(id) > 6 {
		id = id[:6]
	}
	switch {
	case d.Error != "" && d.Retry:
		logf("Zadanie %s – błąd (do ponowienia): %s", id, shorten(d.Error, 300))
	case d.Error != "":
		logf("Zadanie %s – błąd: %s", id, shorten(d.Error, 300))
	default:
		info := ""
		if d.Tokens > 0 {
			info = fmt.Sprintf(", %d tokenów z %d", d.Tokens, d.Ctx)
		}
		if d.Speed != nil {
			info += fmt.Sprintf(", %.1f tok/s", d.Speed.TokS)
		}
		if len(d.Files) > 0 {
			info += fmt.Sprintf(", plików: %d", len(d.Files))
		}
		logf("Zadanie %s – gotowe (%s%s)", id, d.Finish, info)
	}
	for i := 0; i < 120; i++ {
		err := a.cl.forwardJSON("/internal/done", d, nil)
		if err == nil {
			return
		}
		if he, ok := err.(*httpStatusError); ok && he.Code == 409 {
			return
		}
		time.Sleep(2 * time.Second)
	}
}

func (a *Agent) runJob(ctx context.Context, j *Job) {
	defer a.finishJob(j.ID, j.Lease)
	started := time.Now()
	what := j.RunModel
	if j.Kind == "tool" {
		what = "narzędzie " + j.Tool
	}
	extra := ""
	if len(j.RPC) > 0 {
		extra = fmt.Sprintf(", model podzielony: %d urządzeń pomocniczych", len(j.RPC))
	}
	logf("Zadanie %s „%s” – start (%s%s)", j.ID[:6], shorten(j.Title, 80), what, extra)
	defer func() {
		if ctx.Err() != nil {
			// A coordinator update can cancel the lease after accepting /internal/done.
			completed := false
			a.cl.View(func(st *State) {
				cur := st.Jobs[j.ID]
				completed = cur != nil && cur.Lease == j.Lease && (cur.Status == "done" || cur.Status == "failed")
			})
			if completed {
				return
			}
			logf("Zadanie %s – przerwane po %s (anulowane albo przejęte przez inne urządzenie)", j.ID[:6], time.Since(started).Round(time.Second))
		}
	}()
	switch j.Kind {
	case "chat":
		a.runChat(ctx, j)
	case "tool":
		a.runTool(ctx, j)
	}
}

func (a *Agent) progress(ctx context.Context, p progressReq) bool {
	p.Node = a.self.ID
	err := a.cl.forwardJSON("/internal/progress", p, nil)
	if he, ok := err.(*httpStatusError); ok && he.Code == 409 {
		return false // zadanie już nie nasze
	}
	return true
}

// Chat job timing.

// runChat – loads the model (reporting load progress), streams the answer from the engine and
// sends partial text and "thinking" to the coordinator until done.
func (a *Agent) runChat(ctx context.Context, j *Job) {
	// Cleanup also runs when the coordinator cancels a stale generation
	// because an RPC helper vanished. Leave a successful cached model alone.
	if len(j.RPC) > 0 {
		defer func() {
			if ctx.Err() == nil {
				return
			}
			release := false
			a.cl.View(func(st *State) {
				current := st.Jobs[j.ID]
				release = current != nil && (current.Lease != j.Lease || current.Status == "queued" || current.Status == "paused" || current.Status == "failed")
			})
			if release {
				a.be.dropSplit(j.RunModel, j.RPC)
			}
		}()
	}
	a.mu.Lock()
	threads := a.threads
	a.mu.Unlock()
	statusMsg := func(s string) { a.progress(ctx, progressReq{Lease: j.Lease, Job: j.ID, Partial: j.Partial, Log: s}) }
	stopLoad, loadedModel := a.reportModelLoading(ctx, j)
	loadStart := time.Now()
	base, key, err := a.be.EnsureFull(ctx, j.RunModel, j.RPC, j.Split, threads, false, statusMsg)
	stopLoad()
	if m := loadedModel(); m != "" && err == nil {
		note := fmt.Sprintf("wczytano model %s w %s", m, time.Since(loadStart).Round(time.Second))
		a.progress(ctx, progressReq{Lease: j.Lease, Job: j.ID, Partial: j.Partial, Note: note, Log: note, Progress: 100})
	}
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		if retryable(err) {
			a.be.dropSplit(j.RunModel, j.RPC)
		}
		a.sendDone(doneReq{Lease: j.Lease, Job: j.ID, Node: a.self.ID, Error: err.Error(), Retry: retryable(err)})
		return
	}
	body, err := chatRequestBody(j, base)
	if err != nil {
		a.sendDone(doneReq{Lease: j.Lease, Job: j.ID, Node: a.self.ID, Error: "złe zapytanie: " + err.Error()})
		return
	}
	ans := newChatAnswer(j.Partial, j.Thinking)
	stop := make(chan struct{})
	go a.reportAnswer(ctx, j, ans, stop)
	var usage chatUsage
	finish, err := streamChat(ctx, base, key, body, ans.addText, ans.addThink, &usage)
	close(stop)
	if ctx.Err() != nil {
		return
	}
	final, finalThink := ans.snapshot()
	if err != nil {
		a.progress(ctx, progressReq{Lease: j.Lease, Job: j.ID, Partial: final, Thinking: finalThink})
		if retryable(err) {
			a.be.dropSplit(j.RunModel, j.RPC)
		}
		a.sendDone(doneReq{Lease: j.Lease, Job: j.ID, Node: a.self.ID, Error: err.Error(), Retry: retryable(err)})
		return
	}
	var speed *genSpeed
	if usage.Speed.valid() {
		speed = &usage.Speed
	}
	a.sendDone(doneReq{Lease: j.Lease, Job: j.ID, Node: a.self.ID, Result: final, Thinking: finalThink, Finish: finish, Files: a.saveRoutineFile(j, final),
		Ctx: a.be.Ctx(), Tokens: usage.Prompt + usage.Completion, Speed: speed})
}

// retryable – errors the engine rejected (e.g. unknown model architecture) are not retried.
func retryable(err error) bool {
	var rejected requestError
	return !errors.As(err, &rejected)
}

// reportModelLoading – Wczytywanie dużego modelu (np. z pamięci USB albo z wysyłaniem części przez
// Wi‑Fi) trwa minutami – co 10 s zgłaszamy postęp, żeby rój nie uznał zadania za zawieszone i nie
// zaczynał wczytywania od nowa. Returns stop() and the name of the model whose loading was seen.
func (a *Agent) reportModelLoading(ctx context.Context, j *Job) (stop func(), seen func() string) {
	done := make(chan struct{})
	var loadSeen atomic.Value
	go func() {
		t := time.NewTicker(interval("loading"))
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-ctx.Done():
				return
			case <-t.C:
				t.Reset(interval("loading"))
				m, frac, took := a.be.Loading()
				if m == "" {
					continue
				}
				note := fmt.Sprintf("wczytuję model %s do pamięci – %s", m, took.Round(time.Second))
				if frac > 0 {
					note = fmt.Sprintf("wczytuję model %s do pamięci – %d%% (%s)", m, int(frac*100), took.Round(time.Second))
				}
				loadSeen.Store(m)
				a.progress(ctx, progressReq{Lease: j.Lease, Job: j.ID, Partial: j.Partial, Note: note, Log: note, Progress: math.Max(1, frac*100)})
			}
		}
	}()
	return func() { close(done) }, func() string { m, _ := loadSeen.Load().(string); return m }
}

// chatRequestBody – the OpenAI request for the engine: the model actually used, the answer so far
// as the start of the assistant's reply (resume) and token usage from the built-in engine.
func chatRequestBody(j *Job, base string) (map[string]any, error) {
	var body map[string]any
	if err := json.Unmarshal(j.Request, &body); err != nil {
		return nil, err
	}
	body["model"] = j.RunModel
	if j.Partial != "" {
		msgs, _ := body["messages"].([]any)
		msgs = append(msgs, map[string]any{"role": "assistant", "content": j.Partial})
		body["messages"] = msgs
	}
	if strings.Contains(base, "127.0.0.1") {
		body["stream_options"] = map[string]any{"include_usage": true}
		body["cache_prompt"] = true // the next question reuses the processed conversation
	}
	return body, nil
}

// chatAnswer – answer text and "thinking" growing as the engine streams. strings.Builder keeps
// appending linear (string += was quadratic for long answers).
type chatAnswer struct {
	mu    sync.Mutex
	text  strings.Builder
	think strings.Builder
}

func newChatAnswer(text, think string) *chatAnswer {
	c := &chatAnswer{}
	c.text.WriteString(text)
	c.think.WriteString(think)
	return c
}

func (c *chatAnswer) addText(s string) {
	c.mu.Lock()
	c.text.WriteString(s)
	c.mu.Unlock()
}

func (c *chatAnswer) addThink(s string) {
	c.mu.Lock()
	c.think.WriteString(s)
	c.mu.Unlock()
}

func (c *chatAnswer) snapshot() (string, string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.text.String(), c.think.String()
}

// reportAnswer – sends the partial answer periodically; stops the job when the coordinator says
// it is no longer ours.
func (a *Agent) reportAnswer(ctx context.Context, j *Job, ans *chatAnswer, stop <-chan struct{}) {
	t := time.NewTicker(interval("chat"))
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ctx.Done():
			return
		case <-t.C:
			t.Reset(interval("chat"))
			cur, curThink := ans.snapshot()
			if !a.progress(ctx, progressReq{Lease: j.Lease, Job: j.ID, Partial: cur, Thinking: curThink}) {
				a.mu.Lock()
				if run, ok := a.active[j.ID]; ok && run.lease == j.Lease {
					run.cancel()
				}
				a.mu.Unlock()
				return
			}
		}
	}
}

var rePercent = regexp.MustCompile(`(\d{1,3}(?:[.,]\d+)?)\s*%`)

// Tool run limits.
const (
	toolDefaultTimeout = 6 * time.Hour // when the tool sets no timeout
	toolLogLines       = 60            // last output lines kept
	toolLogChars       = 6000          // log characters sent with progress
)

// runTool – runs a tool job: prepares parameters (fetching models/files), starts the program,
// reports its output and progress, and sends the result files.
func (a *Agent) runTool(ctx context.Context, j *Job) {
	cfg := a.cfg.Snapshot()
	tool := findTool(cfg.Tools, j.Tool)
	if tool == nil {
		a.sendDone(doneReq{Lease: j.Lease, Job: j.ID, Node: a.self.ID, Error: "brak narzędzia " + j.Tool + " na tym urządzeniu", Retry: true})
		return
	}
	outDir := filepath.Join(cfg.Dirs.Outputs, safeName(tool.Title), j.Created.Local().Format("2006-01-02_15-04")+"_"+j.ID[:6])
	_, statErr := os.Stat(outDir)
	resume := statErr == nil // the folder exists: an interrupted run continues there
	os.MkdirAll(outDir, 0o755)
	a.mu.Lock()
	threads, ram := a.threads, a.ramBudget
	a.mu.Unlock()
	pool := a.poolEndpoints()
	vals := map[string]string{"out": outDir, "threads": fmt.Sprint(threads), "job": j.ID, "rpc": strings.Join(pool, ","),
		"models": cfg.Dirs.Models, "tools": toolsRoot(cfg)}
	if err := a.resolveToolParams(ctx, j, tool, vals); err != nil {
		a.sendDone(doneReq{Lease: j.Lease, Job: j.ID, Node: a.self.ID, Error: err.Error(), Retry: true})
		return
	}
	subst := placeholderReplacer(vals)
	timeout := time.Duration(maxInt(1, tool.TimeoutMin)) * time.Minute
	if tool.TimeoutMin == 0 {
		timeout = toolDefaultTimeout
	}
	tctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	bin, ok := toolCommand(*tool)
	if !ok {
		a.sendDone(doneReq{Lease: j.Lease, Job: j.ID, Node: a.self.ID, Retry: true,
			Error: "na urządzeniu " + cfg.Name + " brakuje programu „" + tool.Command + "” – zainstaluj " + missingName(*tool) + " (Narzędzia → Programy)"})
		return
	}
	cmd := exec.CommandContext(tctx, subst(bin), toolArgs(tool.Args, vals, subst)...)
	if tool.WorkDir != "" {
		cmd.Dir = subst(tool.WorkDir)
	}
	cmd.Env = append(os.Environ(),
		"SWARM_OUT="+outDir, "SWARM_THREADS="+fmt.Sprint(threads), "SWARM_RAM_MB="+fmt.Sprint(ram>>20),
		"SWARM_JOB="+j.ID, "SWARM_RPC="+strings.Join(pool, ","), fmt.Sprintf("SWARM_RESUME=%v", resume), "OMP_NUM_THREADS="+fmt.Sprint(threads))
	if tool.Stdin != "" {
		cmd.Stdin = strings.NewReader(subst(tool.Stdin))
	}
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		a.sendDone(doneReq{Lease: j.Lease, Job: j.ID, Node: a.self.ID, Error: "nie można uruchomić: " + err.Error()})
		return
	}
	out := &toolOutput{}
	go out.read(pr)
	waitErr := make(chan error, 1)
	go func() { waitErr <- cmd.Wait(); pw.Close() }()
	note := ""
	if resume {
		note = "wznowiono w tym samym folderze"
	}
	err := a.watchTool(ctx, j, out, waitErr, note, cancel)
	lg := out.log()
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		if tctx.Err() == nil && killedBySystem(err) {
			forceKilled("narzędzie „" + tool.Title + "”")
		}
		retry := tctx.Err() == nil // przekroczenie czasu = bez ponawiania
		msg := "program zakończył się błędem: " + err.Error()
		if reason := strings.TrimSpace(redactSecrets(out.lastLines(4))); reason != "" {
			msg += " — " + shorten(reason, 400) // powód z wyjścia programu, nie samo „exit status N”
		}
		if lg != "" {
			logf("Zadanie %s – narzędzie „%s” zakończyło się błędem (%s). Wyjście programu:\n%s", j.ID, tool.Title, err.Error(), lg)
		}
		a.sendDone(doneReq{Lease: j.Lease, Job: j.ID, Node: a.self.ID, Error: msg, Log: lg, Retry: retry})
		return
	}
	files := toolOutputFiles(outDir, tool.OutputGlob)
	a.sendDone(doneReq{Lease: j.Lease, Job: j.ID, Node: a.self.ID, Result: fmt.Sprintf("Gotowe: %d plik(ów) w %s", len(files), outDir), Finish: "stop", Log: lg, Files: files})
}

// findTool – the tool with this name (the last definition wins, as before).
func findTool(tools []Tool, name string) *Tool {
	var tool *Tool
	for i := range tools {
		if tools[i].Name == name {
			tool = &tools[i]
		}
	}
	return tool
}

// resolveToolParams – parameter values: from the job, else the default; "model" parameters are
// fetched to this device and "file" parameters downloaded. Job parameters outside the definition
// (e.g. from the API) are kept unless they would override a built-in value.
func (a *Agent) resolveToolParams(ctx context.Context, j *Job, tool *Tool, vals map[string]string) error {
	for k, v := range j.Params {
		if _, ok := vals[k]; !ok {
			vals[k] = v
		}
	}
	for _, p := range tool.Params {
		v, ok := j.Params[p.Name]
		if !ok {
			v = p.Default
		}
		if p.Type == "model" && v != "" {
			path, err := a.ensureModelArg(ctx, v, func(msg string) { a.progress(ctx, progressReq{Lease: j.Lease, Job: j.ID, Log: msg}) })
			if err != nil {
				return fmt.Errorf("model: %w", err)
			}
			v = path
		}
		if p.Type == "file" && v != "" {
			path, err := a.ensureLocalFile(ctx, v)
			if err != nil {
				return fmt.Errorf("nie udało się pobrać pliku wejściowego: %w", err)
			}
			v = path
		}
		vals[p.Name] = v
	}
	return nil
}

// placeholderReplacer – replaces {name} with values; the second pass handles placeholders inside
// values (e.g. {models} in a parameter).
func placeholderReplacer(vals map[string]string) func(string) string {
	return func(s string) string {
		for pass := 0; pass < 2; pass++ {
			for k, v := range vals {
				s = strings.ReplaceAll(s, "{"+k+"}", v)
			}
		}
		return s
	}
}

// watchTool – reports log and progress until the program ends; stops it when the coordinator no
// longer wants the job.
func (a *Agent) watchTool(ctx context.Context, j *Job, out *toolOutput, waitErr <-chan error, note string, cancel func()) error {
	t := time.NewTicker(interval("tool"))
	defer t.Stop()
	for {
		select {
		case err := <-waitErr:
			return err
		case <-t.C:
			t.Reset(interval("tool"))
			lg, p := out.snapshot()
			if !a.progress(ctx, progressReq{Lease: j.Lease, Job: j.ID, Log: tail(lg, toolLogChars), Progress: p, Note: note}) {
				cancel()
			}
		}
	}
}

// toolOutput – the last lines of a program's output and the last percentage seen in it.
type toolOutput struct {
	mu    sync.Mutex
	lines []string
	prog  float64
}

func (o *toolOutput) read(r io.Reader) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	sc.Split(scanLinesCR)
	for sc.Scan() {
		o.add(sc.Text())
	}
}

func (o *toolOutput) add(l string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if strings.TrimSpace(l) != "" {
		o.lines = append(o.lines, l)
		if len(o.lines) > toolLogLines {
			o.lines = o.lines[len(o.lines)-toolLogLines:]
		}
	}
	if p, ok := lastPercent(l); ok {
		o.prog = p
	}
}

func (o *toolOutput) snapshot() (string, float64) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return strings.Join(o.lines, "\n"), o.prog
}

func (o *toolOutput) log() string {
	lg, _ := o.snapshot()
	return tail(lg, toolLogChars)
}

// lastLines – ostatnie n niepustych linii wyjścia programu, do zwięzłego powodu błędu.
func (o *toolOutput) lastLines(n int) string {
	o.mu.Lock()
	defer o.mu.Unlock()
	ls := o.lines
	if len(ls) > n {
		ls = ls[len(ls)-n:]
	}
	return strings.Join(ls, " · ")
}

// lastPercent – the last percentage (0–100, comma or dot) in an output line.
func lastPercent(l string) (float64, bool) {
	m := rePercent.FindAllStringSubmatch(l, -1)
	if m == nil {
		return 0, false
	}
	var f float64
	fmt.Sscanf(strings.ReplaceAll(m[len(m)-1][1], ",", "."), "%f", &f)
	return f, f >= 0 && f <= 100
}

// toolOutputFiles – result files in outDir matching the tool's patterns ("*.wav;*.mp3", default all).
func toolOutputFiles(outDir, glob string) []doneFile {
	if glob == "" {
		glob = "*"
	}
	patterns := strings.Split(glob, ";")
	var files []doneFile
	filepath.Walk(outDir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		for _, g := range patterns {
			if ok, _ := filepath.Match(strings.TrimSpace(g), info.Name()); ok {
				files = append(files, doneFile{Name: info.Name(), Path: p, Size: info.Size()})
				break
			}
		}
		return nil
	})
	return files
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}

// scanLinesCR – dzieli także po \r (paski postępu typu tqdm).
func scanLinesCR(data []byte, atEOF bool) (int, []byte, error) {
	for i, b := range data {
		if b == '\n' || b == '\r' {
			return i + 1, data[:i], nil
		}
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}

// ---------- pliki ----------

func (a *Agent) fileSource(id string) (FileEntry, string, bool) {
	var fe FileEntry
	var addr string
	found := false
	a.cl.View(func(s *State) {
		f, ok := s.Files[id]
		if !ok {
			return
		}
		fe = *f
		found = true
		for _, r := range f.Replicas {
			if r == a.self.ID {
				addr = "self"
				return
			}
		}
		for _, r := range f.Replicas {
			if n := s.Nodes[r]; n != nil && n.HTTP != "" {
				addr = n.HTTP
				return
			}
		}
	})
	return fe, addr, found
}

func (a *Agent) ensureLocalFile(ctx context.Context, id string) (string, error) {
	fe, addr, ok := a.fileSource(id)
	if !ok {
		return "", fmt.Errorf("nie ma pliku %s", id)
	}
	if addr == "self" {
		return fe.Paths[a.self.ID], nil
	}
	dst := filepath.Join(a.cfg.Snapshot().Dirs.Cache, "wejscie", id+"_"+safeName(fe.Name))
	if st, err := os.Stat(dst); err == nil && st.Size() == fe.Size {
		return dst, nil
	}
	return dst, a.pullFile(ctx, addr, id, dst)
}

func (a *Agent) pullFile(ctx context.Context, addr, id, dst string) error {
	os.MkdirAll(filepath.Dir(dst), 0o755)
	req, _ := http.NewRequestWithContext(ctx, "GET", "http://"+addr+"/internal/file/"+id, nil)
	req.Header.Set("Authorization", "Bearer "+a.cfg.Snapshot().ClusterKey)
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	tmp := dst + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, resp.Body)
	f.Close()
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

// syncFiles – pobiera kopie plików, które mają trafić na to urządzenie.
func (a *Agent) syncFiles() {
	type todo struct {
		fe   FileEntry
		addr string
		job  string
	}
	var list []todo
	a.cl.View(func(s *State) {
		for _, f := range s.Files {
			want, have := false, false
			for _, t := range f.Targets {
				if t == a.self.ID {
					want = true
				}
			}
			for _, r := range f.Replicas {
				if r == a.self.ID {
					have = true
				}
			}
			if !want || have {
				continue
			}
			for _, r := range f.Replicas {
				if n := s.Nodes[r]; n != nil && n.HTTP != "" {
					title := ""
					if j := s.Jobs[f.Job]; j != nil {
						title = j.Title
					}
					list = append(list, todo{fe: *f, addr: n.HTTP, job: title})
					break
				}
			}
		}
	})
	cfg := a.cfg.Snapshot()
	for _, t := range list {
		a.mu.Lock()
		if a.pulling[t.fe.ID] {
			a.mu.Unlock()
			continue
		}
		a.pulling[t.fe.ID] = true
		a.mu.Unlock()
		go func(t todo) {
			defer func() { a.mu.Lock(); delete(a.pulling, t.fe.ID); a.mu.Unlock() }()
			dir := cfg.Dirs.Downloads
			if t.fe.Kind == "output" {
				sub := "Inne"
				if t.job != "" {
					sub = safeName(t.job)
				}
				dir = filepath.Join(cfg.Dirs.Outputs, sub)
			}
			dst := uniquePath(filepath.Join(dir, safeName(t.fe.Name)))
			if err := a.pullFile(context.Background(), t.addr, t.fe.ID, dst); err != nil {
				logf("Kopia pliku %s nieudana: %v", t.fe.Name, err)
				return
			}
			a.cl.forwardJSON("/internal/file-replica", map[string]string{"id": t.fe.ID, "node": a.self.ID, "path": dst}, nil)
		}(t)
	}
}

func uniquePath(p string) string {
	if _, err := os.Stat(p); os.IsNotExist(err) {
		return p
	}
	ext := filepath.Ext(p)
	base := strings.TrimSuffix(p, ext)
	for i := 2; i < 1000; i++ {
		q := fmt.Sprintf("%s (%d)%s", base, i, ext)
		if _, err := os.Stat(q); os.IsNotExist(err) {
			return q
		}
	}
	return p
}

// poolEndpoints – urządzenia z puli mocy (rpc-server ggml), z których mogą korzystać
// silniki oparte na ggml (llama.cpp, stable-diffusion.cpp, acestep.cpp…).
func (a *Agent) poolEndpoints() []string {
	var out []string
	for id, r := range a.cl.Reports() {
		if id != a.self.ID && r.RPC != "" && r.Accepting && time.Since(r.ReceivedAt) < 20*time.Second {
			out = append(out, r.RPC)
		}
	}
	return out
}

var rePlaceholder = regexp.MustCompile(`\{([A-Za-z0-9_]+)\}`)

// toolArgs – argumenty narzędzia. Fragment w nawiasach kwadratowych, np. „[-i {image}]”,
// jest opcjonalny: trafia do polecenia tylko wtedy, gdy wszystkie jego parametry mają wartość.
func toolArgs(tmpl []string, vals map[string]string, subst func(string) string) []string {
	var args []string
	for _, x := range tmpl {
		if len(x) > 2 && strings.HasPrefix(x, "[") && strings.HasSuffix(x, "]") {
			inner := x[1 : len(x)-1]
			ok := true
			for _, m := range rePlaceholder.FindAllStringSubmatch(inner, -1) {
				if strings.TrimSpace(vals[m[1]]) == "" {
					ok = false
				}
			}
			if ok {
				for _, part := range strings.Fields(inner) {
					args = append(args, subst(part))
				}
			}
			continue
		}
		args = append(args, subst(x))
	}
	return args
}
