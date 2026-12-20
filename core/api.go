package main

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed web/index.html web/workspace.js web/workspace.css web/app.js web/help.js web/i18n.js web/i18n
var webFS embed.FS

type App struct {
	cfg     *Config
	dataDir string
	self    NodeInfo
	cl      *Cluster
	ag      *Agent
	sch     *Scheduler
	disc    *Discovery

	startOnce sync.Once
	ctx       context.Context
	started   time.Time
	exiting   atomic.Bool // rdzeń się zamyka – nie nadpisuj spisu procesów

	pendingConfig sync.Map
	library       modelLibrary
	testingCPU    atomic.Bool
	localOnce     sync.Once
	localMux      map[string]http.HandlerFunc // /api/local/<sub> → handler (see localRoutes)
}

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", a.handleIndex)
	mux.HandleFunc("/help.js", a.handleHelpJS)
	mux.HandleFunc("/app.js", a.handleAppJS)
	mux.HandleFunc("/workspace.js", a.handleWorkspace)
	mux.HandleFunc("/workspace.css", a.handleWorkspace)
	mux.HandleFunc("/i18n.js", a.handleI18n)
	mux.HandleFunc("/i18n/", a.handleI18n)
	mux.HandleFunc("/api/qr.svg", a.need(lvlViewer, a.handleQR))
	mux.HandleFunc("/api/hello", a.handleHello)

	// kreator pierwszego uruchomienia (tylko z tego urządzenia)
	mux.HandleFunc("/api/setup/discover", a.localOnly(a.handleDiscover))
	mux.HandleFunc("/api/setup/auto", a.localOnly(a.handleAutoDecide))
	mux.HandleFunc("/api/setup/detect", a.localOnly(a.handleDetect))
	mux.HandleFunc("/api/setup/create", a.localOnly(a.handleCreate))
	mux.HandleFunc("/api/setup/join", a.localOnly(a.handleJoinSetup))

	// ustawienia i narzędzia tego urządzenia
	mux.HandleFunc("/api/local/", a.localOrKey(a.handleLocal))
	mux.HandleFunc("/api/tool-package", a.need(lvlAdmin, a.handleToolPackage))
	// pamięć roju i wyszukiwanie w sieci są częścią czatu – wystarczy rola „użytkownik”
	mux.HandleFunc("/api/local/rag", a.need(lvlUser, a.handleRAG))
	mux.HandleFunc("/api/local/rag/", a.need(lvlUser, a.handleRAG))
	mux.HandleFunc("/api/local/web-search", a.need(lvlUser, a.handleWebSearch))
	// to samo dla innego urządzenia: /api/node/<id>/local/...
	mux.HandleFunc("/api/node/", a.need(lvlOperator, a.handleNodeProxy))

	// konta i logowanie
	mux.HandleFunc("/api/login", a.handleLoginRoute)
	mux.HandleFunc("/api/logout", a.leaderOnly(a.handleLogout))
	mux.HandleFunc("/api/me", a.handleMe)
	mux.HandleFunc("/api/me/signkey", a.handleMySignKey) // bind ephemeral action-signing key to this session
	mux.HandleFunc("/api/password", a.need(lvlViewer, a.leaderOnly(a.handlePassword)))
	mux.HandleFunc("/api/users", a.need(lvlAdmin, a.leaderOnly(a.handleUsers)))
	mux.HandleFunc("/api/users/", a.need(lvlAdmin, a.leaderOnly(a.handleUsers)))
	mux.HandleFunc("/api/ca.crt", a.handleCACert)
	mux.HandleFunc("/api/hf/models", a.need(lvlViewer, a.handleHFModels))
	mux.HandleFunc("/api/hf/files", a.need(lvlViewer, a.handleHFFiles))
	mux.HandleFunc("/api/hf/info", a.need(lvlViewer, a.handleHFInfo))
	mux.HandleFunc("/api/hf/batch", a.need(lvlViewer, a.handleHFBatch))
	mux.HandleFunc("/api/hf/download", a.need(lvlOperator, a.handleHFDownload))
	mux.HandleFunc("/api/models/delete", a.need(lvlOperator, a.leaderOnly(a.handleModelDelete)))
	mux.HandleFunc("/api/update/asset/", a.need(lvlViewer, a.handleUpdateAsset)) // pliki wydania dla urządzeń roju
	mux.HandleFunc("/api/updates", a.byMethod(lvlViewer, lvlOperator, a.leaderOnly(a.handleUpdates)))

	// klaster
	mux.HandleFunc("/api/state", a.need(lvlViewer, a.handleState))
	mux.HandleFunc("/api/join-info", a.need(lvlAdmin, a.handleJoinInfo))
	mux.HandleFunc("/api/join-qr.svg", a.need(lvlAdmin, a.handleJoinQR))
	mux.HandleFunc("/api/cluster/plan", a.need(lvlViewer, a.handleClusterPlan))
	mux.HandleFunc("/api/jobs", a.need(lvlUser, a.leaderOnly(a.handleCreateJob)))
	mux.HandleFunc("/api/jobs/", a.need(lvlUser, a.leaderOnly(a.handleJobAction)))
	mux.HandleFunc("/api/timings", a.need(lvlAdmin, func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, timingSpecs) }))
	mux.HandleFunc("/api/settings", a.need(lvlAdmin, a.handleSettings))
	mux.HandleFunc("/api/events", a.need(lvlAdmin, a.leaderOnly(a.handleClearEvents)))
	mux.HandleFunc("/api/nodes/", a.need(lvlOperator, a.leaderOnly(a.handleNodeAction2)))
	mux.HandleFunc("/api/files/", a.filesAuth(a.handleFiles))
	mux.HandleFunc("/api/upload", a.need(lvlUser, a.handleUpload))

	// API zgodne z OpenAI – dowolna aplikacja może korzystać z klastra
	mux.HandleFunc("/v1/chat/completions", a.aiAuth(a.handleChatCompletions))
	mux.HandleFunc("/v1/models", a.aiAuth(a.handleModels))
	a.aiRoutes(mux)   // + /v1/embeddings, /v1/completions, API zgodne z Ollamą
	a.taskRoutes(mux) // obrazy, muzyka, wideo, mowa, transkrypcja, dowolne zadania
	mux.HandleFunc("/internal/embed", a.auth(a.handleInternalEmbed))

	// komunikacja między urządzeniami
	mux.HandleFunc("/internal/ping", a.auth(a.handleInternalPing))
	mux.HandleFunc("/internal/append", a.auth(a.handleAppend))
	mux.HandleFunc("/internal/vote", a.auth(a.handleVote))
	mux.HandleFunc("/internal/timeout-now", a.auth(a.handleTimeoutNow))
	mux.HandleFunc("/internal/config-confirm", a.auth(a.confirmConfig))
	mux.HandleFunc("/internal/report", a.auth(a.leaderOnly(a.handleReport)))
	mux.HandleFunc("/internal/join", a.auth(a.leaderOnly(a.handleJoin)))
	mux.HandleFunc("/internal/progress", a.auth(a.leaderOnly(a.handleProgress)))
	mux.HandleFunc("/internal/done", a.auth(a.leaderOnly(a.handleDone)))
	mux.HandleFunc("/internal/file-add", a.auth(a.leaderOnly(a.handleFileAdd)))
	mux.HandleFunc("/internal/file-replica", a.auth(a.leaderOnly(a.handleFileReplica)))
	mux.HandleFunc("/internal/file/", a.auth(a.handleServeFile))
	mux.HandleFunc("/internal/speed", a.auth(a.handleSpeed))
	mux.HandleFunc("/internal/model-file", a.auth(a.handleModelFile))
	a.testRoutes(mux)
	mux.HandleFunc("/internal/wake-request", a.auth(a.leaderOnly(a.handleWakeRequest)))
	mux.HandleFunc("/internal/wake-status", a.auth(a.handleWakeStatus))
	mux.HandleFunc("/api/wake", a.need(lvlOperator, a.leaderOnly(a.handleWakeDecision)))
	mux.HandleFunc("/api/local/gate", a.localOnly(a.handleGate))
	mux.HandleFunc("/api/local/status", a.localOnly(a.handleLocalStatus))
	mux.HandleFunc("/internal/merge", a.auth(a.leaderOnly(a.handleMerge)))
	mux.HandleFunc("/internal/file-adopt", a.auth(a.leaderOnly(a.handleFileAdopt)))
	mux.HandleFunc("/internal/event", a.auth(a.leaderOnly(a.handleInternalEvent)))
	mux.HandleFunc("/internal/model-source", a.auth(a.leaderOnly(a.handleModelSource)))
	return browserGuard(a.logRequests(mux))
}

