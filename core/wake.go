package main

// Dołączanie do roju za zgodą.
//
// Gdy urządzenie, które już należało do roju, uruchamia się samo (start systemu, logowanie,
// połączenie z Wi‑Fi), w trybie „zapytaj” NIE dołącza od razu: prosi o zgodę. Zgodę można dać
//   • bezpośrednio na urządzeniu (powiadomienie / okienko / panel tego urządzenia), albo
//   • pośrednio – w panelu koordynatora (lub dowolnego urządzenia roju): „Zgoda”, „Odmowa”,
//     „Zawsze zezwalaj temu urządzeniu”.
//
// Tryby (ustawienie na każdym urządzeniu, Config.AutoJoin):
//   ask  – pytaj o zgodę (domyślnie),
//   auto – dołączaj bez pytania,
//   off  – nie uruchamiaj się samo (tylko ręcznie).

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type WakeReq struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Platform string    `json:"platform"`
	Addr     string    `json:"addr"`
	T        time.Time `json:"t"`
	Status   string    `json:"status"` // pending | approved | rejected
	By       string    `json:"by,omitempty"`
}

// ---------- koordynator ----------

func (s *State) pruneWake() {
	for id, w := range s.WakeRequests {
		if time.Since(w.T) > 20*time.Minute || (w.Status != "pending" && time.Since(w.T) > 5*time.Minute) {
			delete(s.WakeRequests, id)
		}
	}
}

func (a *App) handleWakeRequest(w http.ResponseWriter, r *http.Request) {
	var q struct {
		ID, Name, Platform, Addr string
		Cancel                   bool
	}
	if err := readJSON(r, &q); err != nil || q.ID == "" {
		httpErr(w, 400, "brak id")
		return
	}
	status := "pending"
	_, err := a.cl.Apply(func(st *State) {
		st.pruneWake()
		if st.Nodes[q.ID] == nil {
			status = "unknown"
			return
		}
		if q.Cancel {
			delete(st.WakeRequests, q.ID)
			status = "cancelled"
			return
		}
		if old := st.WakeRequests[q.ID]; old != nil && (old.Status == "pending" || time.Since(old.T) < 30*time.Second) {
			old.T = time.Now() // ponowione pytanie – odświeżamy
			status = old.Status
			return
		}
		wr := &WakeReq{ID: q.ID, Name: q.Name, Platform: q.Platform, Addr: q.Addr, T: time.Now(), Status: "pending"}
		if containsStr(st.Settings.WakeAutoApprove, q.ID) {
			wr.Status, wr.By = "approved", "zawsze zezwalaj"
			st.addEvent("ok", "Urządzenie "+st.nodeName(q.ID)+" wróciło do sieci – dołącza (zawsze zezwalaj)")
		} else {
			st.addEvent("warn", "Urządzenie "+st.nodeName(q.ID)+" wróciło do sieci i prosi o zgodę na dołączenie")
		}
		st.WakeRequests[q.ID] = wr
		status = wr.Status
	})
	if err != nil {
		httpErr(w, 503, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"status": status})
}

func (a *App) handleWakeStatus(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	status := "none"
	a.cl.View(func(s *State) {
		if wr := s.WakeRequests[id]; wr != nil {
			status = wr.Status
		}
	})
	writeJSON(w, 200, map[string]any{"status": status, "leader": a.cl.IsLeader()})
}

