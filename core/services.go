package main

// Funkcje w stylu homedroid, rozszerzone na cały rój:
//  - usługi (Jellyfin, qBittorrent, Home Assistant, AdGuard Home, Syncthing, Vaultwarden,
//    tunel Cloudflare…) uruchamiane w kontenerach (Docker/Podman) lub natywnie, z wyborem
//    urządzenia i przenoszeniem po awarii,
//  - strona WWW z wdrażaniem z GitHuba,
//  - rutyny AI (zaplanowane zapytania, wynik zapisany jako plik),
//  - udziały plików (NAS przez panel),
//  - narzędzia sieciowe: Wake on LAN, ping, DNS, skan portów, traceroute, test prędkości.

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ---------- definicje ----------

type Routine struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Enabled  bool   `json:"enabled"`
	At       string `json:"at"`       // "07:30" – codziennie o tej porze
	EveryMin int    `json:"everyMin"` // albo co N minut
	Days     string `json:"days"`     // "12345" = pn–pt; puste = codziennie
	Model    string `json:"model"`
	Prompt   string `json:"prompt"`
	SaveTo   string `json:"saveTo"`
}

type ServiceSpec struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Kind    string   `json:"kind"` // docker | native
	Image   string   `json:"image,omitempty"`
	Command string   `json:"command,omitempty"`
	Args    []string `json:"args,omitempty"`
	Ports   []string `json:"ports,omitempty"`   // "8096:8096"
	Volumes []string `json:"volumes,omitempty"` // "{data}/config:/config", "{outputs}:/media"
	Env     []string `json:"env,omitempty"`
	HostNet bool     `json:"hostNet,omitempty"`
	WebPort int      `json:"webPort,omitempty"`
	Node    string   `json:"node,omitempty"` // "" = dowolne urządzenie
	Enabled bool     `json:"enabled"`
	Note    string   `json:"note,omitempty"`
}

type Share struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	ReadOnly bool   `json:"readOnly"`
}

type WebConfig struct {
	Enabled bool   `json:"enabled"`
	Port    int    `json:"port"`
	Root    string `json:"root"`
	Repo    string `json:"repo"` // https://github.com/owner/repo
	Branch  string `json:"branch"`
	Subdir  string `json:"subdir"` // np. "dist" albo "public"
	PollMin int    `json:"pollMin"`
}

type SvcStatus struct {
	Status string `json:"status"` // działa | uruchamianie | błąd | zatrzymana
	Error  string `json:"error,omitempty"`
	URL    string `json:"url,omitempty"`
}

type WebStatus struct {
	URL        string    `json:"url"`
	Running    bool      `json:"running"`
	Sha        string    `json:"sha,omitempty"`
	LastDeploy time.Time `json:"lastDeploy,omitempty"`
	Error      string    `json:"error,omitempty"`
}

// ---------- możliwości urządzenia ----------

var capBinaries = []string{"docker", "podman", "git", "ffmpeg", "cloudflared", "tailscale", "syncthing", "jellyfin", "qbittorrent-nox", "AdGuardHome", "python", "python3", "whisper-cli"}

func detectCaps() []string {
	var out []string
	for _, b := range capBinaries {
		if _, err := exec.LookPath(b); err == nil {
			out = append(out, b)
		}
	}
	return out
}

// ---------- menedżer usług na urządzeniu ----------

type ServiceRunner struct {
	ag      *Agent
	adopted map[string]procRec // usługi natywne z poprzedniego uruchomienia aplikacji
	// po aktualizacji z ustawieniem „uruchom usługi ponownie”: kontenery restartowane raz po starcie
	restartContainers bool
	mu                sync.Mutex
	native            map[string]*nativeSvc
	status            map[string]SvcStatus
	specSig           map[string]string
	caps              []string
	capsAt            time.Time
	engine            string // docker | podman | ""
}

type nativeSvc struct {
	proc   *os.Process
	adopt  int // PID usługi przejętej po ponownym uruchomieniu aplikacji
	stop   chan struct{}
	sig    string
	status string
	err    string
}

func newServiceRunner(ag *Agent) *ServiceRunner {
	return &ServiceRunner{ag: ag, adopted: map[string]procRec{}, native: map[string]*nativeSvc{}, status: map[string]SvcStatus{}, specSig: map[string]string{}}
}

