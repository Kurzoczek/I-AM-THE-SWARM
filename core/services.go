package main

// Extra swarm features:
//  - AI routines (scheduled prompts, result saved as a file),
//  - website deployed from GitHub,
//  - network tools: Wake on LAN, ping, DNS, port scan, traceroute, speed test.

import (
	"archive/zip"
	"bytes"
	"context"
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

type WebConfig struct {
	Enabled bool   `json:"enabled"`
	Port    int    `json:"port"`
	Root    string `json:"root"`
	Repo    string `json:"repo"` // https://github.com/owner/repo
	Branch  string `json:"branch"`
	Subdir  string `json:"subdir"` // np. "dist" albo "public"
	PollMin int    `json:"pollMin"`
}

type WebStatus struct {
	URL        string    `json:"url"`
	Running    bool      `json:"running"`
	Sha        string    `json:"sha,omitempty"`
	LastDeploy time.Time `json:"lastDeploy,omitempty"`
	Error      string    `json:"error,omitempty"`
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
		srv := &http.Server{Addr: fmt.Sprintf(":%d", cfg.Port), Handler: noDotFiles(http.FileServer(http.Dir(cfg.Root))), ReadHeaderTimeout: 15 * time.Second}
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

// ---------- narzędzia sieciowe ----------

// netToolReq – JSON parameters of a network tool request.
type netToolReq map[string]any

func (q netToolReq) str(k string) string { v, _ := q[k].(string); return strings.TrimSpace(v) }

func (q netToolReq) num(k string, def int) int {
	if v, ok := q[k].(float64); ok {
		return int(v)
	}
	return def
}

// Network tool limits.
const (
	maxPortRange      = 4096
	portScanWorkers   = 200
	portScanTimeout   = 700 * time.Millisecond
	tcpProbeTimeout   = 2 * time.Second
	maxSpeedTestMB    = 200
	defaultSpeedMB    = 20
	pingTimeout       = 15 * time.Second
	tracerouteTimeout = 90 * time.Second
)

// netTools – /api/local/tools/<name> handlers (strategy table instead of one long switch).
func (a *App) netTools() map[string]func(http.ResponseWriter, netToolReq) {
	return map[string]func(http.ResponseWriter, netToolReq){
		"tools/wol":   netWake,
		"tools/ping":  netPing,
		"tools/dns":   netDNS,
		"tools/ports": netPorts,
		"tools/trace": netTrace,
		"tools/speed": a.netSpeed,
	}
}

func (a *App) handleTools(w http.ResponseWriter, r *http.Request, sub string) {
	var q netToolReq
	readJSON(r, &q)
	h := a.netTools()[sub]
	if h == nil {
		http.NotFound(w, r)
		return
	}
	h(w, q)
}

func textReply(w http.ResponseWriter, lines []string) {
	writeJSON(w, 200, map[string]any{"text": strings.Join(lines, "\n")})
}

// netWake – Wake on LAN magic packet to every local broadcast address.
func netWake(w http.ResponseWriter, q netToolReq) {
	mac, err := net.ParseMAC(q.str("mac"))
	if err != nil {
		httpErr(w, 400, "zły adres MAC")
		return
	}
	pkt := bytes.Repeat([]byte{0xFF}, 6)
	for i := 0; i < 16; i++ {
		pkt = append(pkt, mac...)
	}
	sent := 0
	for _, b := range append(broadcastAddrs(), firstNonEmpty(q.str("broadcast"), "255.255.255.255")) {
		if c, err := net.Dial("udp4", b+":9"); err == nil {
			c.Write(pkt)
			c.Close()
			sent++
		}
	}
	writeJSON(w, 200, map[string]any{"ok": true, "text": fmt.Sprintf("Wysłano pakiet Wake on LAN do %s (%d sieci)", mac, sent)})
}

// netPing – TCP probes of common ports (in parallel, reported in port order) and system ping.
func netPing(w http.ResponseWriter, q netToolReq) {
	host := q.str("host")
	ports := []string{"443", "80", "22", "7700"}
	probes := make([]string, len(ports))
	var wg sync.WaitGroup
	for i, port := range ports {
		wg.Add(1)
		go func(i int, port string) {
			defer wg.Done()
			t := time.Now()
			if c, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), tcpProbeTimeout); err == nil {
				c.Close()
				probes[i] = fmt.Sprintf("TCP %s: odpowiada w %.1f ms", port, float64(time.Since(t).Microseconds())/1000)
			}
		}(i, port)
	}
	wg.Wait()
	var lines []string
	for _, p := range probes {
		if p != "" {
			lines = append(lines, p)
		}
	}
	args := []string{"-c", "4", host}
	if runtime.GOOS == "windows" {
		args = []string{"-n", "4", host}
	}
	if out, err := runTool(pingTimeout, "ping", args...); err == nil || out != "" {
		lines = append(lines, out)
	}
	if len(lines) == 0 {
		lines = append(lines, "Brak odpowiedzi")
	}
	textReply(w, lines)
}