// handleClearEvents – DELETE /api/events: clears the event history (leaves one entry about it).
func (a *App) handleClearEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != "DELETE" {
		httpErr(w, 405, "tylko DELETE")
		return
	}
	who := r.Header.Get("X-Swarm-User")
	if _, err := a.cl.Apply(func(s *State) {
		n := len(s.Events)
		s.Events = nil
		s.addEvent("info", fmt.Sprintf("Historia zdarzeń wyczyszczona (%d wpisów) – %s", n, who))
	}); err != nil {
		httpErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// handleModelSource – a device tells the coordinator where a model file can be downloaded from.
func (a *App) handleModelSource(w http.ResponseWriter, r *http.Request) {
	var q struct{ Name, URL string }
	readJSON(r, &q)
	if q.Name != "" && q.URL != "" {
		a.cl.Apply(func(st *State) {
			if st.Settings.ModelSources == nil {
				st.Settings.ModelSources = map[string]string{}
			}
			st.Settings.ModelSources[q.Name] = q.URL
		})
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (a *App) handleInternalPing(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, a.cl.handlePing())
}

// configDiff – zmienione pola ustawień urządzenia (do dziennika).
func configDiff(a, b Config) string {
	flat := func(c Config) map[string]string {
		out := map[string]string{}
		for k, v := range map[string]any{"nazwa": c.Name, "foldery": c.Dirs, "limity": c.Limits, "silnik": c.Llama, "zewnętrzne": c.Externals,
			"narzędzia": len(c.Tools), "seeds": c.Seeds, "www": c.Web, "start": c.AutoJoin} {
			{
				bs, _ := json.Marshal(v)
				var fields map[string]any
				if json.Unmarshal(bs, &fields) == nil {
					for fk, fv := range fields {
						fb, _ := json.Marshal(fv)
						out[k+"."+fk] = string(fb)
					}
					continue
				}
				out[k] = string(bs)
			}
		}
		return out
	}
	fa, fb := flat(a), flat(b)
	var ch []string
	for k, v := range fb {
		if fa[k] != v {
			ch = append(ch, k+": "+shorten(fa[k], 60)+" → "+shorten(v, 60))
		}
	}
	sort.Strings(ch)
	if len(ch) == 0 {
		return "bez zmian"
	}
	return strings.Join(ch, "; ")
}

// statusWriter – kod odpowiedzi do dziennika.
type statusWriter struct {
	http.ResponseWriter
	code int
	n    int64
}

func (s *statusWriter) WriteHeader(c int) { s.code = c; s.ResponseWriter.WriteHeader(c) }
func (s *statusWriter) Write(b []byte) (int, error) {
	n, err := s.ResponseWriter.Write(b)
	s.n += int64(n)
	return n, err
}
func (s *statusWriter) Flush() {
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// logRequests – dziennik działań: każda zmiana z panelu albo API (POST/PUT/DELETE) i pobrania plików –
// kto, co, wynik i czas. Bez treści rozmów i bez częstych zapytań o stan oraz ruchu między urządzeniami.
func (a *App) logRequests(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		// normalnie cichniemy ruch między urządzeniami i częste odczyty stanu; w trybie debug
		// (loguj wszystko) nie pomijamy niczego
		noise := strings.HasPrefix(p, "/internal/") || r.Header.Get("X-Swarm-Node") == "1" ||
			(r.Method == "GET" && !strings.Contains(p, "/download") && !strings.HasPrefix(p, "/api/update/asset/"))
		if noise && !logLevelAtLeast(logDebug) {
			h.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, code: 200}
		func() {
			defer func() {
				if e := recover(); e != nil {
					logf("PANIKA przy %s %s: %v\n%s", r.Method, redactPath(p, r.URL.RawQuery), e, redactSecrets(string(debug.Stack())))
					if sw.code == 200 && sw.n == 0 {
						httpErr(sw, 500, "błąd wewnętrzny")
					}
				}
			}()
			h.ServeHTTP(sw, r)
		}()
		who := r.Header.Get("X-Swarm-User") // ustawia need() po sprawdzeniu uprawnień
		if who == "" {
			who = "?"
		}
		from := r.RemoteAddr
		if i := strings.LastIndex(from, ":"); i > 0 {
			from = from[:i]
		}
		if logLevelAtLeast(logDebug) {
			role := r.Header.Get("X-Swarm-Role")
			if role == "" {
				role = "-"
			}
			logf("%s %s – %d (%s/%s, %s, %dB, %s)", r.Method, redactPath(p, r.URL.RawQuery), sw.code,
				who, role, from, sw.n, time.Since(start).Round(time.Millisecond))
			return
		}
		logf("%s %s – %d (%s, %s, %s)", r.Method, p, sw.code, who, from, time.Since(start).Round(time.Millisecond))
	})
}

// ---------- uprawnienia ----------

func (a *App) auth(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cfg := a.cfg.Snapshot()
		if testBlocked(r) || (gate.active.Load() && strings.HasPrefix(r.URL.Path, "/internal/")) {
			httpErr(w, 503, "niedostępne")
			return
		}
		if encOn.Load() && !peerVerified(r) && !fromThisDevice(r) {
			httpErr(w, 403, "Rój wymaga szyfrowania – zaktualizuj aplikację na tym urządzeniu")
			return
		}
		if !cfg.SetupDone || !keyOK(r, cfg.ClusterKey) {
			httpErr(w, 401, "Brak lub zły klucz klastra")
			return
		}
		h(w, r)
	}
}

func (a *App) localOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !trustedLocal(r) && !keyOK(r, a.cfg.Snapshot().ClusterKey) {
			httpErr(w, 403, "Kreator jest dostępny tylko na tym urządzeniu (http://127.0.0.1)")
			return
		}
		h(w, r)
	}
}

func (a *App) localOrKey(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cfg := a.cfg.Snapshot()
		if !cfg.SetupDone && trustedLocal(r) {
			h(w, r)
			return
		}
		if cfg.SetupDone {
			a.need(lvlOperator, h)(w, r)
			return
		}
		httpErr(w, 401, "Brak lub zły klucz klastra")
	}
}

func (a *App) leaderOnly(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if a.cl.IsLeader() {
			h(w, r)
			return
		}
		a.cl.proxyToLeader(w, r)
	}
}

// ---------- strona ----------

// panelTabs – zakładki panelu mają własne adresy (/czat, /modele…): każdą można otworzyć w osobnej karcie.
var panelTabs = map[string]bool{"pulpit": true, "czat": true, "obrazy": true, "dokumenty": true, "muzyka": true, "zadania": true, "pliki": true, "modele": true, "narzedzia": true,
	"uslugi": true, "urzadzenia": true, "moc": true, "pamiec": true, "siec": true, "api": true, "zdarzenia": true, "ustawienia": true, "pomoc": true,
	"samouczki": true, "informacje": true}

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/index.html" && !panelTabs[strings.Trim(r.URL.Path, "/")] {
		http.NotFound(w, r)
		return
	}
	b, _ := webFS.ReadFile("web/index.html")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(b)
}

