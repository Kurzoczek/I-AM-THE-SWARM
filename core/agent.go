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
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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
	ID           string               `json:"id"`
	Name         string               `json:"name"`
	HTTP         string               `json:"http"`
	MAC          string               `json:"mac,omitempty"`
	Update       UpdateStatus         `json:"update"`
	AppVersion   string               `json:"appVersion"`
	Metrics      Metrics              `json:"metrics"`
	Accepting    bool                 `json:"accepting"`
	Reason       string               `json:"reason"`
	Threads      int                  `json:"threads"`
	RAMBudget    uint64               `json:"ramBudget"`
	RAMLimit     uint64               `json:"ramLimit,omitempty"`
	RAMNote      string               `json:"ramNote,omitempty"`
	SwapBudget   uint64               `json:"swapBudget,omitempty"` // swap, z którego rój skorzysta, gdy zabraknie RAM
	ForceStep    int                  `json:"forceStep,omitempty"`  // tryb Wymuś: o ile kroków złagodzony
	RPCSplit     []float64            `json:"rpcSplit,omitempty"`   // udziały urządzeń z RPCUse w wczytanym modelu
	Slots        int                  `json:"slots"`
	Running      []string             `json:"running"`
	Models       []ModelInfo          `json:"models"`
	LoadedModel  string               `json:"loadedModel"`
	Tools        []ToolInfo           `json:"tools"`
	RPC          string               `json:"rpc,omitempty"`
	RPCMemMB     int                  `json:"rpcMemMb,omitempty"`
	RPCUse       []string             `json:"rpcUse,omitempty"`       // rpc-servery innych urządzeń z częścią wczytanego tu modelu
	LoadingModel string               `json:"loadingModel,omitempty"` // model właśnie wczytywany do pamięci
	LoadingPct   int                  `json:"loadingPct,omitempty"`
	LoadingSec   int                  `json:"loadingSec,omitempty"`
	Bench        *BenchResult         `json:"bench,omitempty"`
	RTT          map[string]float64   `json:"rtt"`
	Limits       Limits               `json:"limits"`
	Dirs         Dirs                 `json:"dirs"`
	Downloads    []*DownloadInfo      `json:"downloads,omitempty"`
	Suitability  float64              `json:"suitability"`
	Caps         []string             `json:"caps"`
	NativeOK     []string             `json:"nativeOk"`
	Services     map[string]SvcStatus `json:"services"`
	Web          WebStatus            `json:"web"`
	ModelFiles   []ModelFile          `json:"modelFiles"`
	ReceivedAt   time.Time            `json:"receivedAt"`
}