func (s *ServiceRunner) Caps() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.capsAt) > time.Minute {
		s.caps = detectCaps()
		s.capsAt = time.Now()
		s.engine = ""
		for _, c := range s.caps {
			if c == "docker" || (c == "podman" && s.engine == "") {
				s.engine = c
			}
		}
		if s.engine != "" {
			// silnik zainstalowany, ale czy działa?
			if err := exec.Command(s.engine, "info").Run(); err != nil {
				s.engine = ""
			}
		}
	}
	caps := append([]string(nil), s.caps...)
	if s.engine != "" {
		caps = append(caps, "kontenery")
	}
	return caps
}

func (s *ServiceRunner) Statuses() map[string]SvcStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]SvcStatus{}
	for k, v := range s.status {
		out[k] = v
	}
	return out
}

// NativeOK – które usługi natywne da się tu uruchomić.
func (s *ServiceRunner) NativeOK(specs []ServiceSpec) []string {
	var out []string
	for _, sp := range specs {
		if sp.Kind == "native" && sp.Command != "" {
			if _, err := exec.LookPath(s.subst(sp.Command, sp.ID)); err == nil {
				out = append(out, sp.ID)
			}
		}
	}
	return out
}

func (s *ServiceRunner) dataDir(id string) string {
	return filepath.Join(s.ag.cfg.Snapshot().Dirs.Cache, "..", "Uslugi", id)
}

func (s *ServiceRunner) subst(x, id string) string {
	cfg := s.ag.cfg.Snapshot()
	r := strings.NewReplacer("{data}", s.dataDir(id), "{outputs}", cfg.Dirs.Outputs, "{downloads}", cfg.Dirs.Downloads,
		"{models}", cfg.Dirs.Models, "{home}", os.Getenv("HOME"))
	return r.Replace(x)
}

func specSig(sp ServiceSpec) string {
	b, _ := json.Marshal(sp)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:8])
}

func (s *ServiceRunner) setStatus(id string, st SvcStatus) {
	s.mu.Lock()
	s.status[id] = st
	s.mu.Unlock()
}

// Reconcile – uruchamia usługi przydzielone temu urządzeniu, zatrzymuje pozostałe.
func (s *ServiceRunner) Reconcile() {
	self := s.ag.self.ID
	var mine []ServiceSpec
	all := map[string]bool{}
	s.ag.cl.View(func(st *State) {
		for _, sp := range st.Settings.Services {
			all[sp.ID] = true
			if sp.Enabled && st.SvcAssign[sp.ID] == self {
				mine = append(mine, sp)
			}
		}
	})
	s.Caps()
	s.mu.Lock()
	rc, eng := s.restartContainers && s.engine != "", s.engine
	if rc {
		s.restartContainers = false
	}
	s.mu.Unlock()
	if rc {
		for _, sp := range mine {
			if sp.Kind == "docker" {
				runTool(2*time.Minute, eng, "restart", "swarm-"+sp.ID)
				logf("Usługa %s uruchomiona ponownie po aktualizacji", sp.Name)
			}
		}
	}
	want := map[string]bool{}
	host := strings.Split(selfHTTP(), ":")[0]
	for _, sp := range mine {
		want[sp.ID] = true
		url := ""
		if sp.WebPort > 0 {
			url = fmt.Sprintf("http://%s:%d", host, sp.WebPort)
		}
		switch sp.Kind {
		case "docker":
			s.reconcileContainer(sp, url)
		case "native":
			s.reconcileNative(sp, url)
		}
	}
	// zatrzymanie usług, które już nie są nasze
	s.mu.Lock()
	for id, n := range s.native {
		if !want[id] {
			close(n.stop)
			if n.proc != nil {
				n.proc.Kill()
			}
			delete(s.native, id)
			delete(s.status, id)
		}
	}
	engine := s.engine
	s.mu.Unlock()
	if engine != "" {
		out, err := exec.Command(engine, "ps", "-a", "--filter", "name=swarm-", "--format", "{{.Names}}").Output()
		if err == nil {
			for _, name := range strings.Fields(string(out)) {
				id := strings.TrimPrefix(name, "swarm-")
				if !want[id] {
					exec.Command(engine, "rm", "-f", name).Run()
					s.mu.Lock()
					delete(s.status, id)
					delete(s.specSig, id)
					s.mu.Unlock()
					logf("Usługa %s zatrzymana na tym urządzeniu", id)
				}
			}
		}
	}
}