// handleI18n – panel translation engine (/i18n.js) and catalogues (/i18n/<lang>.json).
func (a *App) handleI18n(w http.ResponseWriter, r *http.Request) {
	name := "web/i18n.js"
	ctype := "text/javascript; charset=utf-8"
	if strings.HasPrefix(r.URL.Path, "/i18n/") {
		lang := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/i18n/"), ".json")
		if !langSupported(lang) || lang == "pl" {
			http.NotFound(w, r)
			return
		}
		name, ctype = "web/i18n/"+lang+".json", "application/json; charset=utf-8"
	}
	b, err := webFS.ReadFile(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(b)
}

func (a *App) handleWorkspace(w http.ResponseWriter, r *http.Request) {
	name, mime := "web/workspace.js", "text/javascript"
	if r.URL.Path == "/workspace.css" {
		name, mime = "web/workspace.css", "text/css"
	}
	b, err := webFS.ReadFile(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", mime+"; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(b)
}

func (a *App) handleAppJS(w http.ResponseWriter, r *http.Request) {
	b, _ := webFS.ReadFile("web/app.js")
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(b)
}

func (a *App) handleHelpJS(w http.ResponseWriter, r *http.Request) {
	b, _ := webFS.ReadFile("web/help.js")
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(b)
}

// handleQR – kod QR dowolnego adresu https (np. pobranie aplikacji dla nowego urządzenia).
func (a *App) handleQR(w http.ResponseWriter, r *http.Request) {
	t := r.URL.Query().Get("text")
	if len(t) > 600 || !strings.HasPrefix(t, "https://") {
		httpErr(w, 400, "kod QR tylko dla adresów https:// (do 600 znaków)")
		return
	}
	q, err := qrEncode(t)
	if err != nil {
		httpErr(w, 500, err.Error())
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "max-age=3600")
	w.Write([]byte(q.SVG(6)))
}

func (a *App) handleHello(w http.ResponseWriter, r *http.Request) {
	cfg := a.cfg.Snapshot()
	out := map[string]any{
		"app": "I am THE SWARM", "version": appVersion, "setupDone": cfg.SetupDone, "name": cfg.Name,
		"lang": a.deviceLang(), "langSetting": cfg.Lang, "systemLang": systemLang(), "langs": supportedLangs,
		"clusterName": cfg.ClusterName, "platform": platformName(), "arch": runtime.GOARCH,
		"local": isLocalRequest(r), "self": a.self.ID, "http": selfHTTP(),
		"build": appBuild, "buildTime": appBuildTime, "go": runtime.Version(), "kind": installKind(), "llama": llamaTag,
	}
	localFree := true
	a.cl.View(func(s *State) { localFree = s.Settings.LocalAccess != "login" })
	if trustedLocal(r) && cfg.SetupDone && localFree {
		out["key"] = cfg.ClusterKey // na własnym urządzeniu logujemy automatycznie
	}
	out["tlsPort"] = tlsPortFor(cfg.HTTPPort)
	out["https"] = r.TLS != nil
	writeJSON(w, 200, out)
}

// ---------- kreator ----------

func (a *App) handleDiscover(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, a.disc.Found())
}

// handleAutoDecide – aplikacja sama decyduje: jest rój w sieci → dołącz (element),
// nie ma → załóż nowy (to urządzenie zostaje koordynatorem).
func (a *App) handleAutoDecide(w http.ResponseWriter, r *http.Request) {
	type cl struct {
		Name   string   `json:"name"`
		Tag    string   `json:"tag"`
		Nodes  []string `json:"nodes"`
		Leader string   `json:"leader"`
	}
	m := map[string]*cl{}
	for _, f := range a.disc.Found() {
		if !f.Setup || f.Tag == "" {
			continue
		}
		c := m[f.Tag]
		if c == nil {
			c = &cl{Name: f.ClusterName, Tag: f.Tag}
			m[f.Tag] = c
		}
		c.Nodes = append(c.Nodes, f.Name)
		if f.Leader {
			c.Leader = f.Name
		}
	}
	var list []*cl
	for _, c := range m {
		list = append(list, c)
	}
	decision := "create"
	if len(list) > 0 {
		decision = "join"
	}
	writeJSON(w, 200, map[string]any{"decision": decision, "clusters": list, "listening": time.Since(a.started).Seconds()})
}

type detectResult struct {
	LlamaServer string   `json:"llamaServer"`
	RPCServer   string   `json:"rpcServer"`
	Ollama      bool     `json:"ollama"`
	OllamaURL   string   `json:"ollamaUrl"`
	Termux      bool     `json:"termux"`
	App         bool     `json:"app"` // uruchomione z aplikacji Android (APK)
	TermuxAPI   bool     `json:"termuxApi"`
	Defaults    Config   `json:"defaults"`
	Hints       []string `json:"hints"`
}

func findBinary(names ...string) string {
	for _, n := range names {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	home, _ := os.UserHomeDir()
	for _, n := range names {
		for _, d := range []string{filepath.Join(home, "llama.cpp", "build", "bin"), filepath.Join(home, "llama.cpp"),
			"/usr/local/bin", "/opt/llama.cpp/bin", `C:\llama.cpp`, `C:\llama.cpp\bin`, filepath.Join(home, "AppData", "Local", "llama.cpp")} {
			for _, ext := range []string{"", ".exe"} {
				p := filepath.Join(d, n+ext)
				if st, err := os.Stat(p); err == nil && !st.IsDir() {
					return p
				}
			}
		}
	}
	return ""
}

func (a *App) handleDetect(w http.ResponseWriter, r *http.Request) {
	cfg := a.cfg.Snapshot()
	res := detectResult{Defaults: cfg}
	res.Defaults.ClusterKey = ""
	res.LlamaServer = findBinary("llama-server")
	res.RPCServer = findBinary("rpc-server", "ggml-rpc-server", "llama-rpc-server")
	if os.Getenv("SWARM_LLAMA_SERVER") != "" {
		res.LlamaServer, res.App = "@wbudowany", true
	}
	if os.Getenv("SWARM_RPC_SERVER") != "" {
		res.RPCServer = "@wbudowany"
	}
	if callJSON(context.Background(), "GET", "http://127.0.0.1:11434/v1/models", "", nil, nil, 1500*time.Millisecond) == nil {
		res.Ollama, res.OllamaURL = true, "http://127.0.0.1:11434"
	}
	res.Termux = isAndroid() && os.Getenv("SWARM_STATUS_FILE") == ""
	if _, err := exec.LookPath("termux-battery-status"); err == nil {
		res.TermuxAPI = true
	}
	if res.Termux && res.LlamaServer == "" {
		res.Hints = append(res.Hints, "W Termuksie zainstaluj silnik: pkg install llama-cpp")
	}
	if res.Termux && !res.TermuxAPI {
		res.Hints = append(res.Hints, "Dla odczytu baterii i Wi‑Fi: zainstaluj aplikację Termux:API oraz pkg install termux-api")
	}
	if res.LlamaServer == "" && !res.Termux {
		res.Hints = append(res.Hints, "Nie znaleziono llama-server – podaj ścieżkę albo dodaj zewnętrzny serwer (np. Ollama)")
	}
	writeJSON(w, 200, res)
}

type setupReq struct {
	Name        string      `json:"name"`
	ClusterName string      `json:"clusterName"`
	Address     string      `json:"address"`
	Key         string      `json:"key"`
	Code        string      `json:"code"` // kod z QR: iamtheswarm://join?...
	Dirs        Dirs        `json:"dirs"`
	Limits      Limits      `json:"limits"`
	Llama       LlamaConfig `json:"llama"`
	Externals   []External  `json:"externals"`
	Tools       []Tool      `json:"tools"`
}

func (a *App) applySetup(q setupReq) {
	a.cfg.Update(func(c *Config) {
		if q.Name != "" {
			c.Name = q.Name
		}
		if q.Dirs.Models != "" {
			c.Dirs = q.Dirs
		}
		if q.Limits.Mode != "" {
			c.Limits = q.Limits
			c.Limits.normalize()
		}
		c.Llama = q.Llama
		if c.Llama.CtxSize == 0 {
			c.Llama.CtxSize = defaultCtx()
		}
		if c.Llama.RPCPort == 0 {
			c.Llama.RPCPort = 50052
		}
		c.Externals = q.Externals
		if q.Tools != nil {
			c.Tools = q.Tools
		}
	})
	cfg := a.cfg.Snapshot()
	for _, d := range []string{cfg.Dirs.Models, cfg.Dirs.Outputs, cfg.Dirs.Downloads, cfg.Dirs.Cache} {
		os.MkdirAll(d, 0o755)
	}
	a.self.Name = cfg.Name
	a.cl.self.Name = cfg.Name
	a.ag.self.Name = cfg.Name
}

func (a *App) handleCreate(w http.ResponseWriter, r *http.Request) {
	var q setupReq
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	if err := validateRPCConfig(&q.Llama); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	if q.ClusterName == "" {
		q.ClusterName = "Rój"
	}
	a.applySetup(q)
	a.cfg.Update(func(c *Config) {
		c.ClusterKey = newKey()
		c.ClusterName = q.ClusterName
		c.SetupDone = true
	})
	a.cl.Bootstrap(q.ClusterName)
	a.startServices()
	writeJSON(w, 200, map[string]any{"ok": true, "key": a.cfg.Snapshot().ClusterKey})
}

func (a *App) handleJoinSetup(w http.ResponseWriter, r *http.Request) {
	var q setupReq
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	if err := validateRPCConfig(&q.Llama); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	cands := []string{}
	if q.Code != "" {
		_, addrs, key, ok := parseJoinCode(q.Code)
		if !ok {
			httpErr(w, 400, "Nieprawidłowy kod dołączenia")
			return
		}
		q.Key, cands = key, addrs
	}
	if q.Address != "" {
		ad := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(q.Address), "http://"), "https://")
		ad = strings.TrimSuffix(ad, "/")
		if !strings.Contains(ad, ":") {
			ad += ":7700"
		}
		cands = append([]string{ad}, cands...)
	}
	// rój wykryty w sieci (rozgłoszenia) – też próbujemy, gdy adresy z kodu są nieaktualne
	tag := clusterTag(strings.TrimSpace(q.Key))
	for _, f := range a.disc.Found() {
		if f.Tag == tag {
			cands = appendUnique(cands, f.HTTP)
		}
	}
	if len(cands) == 0 || q.Key == "" {
		httpErr(w, 400, "Podaj kod dołączenia (QR) albo adres i klucz roju")
		return
	}
	a.applySetup(q)
	var resp joinResp
	info := a.self
	info.Name = a.cfg.Snapshot().Name
	var lastErr error
	q.Address = ""
	for _, ad := range cands {
		lastErr = tlsCall(ad, "/internal/join", strings.TrimSpace(q.Key), info, &resp, 10*time.Second, true)
		if lastErr == nil {
			q.Address = ad
			break
		}
		if he, ok := lastErr.(*httpStatusError); ok && he.Code == 401 {
			break
		}
	}
	if lastErr != nil {
		msg := lastErr.Error()
		if he, ok := lastErr.(*httpStatusError); ok && he.Code == 401 {
			msg = "zły klucz roju"
		}
		httpErr(w, 400, "Nie udało się dołączyć: "+msg)
		return
	}
	a.cfg.Update(func(c *Config) {
		c.ClusterKey = strings.TrimSpace(q.Key)
		c.ClusterName = resp.ClusterName
		c.Seeds = appendUnique(c.Seeds, q.Address)
		if resp.LeaderHTTP != "" {
			c.Seeds = appendUnique(c.Seeds, resp.LeaderHTTP)
		}
		c.SetupDone = true
	})
	a.cl.learnLeader(resp.LeaderID, resp.LeaderHTTP)
	a.startServices()
	writeJSON(w, 200, map[string]any{"ok": true})
}

func appendUnique(l []string, x string) []string {
	for _, v := range l {
		if v == x {
			return l
		}
	}
	return append(l, x)
}

// ---------- ustawienia urządzenia ----------