func netDNS(w http.ResponseWriter, q netToolReq) {
	name := q.str("name")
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
	textReply(w, lines)
}

// netPorts – TCP connect scan of a port range (at most maxPortRange ports, portScanWorkers at once).
func netPorts(w http.ResponseWriter, q netToolReq) {
	host := q.str("host")
	from, to := q.num("from", 1), q.num("to", 1024)
	if to-from > maxPortRange || from < 1 || to > 65535 || to < from {
		httpErr(w, 400, "zakres maks. 4096 portów (1–65535)")
		return
	}
	open := scanPorts(host, from, to)
	txt := "Brak otwartych portów w zakresie"
	if len(open) > 0 {
		ps := make([]string, len(open))
		for i, p := range open {
			ps[i] = strconv.Itoa(p)
		}
		txt = "Otwarte porty: " + strings.Join(ps, ", ")
	}
	writeJSON(w, 200, map[string]any{"text": txt})
}

func scanPorts(host string, from, to int) []int {
	var mu sync.Mutex
	var open []int
	sem := make(chan struct{}, portScanWorkers)
	var wg sync.WaitGroup
	for p := from; p <= to; p++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(p int) {
			defer wg.Done()
			defer func() { <-sem }()
			if c, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(p)), portScanTimeout); err == nil {
				c.Close()
				mu.Lock()
				open = append(open, p)
				mu.Unlock()
			}
		}(p)
	}
	wg.Wait()
	sort.Ints(open)
	return open
}

func netTrace(w http.ResponseWriter, q netToolReq) {
	host := q.str("host")
	bin, args := "traceroute", []string{"-n", "-w", "2", "-q", "1", "-m", "20", host}
	if runtime.GOOS == "windows" {
		bin, args = "tracert", []string{"-d", "-w", "1000", "-h", "20", host}
	}
	out, err := runTool(tracerouteTimeout, bin, args...)
	if err != nil && out == "" {
		out = "Brak programu " + bin + " na tym urządzeniu"
	}
	writeJSON(w, 200, map[string]any{"text": out})
}

// netSpeed – Wi‑Fi speed test to another device: download then upload of N MB.
func (a *App) netSpeed(w http.ResponseWriter, q netToolReq) {
	mb := maxInt(1, minInt(maxSpeedTestMB, q.num("mb", defaultSpeedMB)))
	var addr string
	a.cl.View(func(s *State) {
		if n := s.Nodes[q.str("target")]; n != nil {
			addr = n.HTTP
		}
	})
	if addr == "" {
		httpErr(w, 400, "nieznane urządzenie")
		return
	}
	key := a.cfg.Snapshot().ClusterKey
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
	down := megabits(n, time.Since(t))
	t = time.Now()
	req, _ = http.NewRequest("POST", fmt.Sprintf("http://%s/internal/speed", addr), io.LimitReader(zeroReader{}, int64(mb)<<20))
	req.Header.Set("Authorization", "Bearer "+key)
	resp, err = httpClient.Do(req)
	up := 0.0
	if err == nil {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		up = megabits(int64(mb)<<20, time.Since(t))
	}
	writeJSON(w, 200, map[string]any{"down": down, "up": up, "text": fmt.Sprintf("Pobieranie: %.0f Mb/s · wysyłanie: %.0f Mb/s (%d MB przez Wi‑Fi)", down, up, mb)})
}

// megabits – transfer speed in Mb/s.
func megabits(n int64, d time.Duration) float64 { return float64(n) * 8 / d.Seconds() / 1e6 }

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

// noDotFiles – the hosted site never shows hidden files and folders (.git with the repository
// history and settings, .env with passwords…).
func noDotFiles(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, part := range strings.Split(r.URL.Path, "/") {
			if strings.HasPrefix(part, ".") {
				http.NotFound(w, r)
				return
			}
		}
		h.ServeHTTP(w, r)
	})
}