func (s *ServiceRunner) reconcileContainer(sp ServiceSpec, url string) {
	s.mu.Lock()
	engine := s.engine
	s.mu.Unlock()
	if engine == "" {
		s.setStatus(sp.ID, SvcStatus{Status: "błąd", Error: "brak działającego Dockera/Podmana", URL: url})
		return
	}
	name := "swarm-" + sp.ID
	sig := specSig(sp)
	out, err := exec.Command(engine, "inspect", "-f", "{{.State.Running}}", name).Output()
	exists := err == nil
	running := exists && strings.TrimSpace(string(out)) == "true"
	s.mu.Lock()
	changed := s.specSig[sp.ID] != "" && s.specSig[sp.ID] != sig
	s.mu.Unlock()
	if exists && changed {
		exec.Command(engine, "rm", "-f", name).Run()
		exists, running = false, false
	}
	if running {
		s.setStatus(sp.ID, SvcStatus{Status: "działa", URL: url})
		s.mu.Lock()
		s.specSig[sp.ID] = sig
		s.mu.Unlock()
		return
	}
	if exists {
		if b, err := exec.Command(engine, "start", name).CombinedOutput(); err != nil {
			s.setStatus(sp.ID, SvcStatus{Status: "błąd", Error: shorten(string(b), 300), URL: url})
			return
		}
		s.setStatus(sp.ID, SvcStatus{Status: "uruchamianie", URL: url})
		return
	}
	args := []string{"run", "-d", "--name", name, "--restart", "unless-stopped"}
	if sp.HostNet {
		args = append(args, "--network", "host")
	}
	for _, p := range sp.Ports {
		args = append(args, "-p", p)
	}
	for _, v := range sp.Volumes {
		v = s.subst(v, sp.ID)
		if i := strings.Index(v, ":"); i > 0 && runtime.GOOS != "windows" {
			os.MkdirAll(v[:i], 0o755)
		}
		args = append(args, "-v", v)
	}
	for _, e := range sp.Env {
		args = append(args, "-e", s.subst(e, sp.ID))
	}
	args = append(args, sp.Image)
	for _, a := range sp.Args {
		args = append(args, s.subst(a, sp.ID))
	}
	s.setStatus(sp.ID, SvcStatus{Status: "uruchamianie", URL: url})
	logf("Uruchamiam usługę %s (%s)", sp.Name, sp.Image)
	if b, err := exec.Command(engine, args...).CombinedOutput(); err != nil {
		s.setStatus(sp.ID, SvcStatus{Status: "błąd", Error: shorten(string(b), 400), URL: url})
		return
	}
	s.mu.Lock()
	s.specSig[sp.ID] = sig
	s.mu.Unlock()
}

func (s *ServiceRunner) reconcileNative(sp ServiceSpec, url string) {
	sig := specSig(sp)
	s.mu.Lock()
	n := s.native[sp.ID]
	if n != nil && n.sig != sig {
		close(n.stop)
		if n.proc != nil {
			n.proc.Kill()
		}
		delete(s.native, sp.ID)
		n = nil
	}
	if n != nil {
		st := SvcStatus{Status: n.status, Error: n.err, URL: url}
		s.status[sp.ID] = st
		s.mu.Unlock()
		return
	}
	n = &nativeSvc{stop: make(chan struct{}), sig: sig, status: "uruchamianie"}
	if rec, ok := s.adopted[sp.ID]; ok && rec.Sig == sig && processAlive(rec.PID) {
		// usługa działa dalej po ponownym uruchomieniu aplikacji – przejmujemy ją bez restartu
		n.adopt, n.status = rec.PID, "działa"
		if p, err := os.FindProcess(rec.PID); err == nil {
			n.proc = p
		}
		logf("Usługa %s działa dalej (przejęta po ponownym uruchomieniu)", sp.Name)
	}
	delete(s.adopted, sp.ID)
	s.native[sp.ID] = n
	s.status[sp.ID] = SvcStatus{Status: n.status, URL: url}
	s.mu.Unlock()
	go func() {
		backoff := 2 * time.Second
		if n.adopt > 0 {
			for processAlive(n.adopt) {
				select {
				case <-n.stop:
					return
				case <-time.After(3 * time.Second):
				}
			}
			s.mu.Lock()
			n.status, n.err, n.proc = "błąd", "zakończyła działanie", nil
			s.mu.Unlock()
		}
		for {
			select {
			case <-n.stop:
				return
			default:
			}
			var args []string
			for _, a := range sp.Args {
				args = append(args, s.subst(a, sp.ID))
			}
			os.MkdirAll(s.dataDir(sp.ID), 0o755)
			cmd := exec.Command(s.subst(sp.Command, sp.ID), args...)
			cmd.Dir = s.dataDir(sp.ID)
			cmd.Env = os.Environ()
			for _, e := range sp.Env {
				cmd.Env = append(cmd.Env, s.subst(e, sp.ID))
			}
			// dziennik do pliku: usługa może działać dalej, gdy aplikacja uruchamia się ponownie
			logPath := filepath.Join(s.dataDir(sp.ID), "usluga.log")
			lf, _ := os.Create(logPath)
			if lf != nil {
				cmd.Stdout, cmd.Stderr = lf, lf
			}
			detach(cmd)
			hideWindow(cmd)
			start := time.Now()
			err := cmd.Start()
			if lf != nil {
				lf.Close()
			}
			s.mu.Lock()
			if err != nil {
				n.status, n.err = "błąd", err.Error()
			} else {
				n.proc, n.status, n.err = cmd.Process, "działa", ""
			}
			s.mu.Unlock()
			if err == nil {
				cmd.Wait()
				s.mu.Lock()
				n.status, n.err, n.proc = "błąd", "zakończyła działanie: "+shorten(fileTail(logPath, 8), 400), nil
				s.mu.Unlock()
			}
			if time.Since(start) > time.Minute {
				backoff = 2 * time.Second
			}
			select {
			case <-n.stop:
				return
			case <-time.After(backoff):
			}
			if backoff < time.Minute {
				backoff *= 2
			}
		}
	}()
}