// localRoutes – exact /api/local/<sub> paths handled by their own handlers (checked before the
// built-in ones below); built once.
func (a *App) localRoutes() map[string]http.HandlerFunc {
	a.localOnce.Do(func() {
		a.localMux = map[string]http.HandlerFunc{
			"leave":          a.handleLeave,
			"models/delete":  a.handleLocalModelDelete,
			"models/storage": a.handleModelsStorage,
			"models/pick":    a.handleModelsPick,
			"update":         a.handleLocalUpdate,
			"logs":           a.handleLogs,
			"cpu-test":       a.handleCPUTest,
			"model-library":  a.handleModelLibrary,
			"rag":            a.handleRAG,
			"lora":           a.handleLoRA,
			"web-search":     a.handleWebSearch,
			"manage":         a.handleManage,
			"install":        a.byMethod(lvlViewer, lvlAdmin, a.handleInstall),
			"toolset":        a.handleToolset,
			"detect":         a.handleDetect,
		}
	})
	return a.localMux
}

// handleLocal – settings and actions of this device (/api/local/…).
func (a *App) handleLocal(w http.ResponseWriter, r *http.Request) {
	sub := strings.TrimPrefix(r.URL.Path, "/api/local/")
	if h := a.localRoutes()[sub]; h != nil {
		h(w, r)
		return
	}
	switch {
	case strings.HasPrefix(sub, "rag/"):
		a.handleRAG(w, r)
	case strings.HasPrefix(sub, "tools/"):
		a.handleTools(w, r, sub)
	case sub == "config" && r.Method == "GET":
		a.handleLocalConfigGet(w)
	case sub == "config":
		a.handleLocalConfigPut(w, r)
	case sub == "bench" && r.Method == "POST":
		a.handleLocalBench(w)
	case sub == "models":
		writeJSON(w, 200, a.ag.be.Models())
	case sub == "download" && r.Method == "POST":
		a.handleLocalDownload(w, r)
	case strings.HasPrefix(sub, "download/") && strings.HasSuffix(sub, "/remove"):
		a.handleDownloadsRemove(w, r, strings.TrimSuffix(strings.TrimPrefix(sub, "download/"), "/remove"))
	case sub == "downloads/clear":
		a.handleDownloadsRemove(w, r, "")
	case sub == "downloads/keep" && r.Method == "POST":
		a.handleDownloadsKeep(w, r)
	case strings.HasPrefix(sub, "download/") && strings.HasSuffix(sub, "/cancel"):
		a.ag.dl.Cancel(strings.TrimSuffix(strings.TrimPrefix(sub, "download/"), "/cancel"))
		writeJSON(w, 200, map[string]any{"ok": true})
	case sub == "downloads":
		writeJSON(w, 200, a.ag.dl.List())
	case sub == "unload" && r.Method == "POST":
		a.ag.be.Stop()
		writeJSON(w, 200, map[string]any{"ok": true})
	default:
		http.NotFound(w, r)
	}
}

func (a *App) handleLocalConfigGet(w http.ResponseWriter) {
	cfg := a.cfg.Snapshot()
	ver := revision(cfg)
	cfg.ClusterKey = ""
	cfg.LinkedModels = nil
	writeJSON(w, 200, map[string]any{"version": ver, "config": cfg, "metrics": a.ag.mc.Collect(cfg.Dirs), "report": a.ag.buildReport(), "systemLang": systemLang()})
}

// applyConfigUpdate – copies the settings a panel may change from q into c (fields left empty
// in q keep their current value where noted).
func applyConfigUpdate(c *Config, q *Config) {
	if q.Name != "" {
		c.Name = q.Name
	}
	if q.Dirs.Models != "" {
		c.Dirs = q.Dirs
	}
	if q.Limits.Mode != "" {
		c.Limits = q.Limits
		c.Limits.normalize()
	}
	c.Llama = q.Llama
	c.Externals = q.Externals
	if q.Tools != nil {
		c.Tools = q.Tools
	}
	if q.Seeds != nil {
		c.Seeds = q.Seeds
	}
	c.Web = q.Web
	c.Lang = normLang(q.Lang)
	c.KeepScreenOn = q.KeepScreenOn
	c.RAGEnabled = q.RAGEnabled
	c.RAGPrivate = q.RAGPrivate
	c.LoRAEnabled = q.LoRAEnabled
	c.LoRAModel = q.LoRAModel
	c.LoRAExact = q.LoRAExact
	c.LoRAAdapter = q.LoRAAdapter
	c.WebSearchEnabled = q.WebSearchEnabled
	c.WebSearchProvider = q.WebSearchProvider
	c.SearXURL = q.SearXURL
	if q.AutoJoin == "ask" || q.AutoJoin == "auto" || q.AutoJoin == "off" {
		c.AutoJoin = q.AutoJoin
	}
	c.LogLevel = q.LogLevel

}

// rpcSettingsChanged – whether the rpc-server has to be restarted. Other settings do not touch a
// running rpc-server, in which another device may keep a part of its model.
func rpcSettingsChanged(before, after LlamaConfig) bool {
	return before.RPCPath != after.RPCPath || before.RPCPort != after.RPCPort || before.RPCArgs != after.RPCArgs || before.ShareRAM != after.ShareRAM
}

func (a *App) handleLocalConfigPut(w http.ResponseWriter, r *http.Request) {
	if !a.allowDeviceConfig(r) {
		denyConfig(w, r)
		return
	}
	p, ok := parsePatch(w, r)
	if !ok {
		return
	}
	before := a.cfg.Snapshot()
	if revision(before) != p.Version {
		conflict(w)
		return
	}
	for k := range p.Changes {
		switch k {
		case "name", "dirs", "limits", "llama", "externals", "seeds", "web", "lang", "keepScreenOn", "ragEnabled", "ragPrivate", "loraEnabled", "loraModel", "loraExact", "loraAdapter", "webSearchEnabled", "webSearchProvider", "searxUrl", "autoJoin", "logLevel":
		default:
			httpErr(w, 400, "Nieznane ustawienie")
			return
		}
	}
	q, err := mergeFields(before, p)
	if err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	if a.callerLevel(r) < lvlAdmin {
		cand := before
		applyConfigUpdate(&cand, &q)
		if why := adminChangeReason(before, cand); why != "" {
			httpErr(w, 403, "Tylko administrator może zmienić: "+why)
			return
		}
	}
	if p.Changes["llama"] != nil {
		if err := validateRPCConfig(&q.Llama); err != nil {
			httpErr(w, 400, err.Error())
			return
		}
	}
	if q.LoRAEnabled && q.LoRAExact && (!before.LoRAEnabled || !before.LoRAExact || before.LoRAModel != q.LoRAModel || before.LoRAAdapter != q.LoRAAdapter) {
		if err := validateLoRA(&before, q.LoRAModel, q.LoRAAdapter); err != nil {
			httpErr(w, 400, err.Error())
			return
		}
	}
	a.cfg.mu.Lock()
	if revision(a.cfg) != p.Version {
		a.cfg.mu.Unlock()
		conflict(w)
		return
	}
	applyConfigUpdate(a.cfg, &q)

	savedVersion := revision(a.cfg)
	err = a.cfg.saveLocked()
	if err != nil {
		before.mu = a.cfg.mu
		*a.cfg = before
	}
	a.cfg.mu.Unlock()
	if err != nil {
		httpErr(w, 500, err.Error())
		return
	}
	cfg := a.cfg.Snapshot()
	setLogLevel(cfg.LogLevel)
	a.self.Name, a.cl.self.Name, a.ag.self.Name = cfg.Name, cfg.Name, cfg.Name
	for _, d := range []string{cfg.Dirs.Models, cfg.Dirs.Outputs, cfg.Dirs.Downloads, cfg.Dirs.Cache} {
		os.MkdirAll(d, 0o755)
	}
	a.ag.be.Rescan()
	if rpcSettingsChanged(before.Llama, cfg.Llama) {
		a.ag.be.EnsureRPC(false)
	}
	go a.ag.adapt()
	logLang = a.deviceLang() // dziennik i powiadomienia od razu w nowym języku
	setKeepAwake(cfg.KeepScreenOn)
	logf("Ustawienia urządzenia zmienione (%s): %s", r.Header.Get("X-Swarm-User"), a.self.ID+" · "+changeSummary(before, cfg))
	writeJSON(w, 200, map[string]any{"ok": true, "version": savedVersion})
}

func (a *App) handleLocalBench(w http.ResponseWriter) {
	if !a.testingCPU.CompareAndSwap(false, true) {
		httpErr(w, 409, "Test już trwa")
		return
	}
	defer a.testingCPU.Store(false)
	a.ag.mu.Lock()
	budget := a.ag.ramBudget
	a.ag.mu.Unlock()
	if budget == 0 {
		t, _ := sysMemory()
		budget = t / 2
	}
	res := runBenchmark(runtime.NumCPU(), budget)
	a.cfg.Update(func(c *Config) { c.Bench = res })
	writeJSON(w, 200, res)
}

func (a *App) handleLocalDownload(w http.ResponseWriter, r *http.Request) {
	var q struct{ URL, Dir, Name string }
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	d, err := a.ag.dl.Start(q.URL, q.Dir, q.Name)
	if err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, d)
}