type Agent struct {
	cfg  *Config
	cl   *Cluster
	mc   *metricsCollector
	be   *Backend
	dl   *Downloader
	svc  *ServiceRunner
	web  *WebHost
	self NodeInfo

	draining atomic.Bool // przed aktualizacją: nie przyjmuje nowych zadań

	mu             sync.Mutex
	active         map[string]context.CancelFunc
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
		active: map[string]context.CancelFunc{}, rtt: map[string]float64{}, pulling: map[string]bool{}, accepting: true}
	a.dl = newDownloader(cfg, a.be)
	a.svc = newServiceRunner(a)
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
	go a.loop(ctx, 1500*time.Millisecond, a.report)
	go a.loop(ctx, 5*time.Second, a.adapt)
	go a.loop(ctx, 3*time.Second, a.syncFiles)
	go a.loop(ctx, 6*time.Second, a.measureRTT)
	go a.loop(ctx, 20*time.Second, a.syncModels)
	go a.loop(ctx, 60*time.Second, a.cleanFiles)
	go a.loop(ctx, 5*time.Second, func() {
		if a.cfg.Snapshot().SetupDone {
			a.svc.Reconcile()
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
	threads := cores - 1
	if isAndroid() {
		threads = maxInt(1, cores/2) // zwykle połowa to szybkie rdzenie
	}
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
		if !busy && m.CPUPercent > 85 && !a.rpcNeeded(cfg) && !a.be.UsedWithin(time.Minute) {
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
	a.be.rpcThreads = threads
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

func (a *Agent) rpcEndpoint(cfg Config) string {
	return fmt.Sprintf("%s:%d", strings.Split(selfHTTP(), ":")[0], cfg.Llama.RPCPort)
}

// rpcNeeded – czy któreś urządzenie ma wczytany model z częścią w rpc-serverze tego urządzenia.
func (a *Agent) rpcNeeded(cfg Config) bool {
	me := a.rpcEndpoint(cfg)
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
	r := &Report{ID: a.self.ID, Name: cfg.Name, HTTP: selfHTTP(), MAC: localMAC(), AppVersion: appVersion, Metrics: a.lastM,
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
	if a.be.RPCRunning() {
		r.RPC = a.rpcEndpoint(cfg)
		r.RPCMemMB = cfg.Llama.ShareRAMMB
		if r.RPCMemMB == 0 {
			r.RPCMemMB = int(a.ramBudget >> 20)
		}
	}
	r.Downloads = a.dl.List()
	var rel *Release
	a.cl.View(func(s *State) { rel = s.channelRelease() })
	r.Update = a.upd.status(rel)
	r.Caps = a.svc.Caps()
	var specs []ServiceSpec
	a.cl.View(func(st *State) { specs = append(specs, st.Settings.Services...) })
	r.NativeOK = a.svc.NativeOK(specs)
	r.Services = a.svc.Statuses()
	r.Web = a.web.Status()
	r.ModelFiles = scanModelFiles(cfg.Dirs.Models)
	r.Suitability = a.suitability()
	return r
}

func (a *Agent) report() {
	if !a.cfg.Snapshot().SetupDone {
		return
	}
	r := a.buildReport()
	addr, self := a.cl.LeaderHTTP(0)
	if self {
		a.cl.SubmitReport(r)
		return
	}
	if addr == "" {
		return
	}
	callJSON(context.Background(), "POST", "http://"+addr+"/internal/report", a.cfg.Snapshot().ClusterKey, r, nil, 3*time.Second)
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
			if callJSON(context.Background(), "GET", "http://"+addr+"/internal/ping", key, nil, nil, 2*time.Second) == nil {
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

func (a *Agent) reconcileJobs(ctx context.Context) {
	var start []*Job
	a.mu.Lock()
	activeIDs := map[string]bool{}
	for id := range a.active {
		activeIDs[id] = true
	}
	a.mu.Unlock()
	keep := map[string]bool{}
	a.cl.View(func(s *State) {
		for _, j := range s.Jobs {
			if j.Node == a.self.ID && j.Status == "running" {
				keep[j.ID] = true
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
	for id, cancel := range a.active {
		if !keep[id] {
			cancel() // zadanie anulowane lub przeniesione
			delete(a.active, id)
		}
	}
	for _, j := range start {
		jctx, cancel := context.WithCancel(ctx)
		a.active[j.ID] = cancel
		go a.runJob(jctx, j)
	}
	a.mu.Unlock()
}

type progressReq struct {
	Job      string  `json:"job"`
	Node     string  `json:"node"`
	Partial  string  `json:"partial,omitempty"`
	Thinking string  `json:"thinking,omitempty"`
	Log      string  `json:"log,omitempty"`
	Progress float64 `json:"progress"`
	Note     string  `json:"note,omitempty"`
}

type doneReq struct {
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
}

type doneFile struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Size int64  `json:"size"`
}

func (a *Agent) finishJob(id string) {
	a.mu.Lock()
	if c, ok := a.active[id]; ok {
		c()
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
	defer a.finishJob(j.ID)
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

func (a *Agent) runChat(ctx context.Context, j *Job) {
	a.mu.Lock()
	threads := a.threads
	a.mu.Unlock()
	statusMsg := func(s string) { a.progress(ctx, progressReq{Job: j.ID, Partial: j.Partial, Log: s}) }
	// Wczytywanie dużego modelu (np. z pamięci USB albo z wysyłaniem części przez Wi‑Fi) trwa minutami –
	// co 10 s zgłaszamy postęp, żeby rój nie uznał zadania za zawieszone i nie zaczynał wczytywania od nowa.
	loadDone := make(chan struct{})
	var loadSeen atomic.Value // nazwa modelu, jeśli wczytywanie było widoczne
	go func() {
		t := time.NewTicker(10 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-loadDone:
				return
			case <-ctx.Done():
				return
			case <-t.C:
				if m, frac, took := a.be.Loading(); m != "" {
					note := fmt.Sprintf("wczytuję model %s do pamięci – %s", m, took.Round(time.Second))
					if frac > 0 {
						note = fmt.Sprintf("wczytuję model %s do pamięci – %d%% (%s)", m, int(frac*100), took.Round(time.Second))
					}
					loadSeen.Store(m)
					a.progress(ctx, progressReq{Job: j.ID, Partial: j.Partial, Note: note, Log: note, Progress: math.Max(1, frac*100)})
				}
			}
		}
	}()
	loadStart := time.Now()
	base, key, err := a.be.EnsureFull(ctx, j.RunModel, j.RPC, j.Split, threads, false, statusMsg)
	close(loadDone)
	if m, _ := loadSeen.Load().(string); m != "" && err == nil {
		note := fmt.Sprintf("wczytano model %s w %s", m, time.Since(loadStart).Round(time.Second))
		a.progress(ctx, progressReq{Job: j.ID, Partial: j.Partial, Note: note, Log: note, Progress: 100})
	}
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		var rejected requestError // np. silnik nie zna architektury modelu – ponawianie nic nie da
		a.sendDone(doneReq{Job: j.ID, Node: a.self.ID, Error: err.Error(), Retry: !errors.As(err, &rejected)})
		return
	}
	var body map[string]any
	if err := json.Unmarshal(j.Request, &body); err != nil {
		a.sendDone(doneReq{Job: j.ID, Node: a.self.ID, Error: "złe zapytanie: " + err.Error()})
		return
	}
	body["model"] = j.RunModel
	if !strings.Contains(base, "127.0.0.1") {
		// zewnętrzny serwer – nazwa modelu bez zmian
	}
	text := j.Partial
	if text != "" {
		// wznowienie: dopisujemy dotychczasową odpowiedź jako początek wypowiedzi asystenta
		msgs, _ := body["messages"].([]any)
		msgs = append(msgs, map[string]any{"role": "assistant", "content": text})
		body["messages"] = msgs
	}
	var mu sync.Mutex
	think := j.Thinking
	lastSent := time.Now()
	stop := make(chan struct{})
	go func() { // okresowe raporty postępu
		t := time.NewTicker(800 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ctx.Done():
				return
			case <-t.C:
				mu.Lock()
				cur, curThink := text, think
				mu.Unlock()
				if !a.progress(ctx, progressReq{Job: j.ID, Partial: cur, Thinking: curThink}) {
					a.finishJob(j.ID)
					return
				}
				lastSent = time.Now()
			}
		}
	}()
	var usage chatUsage
	if strings.Contains(base, "127.0.0.1") {
		body["stream_options"] = map[string]any{"include_usage": true}
	}
	finish, err := streamChat(ctx, base, key, body, func(s string) {
		mu.Lock()
		text += s
		mu.Unlock()
	}, func(s string) {
		mu.Lock()
		think += s
		mu.Unlock()
	}, &usage)
	close(stop)
	_ = lastSent
	if ctx.Err() != nil {
		return
	}
	mu.Lock()
	final, finalThink := text, think
	mu.Unlock()
	if err != nil {
		a.progress(ctx, progressReq{Job: j.ID, Partial: final, Thinking: finalThink})
		var rejected requestError
		a.sendDone(doneReq{Job: j.ID, Node: a.self.ID, Error: err.Error(), Retry: !errors.As(err, &rejected)})
		return
	}
	a.sendDone(doneReq{Job: j.ID, Node: a.self.ID, Result: final, Thinking: finalThink, Finish: finish, Files: a.saveRoutineFile(j, final),
		Ctx: a.be.Ctx(), Tokens: usage.Prompt + usage.Completion})
}

var rePercent = regexp.MustCompile(`(\d{1,3}(?:[.,]\d+)?)\s*%`)

func (a *Agent) runTool(ctx context.Context, j *Job) {
	cfg := a.cfg.Snapshot()
	var tool *Tool
	for i := range cfg.Tools {
		if cfg.Tools[i].Name == j.Tool {
			tool = &cfg.Tools[i]
		}
	}
	if tool == nil {
		a.sendDone(doneReq{Job: j.ID, Node: a.self.ID, Error: "brak narzędzia " + j.Tool + " na tym urządzeniu", Retry: true})
		return
	}
	stamp := j.Created.Local().Format("2006-01-02_15-04")
	outDir := filepath.Join(cfg.Dirs.Outputs, safeName(tool.Title), stamp+"_"+j.ID[:6])
	resume := false
	if _, err := os.Stat(outDir); err == nil {
		resume = true
	}
	os.MkdirAll(outDir, 0o755)
	a.mu.Lock()
	threads := a.threads
	ram := a.ramBudget
	a.mu.Unlock()

	pool := a.poolEndpoints()
	vals := map[string]string{"out": outDir, "threads": fmt.Sprint(threads), "job": j.ID, "rpc": strings.Join(pool, ","),
		"models": cfg.Dirs.Models, "tools": toolsRoot(cfg)}
	for k, v := range j.Params { // także parametry spoza definicji (np. z API)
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
			path, err := a.ensureModelArg(ctx, v, func(msg string) { a.progress(ctx, progressReq{Job: j.ID, Log: msg}) })
			if err != nil {
				a.sendDone(doneReq{Job: j.ID, Node: a.self.ID, Error: "model: " + err.Error(), Retry: true})
				return
			}
			v = path
		}
		if p.Type == "file" && v != "" {
			path, err := a.ensureLocalFile(ctx, v)
			if err != nil {
				a.sendDone(doneReq{Job: j.ID, Node: a.self.ID, Error: "nie udało się pobrać pliku wejściowego: " + err.Error(), Retry: true})
				return
			}
			v = path
		}
		vals[p.Name] = v
	}
	subst := func(s string) string {
		for pass := 0; pass < 2; pass++ { // drugi przebieg: {models} itp. wewnątrz wartości parametrów
			for k, v := range vals {
				s = strings.ReplaceAll(s, "{"+k+"}", v)
			}
		}
		return s
	}
	args := toolArgs(tool.Args, vals, subst)
	timeout := time.Duration(maxInt(1, tool.TimeoutMin)) * time.Minute
	if tool.TimeoutMin == 0 {
		timeout = 6 * time.Hour
	}
	tctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	bin, ok := toolCommand(*tool)
	if !ok {
		a.sendDone(doneReq{Job: j.ID, Node: a.self.ID, Retry: true,
			Error: "na urządzeniu " + cfg.Name + " brakuje programu „" + tool.Command + "” – zainstaluj " + missingName(*tool) + " (Narzędzia → Programy)"})
		return
	}
	cmd := exec.CommandContext(tctx, subst(bin), args...)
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
	var logLines []string
	var prog float64
	var mu sync.Mutex
	if err := cmd.Start(); err != nil {
		a.sendDone(doneReq{Job: j.ID, Node: a.self.ID, Error: "nie można uruchomić: " + err.Error()})
		return
	}
	go func() {
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 64*1024), 1<<20)
		sc.Split(scanLinesCR)
		for sc.Scan() {
			l := sc.Text()
			mu.Lock()
			if strings.TrimSpace(l) != "" {
				logLines = append(logLines, l)
				if len(logLines) > 60 {
					logLines = logLines[len(logLines)-60:]
				}
			}
			if m := rePercent.FindAllStringSubmatch(l, -1); m != nil {
				var f float64
				fmt.Sscanf(strings.ReplaceAll(m[len(m)-1][1], ",", "."), "%f", &f)
				if f >= 0 && f <= 100 {
					prog = f
				}
			}
			mu.Unlock()
		}
	}()
	waitErr := make(chan error, 1)
	go func() { waitErr <- cmd.Wait(); pw.Close() }()
	note := ""
	if resume {
		note = "wznowiono w tym samym folderze"
	}
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	var err error
loop:
	for {
		select {
		case err = <-waitErr:
			break loop
		case <-t.C:
			mu.Lock()
			lg := strings.Join(logLines, "\n")
			p := prog
			mu.Unlock()
			if !a.progress(ctx, progressReq{Job: j.ID, Log: tail(lg, 6000), Progress: p, Note: note}) {
				cancel()
			}
		}
	}
	mu.Lock()
	lg := tail(strings.Join(logLines, "\n"), 6000)
	mu.Unlock()
	if ctx.Err() != nil {
		return
	}
	if err != nil {
		if tctx.Err() == nil && killedBySystem(err) {
			forceKilled("narzędzie „" + tool.Title + "”")
		}
		retry := tctx.Err() == nil // przekroczenie czasu = bez ponawiania
		a.sendDone(doneReq{Job: j.ID, Node: a.self.ID, Error: "program zakończył się błędem: " + err.Error(), Log: lg, Retry: retry})
		return
	}
	glob := tool.OutputGlob
	if glob == "" {
		glob = "*"
	}
	var files []doneFile
	filepath.Walk(outDir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		for _, g := range strings.Split(glob, ";") {
			if ok, _ := filepath.Match(strings.TrimSpace(g), info.Name()); ok {
				files = append(files, doneFile{Name: info.Name(), Path: p, Size: info.Size()})
				break
			}
		}
		return nil
	})
	a.sendDone(doneReq{Job: j.ID, Node: a.self.ID, Result: fmt.Sprintf("Gotowe: %d plik(ów) w %s", len(files), outDir), Finish: "stop", Log: lg, Files: files})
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