// ---------- przydział usług (koordynator) ----------

func (sch *Scheduler) assignServices(st *State, reports map[string]*Report, alive func(string) bool) []schedAction {
	var out []schedAction
	capable := func(id string, sp ServiceSpec) bool {
		r := reports[id]
		if r == nil || !alive(id) {
			return false
		}
		if sp.Kind == "docker" {
			return containsStr(r.Caps, "kontenery")
		}
		return containsStr(r.NativeOK, sp.ID)
	}
	for _, sp := range st.Settings.Services {
		id, cur := sp.ID, st.SvcAssign[sp.ID]
		if !sp.Enabled {
			if cur != "" {
				out = append(out, func(st *State) { delete(st.SvcAssign, id) })
			}
			continue
		}
		if cur != "" && capable(cur, sp) && (sp.Node == "" || sp.Node == cur) {
			continue
		}
		best, bs := "", -1.0
		for nid := range st.Nodes {
			if sp.Node != "" && nid != sp.Node {
				continue
			}
			if capable(nid, sp) {
				sc := reports[nid].Suitability - 0.1*float64(len(reports[nid].Services)) // równomierne rozłożenie
				if sc > bs {
					best, bs = nid, sc
				}
			}
		}
		if best == cur {
			continue
		}
		name, b, c := sp.Name, best, cur
		out = append(out, func(st *State) {
			if b == "" {
				delete(st.SvcAssign, id)
				if c != "" {
					st.addEvent("warn", "Usługa „"+name+"” wstrzymana – brak urządzenia, które może ją uruchomić")
				}
				return
			}
			st.SvcAssign[id] = b
			if c != "" {
				st.addEvent("warn", "Usługa „"+name+"” przeniesiona: "+st.nodeName(c)+" → "+st.nodeName(b))
			} else {
				st.addEvent("info", "Usługa „"+name+"” → "+st.nodeName(b))
			}
		})
	}
	return out
}

// ---------- rutyny AI (koordynator) ----------

func routineDue(rt Routine, last time.Time, now time.Time) bool {
	if !rt.Enabled || strings.TrimSpace(rt.Prompt) == "" {
		return false
	}
	if rt.EveryMin > 0 {
		return now.Sub(last) >= time.Duration(rt.EveryMin)*time.Minute
	}
	parts := strings.Split(rt.At, ":")
	if len(parts) != 2 {
		return false
	}
	h, _ := strconv.Atoi(parts[0])
	m, _ := strconv.Atoi(parts[1])
	if rt.Days != "" {
		wd := int(now.Weekday())
		if wd == 0 {
			wd = 7
		}
		if !strings.Contains(rt.Days, strconv.Itoa(wd)) {
			return false
		}
	}
	at := time.Date(now.Year(), now.Month(), now.Day(), h, m, 0, 0, now.Location())
	return !now.Before(at) && last.Before(at) && now.Sub(at) < 3*time.Hour
}