func (a *App) handleNodeProxy(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/node/")
	i := strings.Index(rest, "/")
	if i < 0 {
		http.NotFound(w, r)
		return
	}
	id, sub := rest[:i], rest[i:]
	if !strings.HasPrefix(sub, "/local/") {
		http.NotFound(w, r)
		return
	}
	if (sub == "/local/config" || sub == "/local/toolset") && r.Method != "GET" {
		if !coordinatorPanel(a, r) {
			denyConfig(w, r)
			return
		}
		if r.Method != "PATCH" {
			httpErr(w, 405, "PATCH")
			return
		}
		if id != a.self.ID {
			b, e := patchBody(r)
			if e != nil {
				httpErr(w, 400, e.Error())
				return
			}
			ticket := configTicket(id, r, b)
			a.pendingConfig.Store(ticket, true)
			defer a.pendingConfig.Delete(ticket)
		}
	}
	if id == a.self.ID {
		r.URL.Path = "/api" + sub
		a.handleLocal(w, r)
		return
	}
	var addr string
	a.cl.View(func(s *State) {
		if n := s.Nodes[id]; n != nil {
			addr = n.HTTP
		}
	})
	if addr == "" {
		httpErr(w, 404, "nieznane urządzenie")
		return
	}
	target, _ := url.Parse("http://" + addr)
	p := httputil.NewSingleHostReverseProxy(target)
	p.Transport = httpClient.Transport
	key := a.cfg.Snapshot().ClusterKey
	p.Director = func(req *http.Request) {
		req.URL.Scheme, req.URL.Host = "http", addr
		req.URL.Path = "/api" + sub
		req.Host = addr
		req.Header.Set("Authorization", "Bearer "+key) // urządzenie → urządzenie
		req.Header.Set("X-Swarm-Node", "1")            // X-Swarm-User / X-Swarm-Role ustawił need()
		stripBrowserCSRFHeaders(req)                   // proxied, key-authenticated (+signed) call – nie browserowy CSRF
	}
	p.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		httpErr(w, 502, "Urządzenie nie odpowiada: "+err.Error())
	}
	p.ServeHTTP(w, r)
}

// ---------- klaster ----------

func (a *App) handleState(w http.ResponseWriter, r *http.Request) {
	var st *State
	var ver string
	a.cl.View(func(s *State) { st = s.clone(); ver = settingsVersion(s) })
	// do panelu nie wysyłamy pełnych zapytań czatu (mogą być duże)
	if r.URL.Query().Get("full") != "1" {
		for _, j := range st.Jobs {
			j.Request = nil
		}
	}
	sanitizeState(st, roleLevel[r.Header.Get("X-Swarm-Role")])
	writeJSON(w, 200, map[string]any{"settingsVersion": ver, "info": a.cl.Info(), "state": st, "reports": a.cl.Reports(), "self": a.self.ID, "now": time.Now(),
		"me": map[string]any{"name": r.Header.Get("X-Swarm-User"), "role": r.Header.Get("X-Swarm-Role")}})
}

func (a *App) handleJoinInfo(w http.ResponseWriter, r *http.Request) {
	cfg := a.cfg.Snapshot()
	var addrs []string
	a.cl.View(func(s *State) {
		for _, v := range s.Voters {
			if n := s.Nodes[v]; n != nil {
				addrs = append(addrs, n.HTTP)
			}
		}
	})
	writeJSON(w, 200, map[string]any{"key": cfg.ClusterKey, "clusterName": cfg.ClusterName, "addresses": addrs, "code": a.joinCode()})
}

// joinCode – kod dołączenia: adresy rady (urządzeń, które najczęściej działają) + klucz.
func (a *App) joinCode() string {
	cfg := a.cfg.Snapshot()
	var addrs []string
	a.cl.View(func(s *State) {
		if l := s.Nodes[s.Leader]; l != nil {
			addrs = append(addrs, l.HTTP)
		}
		for _, v := range s.Voters {
			if n := s.Nodes[v]; n != nil && len(addrs) < 4 {
				addrs = appendUnique(addrs, n.HTTP)
			}
		}
	})
	if len(addrs) == 0 {
		addrs = []string{selfHTTP()}
	}
	return makeJoinCode(cfg.ClusterName, addrs, cfg.ClusterKey)
}

func (a *App) handleJoinQR(w http.ResponseWriter, r *http.Request) {
	q, err := qrEncode(a.joinCode())
	if err != nil {
		httpErr(w, 500, err.Error())
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "no-store")
	w.Write([]byte(q.SVG(6)))
}

func (a *App) handleTimeoutNow(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Term uint64 `json:"term"`
	}
	readJSON(r, &q)
	if !a.cl.handleTimeoutNow(q.Term) {
		httpErr(w, 409, "nie mogę przejąć roli")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

type createJobReq struct {
	Warmup  bool              `json:"warmup,omitempty"` // one-shot model preload, never retry after loss of the device
	Kind    string            `json:"kind"`
	Title   string            `json:"title"`
	Model   string            `json:"model"`
	Request json.RawMessage   `json:"request,omitempty"`
	Tool    string            `json:"tool,omitempty"`
	Params  map[string]string `json:"params,omitempty"`
	Origin  string            `json:"origin"`
	SaveTo  string            `json:"saveTo,omitempty"`
	Strict  bool              `json:"strict,omitempty"`
	WaitSec int               `json:"waitSec,omitempty"`
}

const maxUserPendingJobs = 100 // zadań w toku na jedno konto (nie-admin)

func (a *App) handleCreateJob(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		httpErr(w, 405, "POST")
		return
	}
	var q createJobReq
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	if q.Kind != "chat" && q.Kind != "tool" {
		httpErr(w, 400, "kind: chat | tool")
		return
	}
	j := &Job{ID: newID(), Warmup: q.Warmup, Kind: q.Kind, Title: q.Title, Model: q.Model, Request: q.Request, Tool: q.Tool,
		Params: q.Params, Origin: q.Origin, SaveTo: q.SaveTo, Strict: q.Strict, WaitSec: q.WaitSec, Status: "queued", Created: time.Now(), Updated: time.Now()}
	if j.Title == "" {
		j.Title = q.Tool
	}
	who := r.Header.Get("X-Swarm-User")
	j.By = who
	// limit nieskończonego kolejkowania przez jedno konto (albo klucz API): przejęte/złośliwe konto
	// nie zapcha roju tysiącami zadań. Admin bez limitu.
	if a.identity(r).Level < lvlAdmin && who != "" {
		pending := 0
		a.cl.View(func(st *State) {
			for _, x := range st.Jobs {
				if x.By == who && (x.Status == "queued" || x.Status == "running" || x.Status == "paused") {
					pending++
				}
			}
		})
		if pending >= maxUserPendingJobs {
			httpErr(w, 429, fmt.Sprintf("Za dużo zadań w toku (%d) – poczekaj, aż się zakończą", pending))
			return
		}
	}
	v, err := a.cl.Apply(func(st *State) {
		st.Jobs[j.ID] = j
		st.addEvent("info", "Nowe zadanie: „"+j.Title+"”")
	})
	if err != nil {
		httpErr(w, 503, err.Error())
		return
	}
	a.cl.WaitCommit(v, 3*time.Second)
	writeJSON(w, 200, j)
}