// handleWakeDecision – panel: zgoda / odmowa / zawsze zezwalaj.
func (a *App) handleWakeDecision(w http.ResponseWriter, r *http.Request) {
	var q struct{ ID, Action string }
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	by := "panel"
	if isLocalRequest(r) {
		by = "koordynator"
	}
	_, err := a.cl.Apply(func(st *State) {
		wr := st.WakeRequests[q.ID]
		switch q.Action {
		case "approve", "always":
			if wr != nil {
				wr.Status, wr.By, wr.T = "approved", by, time.Now()
			}
			if q.Action == "always" {
				st.Settings.WakeAutoApprove = appendUnique(st.Settings.WakeAutoApprove, q.ID)
				st.SettingsAt = time.Now()
			}
			st.addEvent("ok", "Zgoda na dołączenie: "+st.nodeName(q.ID))
		case "reject":
			if wr != nil {
				wr.Status, wr.By, wr.T = "rejected", by, time.Now()
			}
			st.addEvent("info", "Odmowa dołączenia: "+st.nodeName(q.ID))
		case "forget": // usuń z „zawsze zezwalaj”
			var keep []string
			for _, x := range st.Settings.WakeAutoApprove {
				if x != q.ID {
					keep = append(keep, x)
				}
			}
			st.Settings.WakeAutoApprove = keep
			st.SettingsAt = time.Now()
		}
	})
	if err != nil {
		httpErr(w, 503, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// ---------- urządzenie: szukanie koordynatora i prośba o zgodę ----------

type wakeClient struct {
	cfg     Config
	dataDir string
	status  func(code, msg string)
}

// candidates – adresy innych urządzeń: rozgłoszenia UDP (najpierw koordynator) + zapisany stan.
func (w *wakeClient) candidates(listen time.Duration) []string {
	var out []string
	seen := map[string]bool{}
	add := func(a string) {
		if a != "" && !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	}
	tag := clusterTag(w.cfg.ClusterKey)
	if pc, err := listenUDPShared(fmt.Sprintf(":%d", w.cfg.DiscPort)); err == nil {
		pc.SetReadDeadline(time.Now().Add(listen))
		buf := make([]byte, 4096)
		var leaders, others []string
		for {
			n, _, err := pc.ReadFrom(buf)
			if err != nil {
				break
			}
			var b Beacon
			if json.Unmarshal(buf[:n], &b) != nil || b.Tag != tag || b.ID == w.cfg.NodeID {
				continue
			}
			if b.Leader {
				leaders = append(leaders, b.HTTP)
			} else {
				others = append(others, b.HTTP)
			}
		}
		pc.Close()
		for _, a := range append(leaders, others...) {
			add(a)
		}
	}
	if b, err := os.ReadFile(filepath.Join(w.dataDir, "state.json")); err == nil {
		var s State
		if json.Unmarshal(b, &s) == nil {
			if n := s.Nodes[s.Leader]; n != nil && s.Leader != w.cfg.NodeID {
				add(n.HTTP)
			}
			for id, n := range s.Nodes {
				if id != w.cfg.NodeID {
					add(n.HTTP)
				}
			}
		}
	}
	for _, a := range w.cfg.Seeds {
		add(a)
	}
	return out
}

func (w *wakeClient) findLeader() string {
	for _, addr := range w.candidates(3 * time.Second) {
		var p pingResp
		if callJSON(context.Background(), "GET", "http://"+addr+"/internal/ping", w.cfg.ClusterKey, nil, &p, 1500*time.Millisecond) != nil {
			continue
		}
		if p.LeaderID == p.ID && p.ID != "" {
			return addr
		}
		if p.LeaderHTTP != "" && p.LeaderAlive {
			return p.LeaderHTTP
		}
	}
	return ""
}

// run – zwraca: 0 zgoda, 3 odmowa, 4 koniec czasu, 5 przerwane.
func (w *wakeClient) run(ctx context.Context) int {
	me := map[string]any{"id": w.cfg.NodeID, "name": w.cfg.Name, "platform": platformName(),
		"addr": net.JoinHostPort(localIP(), strconv.Itoa(w.cfg.HTTPPort))}
	leader := ""
	defer func() {
		if leader != "" && ctx.Err() != nil { // przerwane lokalnie – wycofujemy prośbę
			m := map[string]any{"id": w.cfg.NodeID, "cancel": true}
			callJSON(context.Background(), "POST", "http://"+leader+"/internal/wake-request", w.cfg.ClusterKey, m, nil, 3*time.Second)
		}
	}()
	for {
		if ctx.Err() != nil {
			if ctx.Err() == context.DeadlineExceeded {
				return 4
			}
			return 5
		}
		if leader == "" {
			w.status("search", "Szukam koordynatora roju…")
			leader = w.findLeader()
			if leader == "" {
				w.status("alone", "Nie widzę działającego roju – możesz dołączyć ręcznie (zostaniesz koordynatorem)")
				sleepCtx(ctx, 5*time.Second)
				continue
			}
			var resp struct{ Status string }
			if err := callJSON(ctx, "POST", "http://"+leader+"/internal/wake-request", w.cfg.ClusterKey, me, &resp, 5*time.Second); err != nil {
				leader = ""
				sleepCtx(ctx, 3*time.Second)
				continue
			}
			if resp.Status == "unknown" {
				w.status("unknown", "Koordynator nie zna tego urządzenia – dołącz ręcznie")
				leader = ""
				sleepCtx(ctx, 30*time.Second)
				continue
			}
			w.status("asked", "Czekam na zgodę – na tym urządzeniu albo w panelu koordynatora")
		}
		var st struct {
			Status string
			Leader bool
		}
		if err := callJSON(ctx, "GET", "http://"+leader+"/internal/wake-status?id="+w.cfg.NodeID, w.cfg.ClusterKey, nil, &st, 4*time.Second); err != nil || !st.Leader || st.Status == "none" {
			leader = "" // koordynator się zmienił – pytamy nowego
			continue
		}
		switch st.Status {
		case "approved":
			w.status("approved", "Zgoda koordynatora – dołączam do roju")
			return 0
		case "rejected":
			w.status("rejected", "Koordynator odmówił dołączenia")
			return 3
		}
		sleepCtx(ctx, 3*time.Second)
	}
}

func sleepCtx(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}

// runWakeCLI – tryb „-wake” (Android: zadanie po połączeniu z Wi‑Fi). Wypisuje „STATUS kod tekst”.
func runWakeCLI(cfg Config, dataDir string, timeout time.Duration) int {
	if !cfg.SetupDone {
		fmt.Println("STATUS setup To urządzenie nie należy jeszcze do roju")
		return 2
	}
	if cfg.AutoJoin == "auto" {
		fmt.Println("STATUS auto Dołączanie bez pytania")
		return 0
	}
	if cfg.AutoJoin == "off" {
		fmt.Println("STATUS off Samoczynne uruchamianie wyłączone")
		return 6
	}
	sctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM) // „Nie teraz” na telefonie
	defer stop()
	ctx, cancel := context.WithTimeout(sctx, timeout)
	defer cancel()
	wc := &wakeClient{cfg: cfg, dataDir: dataDir, status: func(code, msg string) {
		fmt.Printf("STATUS %s %s\n", code, msg)
		os.Stdout.Sync()
	}}
	return wc.run(ctx)
}

// ---------- bramka: rdzeń uruchomiony automatycznie czeka na zgodę ----------

type Gate struct {
	mu      sync.Mutex
	active  atomic.Bool
	code    string
	msg     string
	local   chan string // "join" | "decline"
	cluster string
}

var gate = &Gate{local: make(chan string, 1)}

func (g *Gate) set(code, msg string) {
	g.mu.Lock()
	g.code, g.msg = code, msg
	g.mu.Unlock()
	logf("Zgoda na dołączenie: %s", msg)
}

// runGate – czeka na zgodę (lokalną albo koordynatora), potem uruchamia usługi roju.
func (a *App) runGate() {
	cfg := a.cfg.Snapshot()
	gate.active.Store(true)
	gate.cluster = cfg.ClusterName
	if cfg.AutoJoin == "off" {
		gate.set("off", "Samoczynne dołączanie wyłączone – dołącz ręcznie w panelu")
	}
	stopNotify := make(chan struct{})
	if cfg.AutoJoin == "ask" {
		go desktopAsk(cfg.ClusterName, stopNotify)
	}
	for {
		ctx, cancel := context.WithCancel(a.ctx)
		res := make(chan int, 1)
		if cfg.AutoJoin == "ask" {
			wc := &wakeClient{cfg: cfg, dataDir: a.dataDir, status: gate.set}
			go func() { res <- wc.run(ctx) }()
		}
		select {
		case act := <-gate.local:
			cancel()
			if act == "decline" {
				gate.set("declined", "Nie dołączono – możesz dołączyć ręcznie w panelu")
				close(stopNotify)
				stopNotify = make(chan struct{})
				cfg.AutoJoin = "off" // do ponownego uruchomienia nie pytamy
				continue
			}
			gate.set("approved", "Dołączono na tym urządzeniu")
		case code := <-res:
			cancel()
			if code != 0 {
				// odmowa – czekamy (bez kolejnych pytań) na decyzję na urządzeniu
				act := <-gate.local
				if act != "join" {
					cfg.AutoJoin = "off"
					gate.set("declined", "Nie dołączono – możesz dołączyć ręcznie w panelu")
					continue
				}
				gate.set("approved", "Dołączono na tym urządzeniu")
			}
		case <-a.ctx.Done():
			cancel()
			return
		}
		break
	}
	select {
	case <-stopNotify:
	default:
		close(stopNotify)
	}
	gate.active.Store(false)
	a.startServices()
}

func (a *App) handleGate(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var q struct{ Action string }
		readJSON(r, &q)
		if gate.active.Load() && (q.Action == "join" || q.Action == "decline") {
			select {
			case gate.local <- q.Action:
			default:
			}
		}
	}
	gate.mu.Lock()
	defer gate.mu.Unlock()
	writeJSON(w, 200, map[string]any{"gated": gate.active.Load(), "code": gate.code, "message": gate.msg,
		"mode": a.cfg.Snapshot().AutoJoin, "cluster": gate.cluster})
}

// desktopAsk – Linux z pulpitem: powiadomienie z przyciskami (libnotify ≥ 0.8).
func desktopAsk(cluster string, stop <-chan struct{}) {
	if runtime.GOOS == "darwin" {
		macAsk(cluster, stop)
		return
	}
	if runtime.GOOS != "linux" || isAndroid() {
		return
	}
	bin, err := exec.LookPath("notify-send")
	if err != nil {
		return
	}
	for {
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			select {
			case <-stop:
			case <-ctx.Done():
			}
			cancel()
		}()
		out, err := exec.CommandContext(ctx, bin, "--app-name=I am THE SWARM", "--icon=iamtheswarm", "--urgency=normal",
			"--action=join="+L("Dołącz"), "--action=decline="+L("Nie teraz"), "--wait",
			L("Rój „"+cluster+"”"), L("Ten komputer wrócił do sieci roju. Dołączyć? (zgodę można też dać w panelu koordynatora)")).Output()
		cancel()
		act := strings.TrimSpace(string(out))
		if act == "join" || act == "decline" {
			select {
			case gate.local <- act:
			default:
			}
			return
		}
		select {
		case <-stop:
			return
		default:
		}
		if err != nil { // brak serwera powiadomień (np. przed zalogowaniem) – próbujemy później
			select {
			case <-stop:
				return
			case <-time.After(60 * time.Second):
			}
			continue
		}
		return // powiadomienie zamknięte bez wyboru
	}
}

// macAsk – macOS: okno systemowe z pytaniem (osascript), znika po zgodzie z panelu koordynatora.
func macAsk(cluster string, stop <-chan struct{}) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-stop:
		case <-ctx.Done():
		}
		cancel()
	}()
	msg := L("Ten Mac wrócił do sieci roju „" + strings.ReplaceAll(cluster, "\"", "'") + "”. Dołączyć? (zgodę można też dać w panelu koordynatora)")
	bJoin, bNo := L("Dołącz"), L("Nie teraz")
	script := `display dialog "` + msg + `" with title "I am THE SWARM" buttons {"` + bNo + `", "` + bJoin + `"} default button "` + bJoin + `" giving up after 600`
	out, err := exec.CommandContext(ctx, "osascript", "-e", script).Output()
	if err != nil {
		return
	}
	act := ""
	switch {
	case strings.Contains(string(out), bJoin):
		act = "join"
	case strings.Contains(string(out), bNo):
		act = "decline"
	}
	if act != "" {
		select {
		case gate.local <- act:
		default:
		}
	}
}