func (sch *Scheduler) routines(st *State) []schedAction {
	var out []schedAction
	now := time.Now()
	for _, rt := range st.Settings.Routines {
		if !routineDue(rt, st.RoutineRun[rt.ID], now) {
			continue
		}
		r := rt
		out = append(out, func(st *State) {
			body, _ := json.Marshal(map[string]any{"model": firstNonEmpty(r.Model, "auto"),
				"messages": []any{map[string]any{"role": "user", "content": r.Prompt}}})
			j := &Job{ID: newID(), Kind: "chat", Title: "Rutyna: " + r.Name, Model: firstNonEmpty(r.Model, "auto"), Request: body,
				Params: map[string]string{"saveFile": "1", "routine": r.Name}, Origin: st.Leader, SaveTo: r.SaveTo,
				Status: "queued", Created: time.Now(), Updated: time.Now()}
			st.Jobs[j.ID] = j
			st.RoutineRun[r.ID] = time.Now()
			st.addEvent("info", "Uruchomiono rutynę „"+r.Name+"”")
		})
	}
	return out
}

// zapis wyniku rutyny jako plik (wywoływane przez agenta po zakończeniu czatu)
func (a *Agent) saveRoutineFile(j *Job, text string) []doneFile {
	if j.Params["saveFile"] != "1" {
		return nil
	}
	dir := filepath.Join(a.cfg.Snapshot().Dirs.Outputs, "Rutyny")
	os.MkdirAll(dir, 0o755)
	name := safeName(j.Params["routine"]) + "_" + time.Now().Format("2006-01-02_15-04") + ".md"
	p := filepath.Join(dir, name)
	content := "# " + j.Params["routine"] + "\n\n_" + time.Now().Format("2006-01-02 15:04") + " · model: " + j.RunModel + "_\n\n" + text + "\n"
	if os.WriteFile(p, []byte(content), 0o644) != nil {
		return nil
	}
	return []doneFile{{Name: name, Path: p, Size: int64(len(content))}}
}

// ---------- strona WWW ----------

type WebHost struct {
	ag       *Agent
	mu       sync.Mutex
	srv      *http.Server
	cur      WebConfig
	status   WebStatus
	lastPoll time.Time
}

func (w *WebHost) Status() WebStatus {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.status
}

func (w *WebHost) Reconcile() {
	cfg := w.ag.cfg.Snapshot().Web
	if cfg.Port == 0 {
		cfg.Port = 8080
	}
	if cfg.Root == "" {
		cfg.Root = filepath.Join(filepath.Dir(w.ag.cfg.Snapshot().Dirs.Outputs), "www")
	}
	w.mu.Lock()
	if w.srv != nil && (w.cur.Port != cfg.Port || w.cur.Root != cfg.Root || !cfg.Enabled) {
		w.srv.Close()
		w.srv = nil
		w.status.Running = false
	}
	if cfg.Enabled && w.srv == nil {
		os.MkdirAll(cfg.Root, 0o755)
		if _, err := os.Stat(filepath.Join(cfg.Root, "index.html")); os.IsNotExist(err) {
			os.WriteFile(filepath.Join(cfg.Root, "index.html"), []byte("<!doctype html><meta charset=utf-8><title>Rój</title><h1>Strona działa w roju I am THE SWARM</h1><p>Wgraj pliki do folderu www albo podłącz repozytorium GitHub w panelu.</p>"), 0o644)
		}
		srv := &http.Server{Addr: fmt.Sprintf(":%d", cfg.Port), Handler: http.FileServer(http.Dir(cfg.Root))}
		w.srv = srv
		host := strings.Split(selfHTTP(), ":")[0]
		w.status.URL, w.status.Running, w.status.Error = fmt.Sprintf("http://%s:%d", host, cfg.Port), true, ""
		go func() {
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				w.mu.Lock()
				w.status.Running, w.status.Error = false, err.Error()
				w.srv = nil
				w.mu.Unlock()
			}
		}()
	}
	w.cur = cfg
	poll := cfg.Enabled && cfg.Repo != "" && time.Since(w.lastPoll) > time.Duration(maxInt(1, cfg.PollMin))*time.Minute
	if poll {
		w.lastPoll = time.Now()
	}
	w.mu.Unlock()
	if poll {
		go w.deploy(cfg)
	}
}