func (a *App) handleJobAction(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/jobs/"), "/"), "/")
	id := parts[0]
	action := ""
	if len(parts) > 1 {
		action = parts[1]
	}
	if r.Method == "DELETE" {
		action = "delete"
	}
	found := false
	_, err := a.cl.Apply(func(st *State) {
		j := st.Jobs[id]
		if j == nil {
			return
		}
		found = true
		switch action {
		case "cancel":
			if j.Status == "running" || j.Status == "queued" || j.Status == "paused" {
				j.Status, j.Finished, j.Updated = "cancelled", time.Now(), time.Now()
				st.addEvent("info", "Anulowano „"+j.Title+"”")
			}
		case "retry":
			if j.Status == "failed" || j.Status == "cancelled" || j.Status == "paused" {
				j.RPC, j.RPCNodes, j.Split = nil, nil, nil
				j.Status, j.Error, j.Node, j.Attempts, j.Updated = "queued", "", "", 0, time.Now()
			}
		case "delete":
			st.delJob(id)
		}
	})
	if err != nil {
		httpErr(w, 503, err.Error())
		return
	}
	if !found {
		httpErr(w, 404, "nie ma takiego zadania")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (a *App) handleSettings(w http.ResponseWriter, r *http.Request) {
	if !coordinatorPanel(a, r) {
		denyConfig(w, r)
		return
	}
	p, ok := parsePatch(w, r)
	if !ok {
		return
	}
	var q Settings
	var err error
	var stale bool
	a.cl.View(func(st *State) {
		stale = p.Version != settingsVersion(st)
		if !stale {
			q, err = mergeFields(st.Settings, p)
		}
	})
	if stale {
		conflict(w)
		return
	}
	if err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	if !q.AllowSharding && q.ModelCluster.Enabled {
		httpErr(w, 409, "Zatrzymaj klaster przed wyłączeniem podziału lub włącz podział w Mocy obliczeniowej")
		return
	}
	if err := q.Timings.validate(); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	if err := q.Compute.validate(); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	if !validUpdateKey(q.UpdateKey) {
		httpErr(w, 400, "Zły klucz publiczny aktualizacji – oczekiwano ed25519 w base64 (32 bajty) albo pusty")
		return
	}
	switch q.SignActions {
	case "", "off", "audit", "enforce":
	default:
		httpErr(w, 400, "signActions: off | audit | enforce")
		return
	}
	_, err = a.cl.applyChecked(func(st *State) bool { return settingsVersion(st) == p.Version }, func(st *State) {
		if q.Fallbacks == nil {
			q.Fallbacks = map[string][]string{}
		}
		if q.MaxVoters < 1 {
			q.MaxVoters = 5
		}
		if q.KeepJobs < 10 {
			q.KeepJobs = 150
		}
		if q.OrphanFiles == "" {
			q.OrphanFiles = "adopt"
		}
		if q.DegradeWaitSec < 1 {
			q.DegradeWaitSec = 60
		}
		if q.ModelCopies < 1 && p.Changes["modelCopies"] != nil {
			q.ModelCopies = 2
		}
		if q.ModelSources == nil {
			q.ModelSources = st.Settings.ModelSources
		}
		if q.ModelSources == nil {
			q.ModelSources = map[string]string{}
		}
		// aktualizacje bez pytania to zmiana bezpieczeństwa – osobny wpis w Zdarzeniach (kto i dla którego urządzenia)
		who := r.Header.Get("X-Swarm-User")
		// zaufany klucz podpisu aktualizacji to korzeń zaufania – każda zmiana ma ślad w Zdarzeniach
		if strings.TrimSpace(q.UpdateKey) != strings.TrimSpace(st.Settings.UpdateKey) {
			act := "ustawiono"
			if strings.TrimSpace(q.UpdateKey) == "" {
				act = "WYCZYSZCZONO (weryfikacja podpisu wyłączona)"
			} else if strings.TrimSpace(st.Settings.UpdateKey) != "" {
				act = "ZMIENIONO"
			}
			st.addEvent("warn", fmt.Sprintf("Zaufany klucz podpisu aktualizacji: %s (%s)", act, who))
		}
		if q.SignActions != st.Settings.SignActions {
			st.addEvent("warn", fmt.Sprintf("Podpisywanie działań: %s (%s)", map[string]string{"": "wyłączone", "off": "wyłączone", "audit": "audyt", "enforce": "WYMAGANE"}[q.SignActions], who))
		}
		for id := range st.Nodes {
			if q.UpdateSilent[id] != st.Settings.UpdateSilent[id] {
				st.addEvent("warn", fmt.Sprintf("Aktualizacje bez pytania %s dla %s (%s)",
					map[bool]string{true: "WŁĄCZONE", false: "wyłączone"}[q.UpdateSilent[id]], st.nodeName(id), who))
			}
		}
		for id := range q.UpdateSilent { // tylko istniejące urządzenia
			if st.Nodes[id] == nil || !q.UpdateSilent[id] {
				delete(q.UpdateSilent, id)
			}
		}
		st.addEvent("info", "Ustawienia · "+a.self.ID+" · "+who+" · "+changeSummary(st.Settings, q))
		if old := st.Settings.ModelCluster; old.Enabled && !q.ModelCluster.Enabled {
			for _, j := range st.Jobs {
				if j.Warmup && j.Model == old.Model && (j.Status == "queued" || j.Status == "running" || j.Status == "paused") {
					j.Status, j.Finished, j.Updated = "cancelled", time.Now(), time.Now()
				}
			}
		}
		st.Settings = q
		st.SettingsAt = time.Now()

	})
	if err == errRevision {
		conflict(w)
		return
	}
	if err != nil {
		httpErr(w, 503, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (a *App) handleNodeAction(w http.ResponseWriter, r *http.Request) {
	id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/nodes/"), "/")
	if r.Method != "DELETE" {
		httpErr(w, 405, "DELETE")
		return
	}
	if id == a.self.ID {
		httpErr(w, 400, "nie można usunąć koordynatora")
		return
	}
	found := false
	_, err := a.cl.Apply(func(st *State) {
		if st.Nodes[id] == nil {
			return
		}
		found = true
		name := st.nodeName(id)
		delete(st.Nodes, id)
		st.SettingsAt = time.Now()
		if st.Deleted == nil {
			st.Deleted = map[string]Tomb{}
		}
		st.Deleted["node:"+id] = Tomb{T: st.SettingsAt, Kind: "node"}
		delete(st.Settings.UpdateSilent, id)
		delete(st.WakeRequests, id)
		st.Settings.WakeAutoApprove = removeStr(st.Settings.WakeAutoApprove, id)
		delete(a.cl.reports, id) // Apply holds the cluster lock.
		st.Voters = removeStr(st.Voters, id)
		cfg := &st.Settings
		if cfg.OutputNode == id {
			cfg.OutputNode = ""
			if cfg.OutputPolicy == "node" {
				cfg.OutputPolicy = "worker"
			}
		}
		if cfg.ModelCluster.Head == id {
			cfg.ModelCluster.Head = ""
		}
		cfg.ModelCluster.Workers = removeStr(cfg.ModelCluster.Workers, id)
		if pct, ok := cfg.Compute.Percent[id]; ok {
			delete(cfg.Compute.Percent, id)
			if pct > 0 && cfg.Compute.Mode == "manual" {
				cfg.Compute = ComputePolicy{Mode: "auto"}
				st.addEvent("info", "Po usunięciu urządzenia włączono automatyczny podział obliczeń")
			}
		}
		for _, f := range st.Files {
			if f != nil {
				f.Targets = removeStr(f.Targets, id)
			}
		}
		st.addEvent("info", "Usunięto urządzenie "+name)
	})
	if err != nil {
		httpErr(w, 503, err.Error())
		return
	}
	if !found {
		httpErr(w, 404, "nieznane urządzenie")
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// ---------- pliki ----------

func (a *App) handleFiles(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/files/"), "/"), "/")
	id := parts[0]
	action := ""
	if len(parts) > 1 {
		action = parts[1]
	}
	switch {
	case action == "download" || action == "view":
		a.streamFile(w, r, id, action == "view")
	case action == "save" && r.Method == "POST":
		if !a.cl.IsLeader() {
			a.cl.proxyToLeader(w, r)
			return
		}
		var q struct{ Node string }
		readJSON(r, &q)
		a.cl.Apply(func(st *State) {
			if f := st.Files[id]; f != nil && st.Nodes[q.Node] != nil {
				f.Targets = appendUnique(f.Targets, q.Node)
				st.addEvent("info", "Kopiowanie „"+f.Name+"” na "+st.nodeName(q.Node))
			}
		})
		writeJSON(w, 200, map[string]any{"ok": true})
	case r.Method == "DELETE":
		if !a.cl.IsLeader() {
			a.cl.proxyToLeader(w, r)
			return
		}
		a.cl.Apply(func(st *State) { st.delFile(id) }) // urządzenia same skasują swoje kopie z dysku
		writeJSON(w, 200, map[string]any{"ok": true})
	default:
		http.NotFound(w, r)
	}
}

// waitFile – czeka, aż wpis pliku pojawi się w lokalnej kopii stanu roju.
func (a *App) waitFile(id string, max time.Duration) bool {
	deadline := time.Now().Add(max)
	for {
		ok := false
		a.cl.View(func(s *State) { _, ok = s.Files[id] })
		if ok || time.Now().After(deadline) {
			return ok
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func (a *App) streamFile(w http.ResponseWriter, r *http.Request, id string, inline bool) {
	fe, addr, ok := a.ag.fileSource(id)
	if !ok && a.waitFile(id, 3*time.Second) { // wpis mógł jeszcze nie dotrzeć od koordynatora
		fe, addr, ok = a.ag.fileSource(id)
	}
	if !ok {
		httpErr(w, 404, "nie ma takiego pliku w roju (usunięty albo z innego roju)")
		return
	}
	if addr == "self" && !fileExists(fe.Paths[a.self.ID]) {
		// kopia na tym urządzeniu zniknęła z dysku – spróbuj innego urządzenia z kopią
		addr = ""
		a.cl.View(func(s *State) {
			for _, rp := range fe.Replicas {
				if n := s.Nodes[rp]; n != nil && rp != a.self.ID && n.HTTP != "" {
					addr = n.HTTP
					break
				}
			}
		})
		if addr == "" {
			httpErr(w, 404, "plik „"+fe.Name+"” zniknął z dysku tego urządzenia, a innych kopii nie ma")
			return
		}
	}
	disp := "attachment"
	if inline {
		disp = "inline"
	}
	isolateFile(w, fe.Name)
	w.Header().Set("Content-Disposition", fmt.Sprintf("%s; filename*=UTF-8''%s", disp, url.PathEscape(fe.Name)))
	if addr == "self" {
		http.ServeFile(w, r, fe.Paths[a.self.ID])
		return
	}
	if addr == "" {
		httpErr(w, 503, "żadne urządzenie z kopią pliku nie jest dostępne")
		return
	}
	req, _ := http.NewRequestWithContext(r.Context(), "GET", "http://"+addr+"/internal/file/"+id, nil)
	req.Header.Set("Authorization", "Bearer "+a.cfg.Snapshot().ClusterKey)
	if rg := r.Header.Get("Range"); rg != "" {
		req.Header.Set("Range", rg)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		httpErr(w, 502, err.Error())
		return
	}
	defer resp.Body.Close()
	for _, h := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges"} {
		if v := resp.Header.Get(h); v != "" {
			w.Header().Set(h, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func (a *App) handleServeFile(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/internal/file/")
	var path string
	a.cl.View(func(s *State) {
		if f := s.Files[id]; f != nil {
			path = f.Paths[a.self.ID]
		}
	})
	if path == "" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, path)
}

func (a *App) handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		httpErr(w, 405, "POST")
		return
	}
	name := safeName(r.URL.Query().Get("name"))
	dir := filepath.Join(a.cfg.Snapshot().Dirs.Downloads, "Wgrane")
	os.MkdirAll(dir, 0o755)
	dst := uniquePath(filepath.Join(dir, name))
	f, err := os.Create(dst)
	if err != nil {
		httpErr(w, 500, err.Error())
		return
	}
	n, err := io.Copy(f, io.LimitReader(r.Body, 8<<30))
	f.Close()
	if err != nil {
		os.Remove(dst)
		httpErr(w, 500, err.Error())
		return
	}
	var resp struct {
		ID string `json:"id"`
	}
	if err := a.cl.forwardJSON("/internal/file-add", map[string]any{"name": name, "size": n, "node": a.self.ID, "path": dst, "kind": "upload"}, &resp); err != nil {
		httpErr(w, 503, err.Error())
		return
	}
	// koordynator zapisał plik w stanie roju – czekamy, aż wpis dotrze też tutaj (inaczej
	// natychmiastowe otwarcie pliku na tym urządzeniu dawało „HTTP 404”)
	a.waitFile(resp.ID, 5*time.Second)
	writeJSON(w, 200, map[string]any{"id": resp.ID, "name": name, "size": n})
}

// ---------- API zgodne z OpenAI ----------

func (a *App) handleModels(w http.ResponseWriter, r *http.Request) {
	seen := map[string]bool{}
	data := []map[string]any{}
	for _, v := range []string{"auto", "swarm-auto", "swarm-chat", "swarm-code", "swarm-vision", "swarm-embedding"} {
		data = append(data, map[string]any{"id": v, "object": "model", "owned_by": "swarm"})
	}
	for _, rep := range a.cl.Reports() {
		if time.Since(rep.ReceivedAt) > 20*time.Second {
			continue
		}
		for _, m := range rep.Models {
			if !seen[m.Name] {
				seen[m.Name] = true
				data = append(data, map[string]any{"id": m.Name, "object": "model", "owned_by": "swarm"})
			}
		}
	}
	writeJSON(w, 200, map[string]any{"object": "list", "data": data})
}

func chatTitle(body map[string]any) string {
	msgs, _ := body["messages"].([]any)
	for i := len(msgs) - 1; i >= 0; i-- {
		m, _ := msgs[i].(map[string]any)
		if m["role"] == "user" {
			if s, ok := m["content"].(string); ok {
				return shorten(strings.ReplaceAll(s, "\n", " "), 60)
			}
		}
	}
	return "Czat"
}

// handleChatCompletions – działa na urządzeniu, do którego przyszło zapytanie.
// Zadanie trafia do koordynatora, a odpowiedź czytamy z replikowanego stanu,
// więc klient nie traci odpowiedzi, gdy w trakcie zmieni się koordynator.
// chatJobTimeout – how long an API chat request waits for its job.
const chatJobTimeout = 2 * time.Hour

// handleChatCompletions – OpenAI-compatible chat: the request becomes a swarm job, and the answer
// is streamed (or returned) as the job progresses.
func (a *App) handleChatCompletions(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		httpErr(w, 405, "POST")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 32<<20))
	if err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		httpErr(w, 400, "zły JSON")
		return
	}
	addChatResponseLanguage(body, a.deviceLang())
	stream, _ := body["stream"].(bool)
	model, raw, ok := a.routeChatModel(w, r, body, raw)
	if !ok {
		return
	}
	var job Job
	strict, wait := requestPolicy(r, body)
	warmup := r.Header.Get("X-Swarm-Warmup") == "1"
	title := chatTitle(body)
	if warmup {
		title = "Ładowanie modelu " + model
	}
	if err := a.cl.forwardJSON("/api/jobs", createJobReq{Kind: "chat", Warmup: warmup, Title: title, Model: model, Request: raw, Origin: a.self.ID, Strict: strict || warmup, WaitSec: wait}, &job); err != nil {
		httpErr(w, 503, "Nie udało się zlecić zadania: "+err.Error())
		return
	}
	w.Header().Set("X-Swarm-Job", job.ID)
	a.followChatJob(w, r, job.ID, model, stream)
}

// routeChatModel – resolves "swarm-auto" and switches to a vision model when the conversation
// has images; returns the model and the (possibly rewritten) request. ok=false: error written.
func (a *App) routeChatModel(w http.ResponseWriter, r *http.Request, body map[string]any, raw []byte) (string, []byte, bool) {
	model, _ := body["model"].(string)
	if model == "swarm-auto" { // rój sam dobiera model (albo łańcuch modeli) do zadania
		var note string
		body, note = a.resolveAuto(withPolicy(r), body)
		model, _ = body["model"].(string)
		raw, _ = json.Marshal(body)
		if note != "" {
			w.Header().Set("X-Swarm-Route", note)
		}
	}
	if !a.modelKnown(model) {
		// no device has it, none had it, it cannot be downloaded and has no fallback – waiting for
		// "a stronger device" would only keep the caller hanging
		if strict, _ := requestPolicy(r, body); strict {
			httpErr(w, 404, "Model „"+model+"” nie istnieje w roju (żadne urządzenie go nie ma i nie znam jego źródła)")
			return "", nil, false
		}
		w.Header().Set("X-Swarm-Route", "model „"+model+"” nie istnieje w roju – użyto modelu auto")
		model = "auto"
		body["model"] = model
		raw, _ = json.Marshal(body)
	}
	if !hasImages(body) {
		return model, raw, true
	}
	vis, known := a.visionSupport(model)
	if vis {
		return model, raw, true // wybrany model rozumie obrazy
	}
	// Model nie rozumie obrazów. Jeśli obrazy są tylko w HISTORII, a bieżąca wiadomość jest tekstowa,
	// użytkownik chce pracować tekstowo – usuwamy stare obrazy zamiast blokować czat.
	if !lastUserHasImage(body) {
		body = stripImages(body)
		raw, _ = json.Marshal(body)
		w.Header().Set("X-Swarm-Route", "tryb tekstowy – pominięto obrazy z wcześniejszych wiadomości")
		return model, raw, true
	}
	// Obraz jest w bieżącej wiadomości: potrzebny model z projektorem obrazu (mmproj).
	if !a.anyVisionModel() {
		httpErr(w, 400, "Żaden model w roju nie rozumie obrazów. Pobierz model multimodalny razem z plikiem mmproj: Modele → Modele multimodalne (np. Gemma 3, Qwen2.5-VL, SmolVLM).")
		return "", nil, false
	}
	if known {
		w.Header().Set("X-Swarm-Route", "wybrany model nie rozumie obrazów – użyto modelu multimodalnego")
	}
	model = "swarm-vision"
	body["model"] = model
	raw, _ = json.Marshal(body)
	return model, raw, true
}

// chatOut – writes the OpenAI chat response (SSE chunks or one JSON object).
type chatOut struct {
	w       http.ResponseWriter
	flusher http.Flusher
	stream  bool
	jobID   string
	id      string
	created int64
	final   *Job // set when the job is done (its context size goes into the last chunk)
}

func newChatOut(w http.ResponseWriter, jobID string, stream bool) *chatOut {
	o := &chatOut{w: w, stream: stream, jobID: jobID, id: "chatcmpl-" + jobID, created: time.Now().Unix()}
	if stream {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(200)
		o.flusher, _ = w.(http.Flusher)
	}
	return o
}

func (o *chatOut) send(v any) {
	b, _ := json.Marshal(v)
	fmt.Fprintf(o.w, "data: %s\n\n", b)
	o.flush()
}

func (o *chatOut) flush() {
	if o.flusher != nil {
		o.flusher.Flush()
	}
}

// chunk – one streamed delta.
func (o *chatOut) chunk(delta map[string]any, finish any, runModel, node string) {
	sw := map[string]any{"job": o.jobID, "node": node}
	if o.final != nil && o.final.Ctx > 0 {
		sw["ctx"], sw["tokens"] = o.final.Ctx, o.final.Tokens // panel kompresuje rozmowę, zanim przestanie się mieścić
	}
	if o.final != nil && o.final.Speed != nil {
		sw["speed"] = o.final.Speed
	}
	o.send(map[string]any{"id": o.id, "object": "chat.completion.chunk", "created": o.created, "model": runModel,
		"choices": []any{map[string]any{"index": 0, "delta": delta, "finish_reason": finish}},
		"swarm":   sw})
}

// status – job state shown under the answer (e.g. „wczytuję model … 45%”).
func (o *chatOut) status(runModel, node, status string) {
	o.send(map[string]any{"id": o.id, "object": "chat.completion.chunk", "created": o.created, "model": runModel,
		"choices": []any{map[string]any{"index": 0, "delta": map[string]any{}, "finish_reason": nil}},
		"swarm":   map[string]any{"job": o.jobID, "node": node, "status": status}})
}

func (o *chatOut) done(j *Job, node string) {
	if o.stream {
		o.final = j
		o.chunk(map[string]any{}, j.Finish, j.RunModel, node)
		fmt.Fprint(o.w, "data: [DONE]\n\n")
		o.flush()
		return
	}
	writeJSON(o.w, 200, map[string]any{"id": o.id, "object": "chat.completion", "created": o.created, "model": j.RunModel,
		"choices": []any{map[string]any{"index": 0, "message": chatMsg(j.Result, j.Thinking), "finish_reason": j.Finish}},
		"swarm":   map[string]any{"job": o.jobID, "node": node, "history": j.History, "ctx": j.Ctx, "tokens": j.Tokens, "speed": j.Speed}})
}

func (o *chatOut) fail(msg string) {
	if o.stream {
		b, _ := json.Marshal(map[string]any{"error": map[string]any{"message": msg}})
		fmt.Fprintf(o.w, "data: %s\n\ndata: [DONE]\n\n", b)
		return
	}
	httpErr(o.w, 500, msg)
}

// jobSnapshot – a copy of the job and the name of its device.
func (a *App) jobSnapshot(id string) (Job, string, bool) {
	var j Job
	var node string
	ok := false
	a.cl.View(func(s *State) {
		if x := s.Jobs[id]; x != nil {
			j, node, ok = *x, s.nodeName(x.Node), true
		}
	})
	return j, node, ok
}

func keepChatOnDisconnect(r *http.Request, stream bool) bool {
	return stream && r.Header.Get("X-Swarm-Continue") == "1"
}

// followChatJob – sends the job's progress (thinking, text, status) until it ends; wakes up on
// every state change and at least once a second.
func (a *App) followChatJob(w http.ResponseWriter, r *http.Request, jobID, model string, stream bool) {
	sub := a.cl.Subscribe()
	defer a.cl.Unsubscribe(sub)
	out := newChatOut(w, jobID, stream)
	if stream {
		out.chunk(map[string]any{"role": "assistant", "content": ""}, nil, model, "")
	}
	deadline := time.Now().Add(chatJobTimeout)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	sent, sentThink, lastNote := 0, 0, ""
	for time.Now().Before(deadline) {
		if j, nodeName, ok := a.jobSnapshot(jobID); ok {
			text := j.Partial
			if j.Status == "done" {
				text = j.Result
			}
			if stream && len(j.Thinking) > sentThink { // „myślenie” modelu – jak w llama-server: delta.reasoning_content
				out.chunk(map[string]any{"reasoning_content": j.Thinking[sentThink:]}, nil, j.RunModel, nodeName)
				sentThink = len(j.Thinking)
			}
			if stream && len(text) > sent {
				out.chunk(map[string]any{"content": text[sent:]}, nil, j.RunModel, nodeName)
				sent = len(text)
			}
			if stream && j.Status != "done" && sent == 0 {
				st := j.Note
				if j.Status == "running" && j.Log != "" {
					st = j.Log
				}
				if st != "" && st != lastNote {
					lastNote = st
					out.status(j.RunModel, nodeName, st)
				}
			}
			switch j.Status {
			case "done":
				out.done(&j, nodeName)
				return
			case "failed":
				out.fail(j.Error)
				return
			case "cancelled":
				out.fail("anulowano")
				return
			}
		}
		select {
		case <-r.Context().Done():
			// The panel can reattach by job ID after reloading. Other clients
			// retain cancellation on disconnect. Explicit Stop uses /cancel.
			if !keepChatOnDisconnect(r, stream) {
				go a.cl.forwardJSON("/api/jobs/"+jobID+"/cancel", map[string]any{}, nil)
			}
			return
		case <-sub:
		case <-tick.C:
		}
	}
	httpErr(w, 504, "przekroczono czas")
}

// ---------- komunikacja wewnętrzna ----------

func (a *App) handleAppend(w http.ResponseWriter, r *http.Request) {
	var q appendReq
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, a.cl.handleAppend(q))
}

func (a *App) handleVote(w http.ResponseWriter, r *http.Request) {
	var q voteReq
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, a.cl.handleVote(q))
}

func (a *App) handleReport(w http.ResponseWriter, r *http.Request) {
	var q Report
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	a.cl.SubmitReport(&q)
	known := true
	a.cl.View(func(s *State) { _, known = s.Nodes[q.ID] })
	// known=false: the device was removed from the swarm while it was running – it stops getting
	// the swarm state, so it must be told to join again (it has the key, it is a member)
	writeJSON(w, 200, map[string]any{"ok": true, "known": known})
}

type joinResp struct {
	LeaderID    string `json:"leaderId"`
	LeaderHTTP  string `json:"leaderHttp"`
	ClusterName string `json:"clusterName"`
}

func (a *App) handleJoin(w http.ResponseWriter, r *http.Request) {
	var n NodeInfo
	if err := readJSON(r, &n); err != nil || n.ID == "" {
		httpErr(w, 400, "złe dane urządzenia")
		return
	}
	cname := ""
	a.cl.Apply(func(st *State) {
		cname = st.Settings.ClusterName
		if x := st.Nodes[n.ID]; x != nil {
			x.HTTP, x.Name, x.Platform, x.Arch = n.HTTP, n.Name, n.Platform, n.Arch
			return
		}
		delete(st.Deleted, "node:"+n.ID)
		n.Joined = time.Now()
		cp := n
		st.Nodes[n.ID] = &cp
		st.addEvent("ok", "Dołączyło urządzenie "+n.Name+" ("+n.Platform+")")
	})
	writeJSON(w, 200, joinResp{LeaderID: a.self.ID, LeaderHTTP: selfHTTP(), ClusterName: cname})
}

func (a *App) handleProgress(w http.ResponseWriter, r *http.Request) {
	var q progressReq
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	code := a.sch.onProgress(q)
	writeJSON(w, code, map[string]any{"ok": code == 200})
}

func (a *App) handleDone(w http.ResponseWriter, r *http.Request) {
	var q doneReq
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	code, v := a.sch.onDone(q)
	if code == 200 && v > 0 {
		a.cl.WaitCommit(v, 3*time.Second)
	}
	writeJSON(w, code, map[string]any{"ok": code == 200})
}

func (a *App) handleFileAdd(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Name, Node, Path, Kind string
		Size                   int64
	}
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	id := newID()
	v, err := a.cl.Apply(func(st *State) {
		st.Files[id] = &FileEntry{ID: id, Name: q.Name, Kind: q.Kind, Size: q.Size, Replicas: []string{q.Node},
			Paths: map[string]string{q.Node: q.Path}, Created: time.Now()}
	})
	if err != nil {
		httpErr(w, 503, err.Error())
		return
	}
	a.cl.WaitCommit(v, 3*time.Second)
	writeJSON(w, 200, map[string]any{"id": id})
}

func (a *App) handleFileReplica(w http.ResponseWriter, r *http.Request) {
	var q struct{ ID, Node, Path string }
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	a.cl.Apply(func(st *State) {
		if f := st.Files[q.ID]; f != nil {
			f.Replicas = appendUnique(f.Replicas, q.Node)
			if f.Paths == nil {
				f.Paths = map[string]string{}
			}
			f.Paths[q.Node] = q.Path
			st.addEvent("ok", "Zapisano „"+f.Name+"” na "+st.nodeName(q.Node))
		}
	})
	writeJSON(w, 200, map[string]any{"ok": true})
}

// handleClusterPlan – podgląd podziału modelu na urządzenia (tryb „klaster modelu”).
func (a *App) handleClusterPlan(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	reports := a.cl.Reports()
	alive := func(id string) bool {
		rep := reports[id]
		return rep != nil && time.Since(rep.ReceivedAt) < 7*time.Second
	}
	var plan ClusterPlan
	a.cl.View(func(s *State) {
		mc := s.Settings.ModelCluster
		model := firstNonEmpty(q.Get("model"), mc.Model)
		head := q.Get("head")
		if !q.Has("head") && model == mc.Model {
			head = mc.Head
		}
		var workers []string
		if w := q.Get("workers"); w != "" {
			workers = strings.Split(w, ",")
		} else if !q.Has("workers") && model == mc.Model {
			workers = mc.Workers
		}
		plan = previewCluster(s, reports, alive, model, head, workers, q.Get("force") == "1")
	})
	writeJSON(w, 200, plan)
}

func chatMsg(content, thinking string) map[string]any {
	m := map[string]any{"role": "assistant", "content": content}
	if thinking != "" {
		m["reasoning_content"] = thinking
	}
	return m
}

// modelKnown – the swarm has heard of this model: a device reports it (also one that is away now),
// it has a download source, a fallback list, or it is the emergency/cluster model. Names are
// compared without ".gguf", case-insensitively, also without an Ollama ":tag".
func (a *App) modelKnown(model string) bool {
	m := strings.TrimSpace(model)
	if m == "" || m == "auto" || m == "default" || strings.HasPrefix(m, "swarm-") {
		return true
	}
	norm := func(s string) string {
		s = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(s), ".gguf"))
		if i := strings.LastIndex(s, ":"); i > 0 && !strings.Contains(s[i:], "/") {
			s = s[:i]
		}
		return s
	}
	want := norm(m)
	for _, r := range a.cl.Reports() {
		if r == nil {
			continue
		}
		for _, x := range r.Models {
			if norm(x.Name) == want {
				return true
			}
		}
	}
	known := false
	a.cl.View(func(s *State) {
		st := s.Settings
		for name := range st.ModelSources {
			known = known || norm(name) == want
		}
		for name := range st.Fallbacks {
			known = known || norm(name) == want
		}
		known = known || norm(st.EmergencyModel.Name) == want || norm(st.ModelCluster.Model) == want
	})
	return known
}