// deploy – pobiera najnowszą wersję repozytorium GitHub (bez gita: archiwum ZIP).
func (w *WebHost) deploy(cfg WebConfig) {
	owner, repo, ok := parseGitHubRepo(cfg.Repo)
	setErr := func(e string) { w.mu.Lock(); w.status.Error = e; w.mu.Unlock() }
	if !ok {
		setErr("nieprawidłowy adres repozytorium GitHub")
		return
	}
	branch := firstNonEmpty(cfg.Branch, "main")
	var c struct {
		Sha string `json:"sha"`
	}
	if err := callJSON(context.Background(), "GET", fmt.Sprintf("https://api.github.com/repos/%s/%s/commits/%s", owner, repo, branch), "", nil, &c, 20*time.Second); err != nil {
		setErr("GitHub: " + err.Error())
		return
	}
	w.mu.Lock()
	same := c.Sha != "" && c.Sha == w.status.Sha
	w.mu.Unlock()
	if same {
		return
	}
	resp, err := http.Get(fmt.Sprintf("https://codeload.github.com/%s/%s/zip/%s", owner, repo, c.Sha))
	if err != nil {
		setErr(err.Error())
		return
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 512<<20))
	resp.Body.Close()
	if err != nil || resp.StatusCode != 200 {
		setErr(fmt.Sprintf("pobieranie ZIP: HTTP %d", resp.StatusCode))
		return
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		setErr(err.Error())
		return
	}
	tmp := cfg.Root + ".new"
	os.RemoveAll(tmp)
	prefix := strings.Trim(cfg.Subdir, "/")
	for _, f := range zr.File {
		parts := strings.SplitN(f.Name, "/", 2) // pomijamy katalog główny archiwum
		if len(parts) < 2 || parts[1] == "" {
			continue
		}
		rel := parts[1]
		if prefix != "" {
			if !strings.HasPrefix(rel, prefix+"/") {
				continue
			}
			rel = strings.TrimPrefix(rel, prefix+"/")
		}
		dst := filepath.Join(tmp, filepath.FromSlash(rel))
		if !strings.HasPrefix(dst, filepath.Clean(tmp)+string(os.PathSeparator)) {
			continue
		}
		if f.FileInfo().IsDir() {
			os.MkdirAll(dst, 0o755)
			continue
		}
		os.MkdirAll(filepath.Dir(dst), 0o755)
		rc, err := f.Open()
		if err != nil {
			continue
		}
		out, err := os.Create(dst)
		if err == nil {
			io.Copy(out, rc)
			out.Close()
		}
		rc.Close()
	}
	old := cfg.Root + ".old"
	os.RemoveAll(old)
	os.Rename(cfg.Root, old)
	if err := os.Rename(tmp, cfg.Root); err != nil {
		os.Rename(old, cfg.Root)
		setErr(err.Error())
		return
	}
	os.RemoveAll(old)
	w.mu.Lock()
	w.status.Sha, w.status.LastDeploy, w.status.Error = c.Sha, time.Now(), ""
	w.mu.Unlock()
	logf("Strona WWW wdrożona z GitHuba (%s)", c.Sha[:minInt(7, len(c.Sha))])
}

func parseGitHubRepo(u string) (string, string, bool) {
	u = strings.TrimSuffix(strings.TrimSpace(u), ".git")
	u = strings.TrimPrefix(strings.TrimPrefix(u, "https://"), "http://")
	u = strings.TrimPrefix(u, "github.com/")
	p := strings.Split(strings.Trim(u, "/"), "/")
	if len(p) < 2 {
		return "", "", false
	}
	return p[0], p[1], true
}

// ---------- udziały plików (NAS) ----------

func (a *App) shares() []Share {
	cfg := a.cfg.Snapshot()
	if len(cfg.Shares) > 0 {
		return cfg.Shares
	}
	return []Share{{Name: "Wyniki", Path: cfg.Dirs.Outputs}, {Name: "Pobrane", Path: cfg.Dirs.Downloads}, {Name: "Modele", Path: cfg.Dirs.Models}}
}

// sharePath – bezpieczna ścieżka wewnątrz udziału.
func (a *App) sharePath(share, rel string) (string, Share, error) {
	for _, s := range a.shares() {
		if s.Name == share {
			base := filepath.Clean(s.Path)
			p := filepath.Clean(filepath.Join(base, filepath.FromSlash(rel)))
			if p != base && !strings.HasPrefix(p, base+string(os.PathSeparator)) {
				return "", s, fmt.Errorf("ścieżka poza udziałem")
			}
			return p, s, nil
		}
	}
	return "", Share{}, fmt.Errorf("nie ma udziału %q", share)
}

func (a *App) handleFS(w http.ResponseWriter, r *http.Request, sub string) {
	q := r.URL.Query()
	if sub == "fs/shares" {
		var out []map[string]any
		for _, s := range a.shares() {
			out = append(out, map[string]any{"name": s.Name, "path": s.Path, "readOnly": s.ReadOnly, "free": sysDiskFree(s.Path)})
		}
		writeJSON(w, 200, out)
		return
	}
	p, sh, err := a.sharePath(q.Get("share"), q.Get("path"))
	if err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	writeOp := sub == "fs/put" || sub == "fs/mkdir" || sub == "fs/delete"
	if writeOp && sh.ReadOnly {
		httpErr(w, 403, "udział tylko do odczytu")
		return
	}
	switch sub {
	case "fs/list":
		ents, err := os.ReadDir(p)
		if err != nil {
			httpErr(w, 404, err.Error())
			return
		}
		var out []map[string]any
		for _, e := range ents {
			info, err := e.Info()
			if err != nil {
				continue
			}
			out = append(out, map[string]any{"name": e.Name(), "dir": e.IsDir(), "size": info.Size(), "mod": info.ModTime()})
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i]["dir"] != out[j]["dir"] {
				return out[i]["dir"].(bool)
			}
			return strings.ToLower(out[i]["name"].(string)) < strings.ToLower(out[j]["name"].(string))
		})
		writeJSON(w, 200, out)
	case "fs/get":
		w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+urlPathEscape(filepath.Base(p)))
		http.ServeFile(w, r, p)
	case "fs/view":
		http.ServeFile(w, r, p)
	case "fs/put":
		dst := filepath.Join(p, safeName(q.Get("name")))
		f, err := os.Create(dst)
		if err != nil {
			httpErr(w, 500, err.Error())
			return
		}
		n, err := io.Copy(f, r.Body)
		f.Close()
		if err != nil {
			httpErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "size": n})
	case "fs/mkdir":
		if err := os.MkdirAll(filepath.Join(p, safeName(q.Get("name"))), 0o755); err != nil {
			httpErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	case "fs/delete":
		base, _, _ := a.sharePath(q.Get("share"), "")
		if p == base {
			httpErr(w, 400, "nie można usunąć całego udziału")
			return
		}
		if err := os.RemoveAll(p); err != nil {
			httpErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	default:
		http.NotFound(w, r)
	}
}

func urlPathEscape(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.' || c == '-' || c == '_' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// ---------- narzędzia sieciowe ----------

func (a *App) handleTools(w http.ResponseWriter, r *http.Request, sub string) {
	var q map[string]any
	readJSON(r, &q)
	str := func(k string) string { v, _ := q[k].(string); return strings.TrimSpace(v) }
	num := func(k string, d int) int {
		if v, ok := q[k].(float64); ok {
			return int(v)
		}
		return d
	}
	switch sub {
	case "tools/wol":
		mac, err := net.ParseMAC(str("mac"))
		if err != nil {
			httpErr(w, 400, "zły adres MAC")
			return
		}
		pkt := bytes.Repeat([]byte{0xFF}, 6)
		for i := 0; i < 16; i++ {
			pkt = append(pkt, mac...)
		}
		sent := 0
		for _, b := range append(broadcastAddrs(), firstNonEmpty(str("broadcast"), "255.255.255.255")) {
			if c, err := net.Dial("udp4", b+":9"); err == nil {
				c.Write(pkt)
				c.Close()
				sent++
			}
		}
		writeJSON(w, 200, map[string]any{"ok": true, "text": fmt.Sprintf("Wysłano pakiet Wake on LAN do %s (%d sieci)", mac, sent)})
	case "tools/ping":
		host := str("host")
		var lines []string
		for _, port := range []string{"443", "80", "22", "7700"} {
			t := time.Now()
			c, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), 2*time.Second)
			if err == nil {
				c.Close()
				lines = append(lines, fmt.Sprintf("TCP %s: odpowiada w %.1f ms", port, float64(time.Since(t).Microseconds())/1000))
			}
		}
		args := []string{"-c", "4", host}
		if runtime.GOOS == "windows" {
			args = []string{"-n", "4", host}
		}
		if out, err := runTool(15*time.Second, "ping", args...); err == nil || out != "" {
			lines = append(lines, out)
		}
		if len(lines) == 0 {
			lines = append(lines, "Brak odpowiedzi")
		}
		writeJSON(w, 200, map[string]any{"text": strings.Join(lines, "\n")})
	case "tools/dns":
		name := str("name")
		var lines []string
		if ips, err := net.LookupHost(name); err == nil {
			lines = append(lines, "Adresy: "+strings.Join(ips, ", "))
		} else {
			lines = append(lines, "Błąd: "+err.Error())
		}
		if names, err := net.LookupAddr(name); err == nil {
			lines = append(lines, "Nazwy: "+strings.Join(names, ", "))
		}
		if mx, err := net.LookupMX(name); err == nil {
			for _, m := range mx {
				lines = append(lines, fmt.Sprintf("MX: %s (%d)", m.Host, m.Pref))
			}
		}
		writeJSON(w, 200, map[string]any{"text": strings.Join(lines, "\n")})
	case "tools/ports":
		host := str("host")
		from, to := num("from", 1), num("to", 1024)
		if to-from > 4096 || from < 1 || to > 65535 || to < from {
			httpErr(w, 400, "zakres maks. 4096 portów (1–65535)")
			return
		}
		var mu sync.Mutex
		var open []int
		sem := make(chan struct{}, 200)
		var wg sync.WaitGroup
		for p := from; p <= to; p++ {
			wg.Add(1)
			sem <- struct{}{}
			go func(p int) {
				defer wg.Done()
				defer func() { <-sem }()
				if c, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(p)), 700*time.Millisecond); err == nil {
					c.Close()
					mu.Lock()
					open = append(open, p)
					mu.Unlock()
				}
			}(p)
		}
		wg.Wait()
		sort.Ints(open)
		txt := "Brak otwartych portów w zakresie"
		if len(open) > 0 {
			var ps []string
			for _, p := range open {
				ps = append(ps, strconv.Itoa(p))
			}
			txt = "Otwarte porty: " + strings.Join(ps, ", ")
		}
		writeJSON(w, 200, map[string]any{"text": txt})
	case "tools/trace":
		host := str("host")
		bin, args := "traceroute", []string{"-n", "-w", "2", "-q", "1", "-m", "20", host}
		if runtime.GOOS == "windows" {
			bin, args = "tracert", []string{"-d", "-w", "1000", "-h", "20", host}
		}
		out, err := runTool(90*time.Second, bin, args...)
		if err != nil && out == "" {
			out = "Brak programu " + bin + " na tym urządzeniu"
		}
		writeJSON(w, 200, map[string]any{"text": out})
	case "tools/speed":
		target := str("target")
		mb := maxInt(1, minInt(200, num("mb", 20)))
		var addr string
		a.cl.View(func(s *State) {
			if n := s.Nodes[target]; n != nil {
				addr = n.HTTP
			}
		})
		if addr == "" {
			httpErr(w, 400, "nieznane urządzenie")
			return
		}
		key := a.cfg.Snapshot().ClusterKey
		// pobieranie
		t := time.Now()
		req, _ := http.NewRequest("GET", fmt.Sprintf("http://%s/internal/speed?mb=%d", addr, mb), nil)
		req.Header.Set("Authorization", "Bearer "+key)
		resp, err := httpClient.Do(req)
		if err != nil {
			httpErr(w, 502, err.Error())
			return
		}
		n, _ := io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		down := float64(n) * 8 / time.Since(t).Seconds() / 1e6
		// wysyłanie
		t = time.Now()
		req, _ = http.NewRequest("POST", fmt.Sprintf("http://%s/internal/speed", addr), io.LimitReader(zeroReader{}, int64(mb)<<20))
		req.Header.Set("Authorization", "Bearer "+key)
		resp, err = httpClient.Do(req)
		up := 0.0
		if err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			up = float64(int64(mb)<<20) * 8 / time.Since(t).Seconds() / 1e6
		}
		writeJSON(w, 200, map[string]any{"down": down, "up": up, "text": fmt.Sprintf("Pobieranie: %.0f Mb/s · wysyłanie: %.0f Mb/s (%d MB przez Wi‑Fi)", down, up, mb)})
	default:
		http.NotFound(w, r)
	}
}

type zeroReader struct{}

func (zeroReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 0
	}
	return len(p), nil
}

func runTool(timeout time.Duration, bin string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	hideWindow(cmd)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func (a *App) handleSpeed(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		n, _ := io.Copy(io.Discard, r.Body)
		writeJSON(w, 200, map[string]any{"bytes": n})
		return
	}
	mb, _ := strconv.Atoi(r.URL.Query().Get("mb"))
	mb = maxInt(1, minInt(200, mb))
	w.Header().Set("Content-Type", "application/octet-stream")
	io.Copy(w, io.LimitReader(zeroReader{}, int64(mb)<<20))
}
