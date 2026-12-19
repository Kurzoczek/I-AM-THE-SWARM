package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

// Limits – jak bardzo aplikacja może obciążać urządzenie.
type Limits struct {
	Mode             string `json:"mode"`             // "auto" | "manual" | "force" (Wymuś)
	MaxRAMPercent    int    `json:"maxRamPercent"`    // maks. % całego RAM dla zadań
	MaxThreads       int    `json:"maxThreads"`       // 0 = automatycznie
	Slots            int    `json:"slots"`            // ile zadań naraz
	MinBattery       int    `json:"minBattery"`       // poniżej tego (bez ładowania) nie przyjmuje pracy
	RequireCharging  bool   `json:"requireCharging"`  // pracuj tylko podczas ładowania
	MaxTempC         int    `json:"maxTempC"`         // powyżej – pauza
	AllowCoordinator bool   `json:"allowCoordinator"` // może zostać koordynatorem (wyliczane z Role)
	Role             string `json:"role"`             // auto | agent (tylko element) | prefer (preferuj jako koordynatora)
	NoSwap           bool   `json:"noSwap,omitempty"` // nie korzystaj ze swapu, gdy brakuje RAM (domyślnie korzysta)
}

type Dirs struct {
	PreviousModels      string `json:"previousModels,omitempty"`
	DefaultModelScanDir string `json:"defaultModelScanDir,omitempty"`
	DefaultModels       string `json:"defaultModels,omitempty"`
	Models              string `json:"models"`
	Outputs             string `json:"outputs"`
	Downloads           string `json:"downloads"`
	Cache               string `json:"cache"`
}

// LlamaConfig – zarządzany przez aplikację llama-server (+ rpc-server do dzielenia modeli).
type LlamaConfig struct {
	ServerPath string `json:"serverPath"`
	CtxSize    int    `json:"ctxSize"`
	ExtraArgs  string `json:"extraArgs"`
	KVCache    string `json:"kvCache,omitempty"` // context cache type: "" – auto (q8_0), "f16", "q4_0"…
	NoDraft    bool   `json:"noDraft,omitempty"` // no speculative decoding with a small draft model
	KeepLoaded bool   `json:"keepLoaded"`
	RPCPath    string `json:"rpcPath"`
	ShareRAM   bool   `json:"shareRam"` // udostępniaj RAM innym do dzielenia dużych modeli
	ShareRAMMB int    `json:"shareRamMb"`
	RPCPort    int    `json:"rpcPort"`
	RPCArgs    string `json:"rpcArgs"` // dodatkowe argumenty rpc-server
}

// External – zewnętrzny serwer zgodny z OpenAI (np. Ollama, LM Studio, inny llama-server).
type External struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Key  string `json:"key,omitempty"`
}

type ToolParam struct {
	Name    string `json:"name"`
	Label   string `json:"label"`
	Type    string `json:"type"` // text | textarea | number | file | select
	Default string `json:"default"`
	Options string `json:"options,omitempty"` // dla select: a|b|c
}

// Tool – dowolny program wsadowy (np. ACE-Step), który klaster może uruchamiać.
type Tool struct {
	Name       string      `json:"name"`
	Title      string      `json:"title"`
	Command    string      `json:"command"`
	Args       []string    `json:"args"`
	WorkDir    string      `json:"workDir"`
	OutputGlob string      `json:"outputGlob"`
	Params     []ToolParam `json:"params"`
	MinRAMMB   int         `json:"minRamMb"`
	TimeoutMin int         `json:"timeoutMin"`
	Resumable  bool        `json:"resumable"`
	Purpose    string      `json:"purpose"`         // image | music | video | speech | transcription | other
	Stdin      string      `json:"stdin,omitempty"` // tekst podawany programowi na wejście (np. Piper)
	Needs      string      `json:"needs,omitempty"` // program z katalogu instalatora (Narzędzia → Programy)
	Note       string      `json:"note,omitempty"`  // opis dla użytkownika
}

type Config struct {
	LinkedModels      []string    `json:"linkedModels,omitempty"`
	NodeID            string      `json:"nodeId"`
	Name              string      `json:"name"`
	Lang              string      `json:"lang,omitempty"` // application language ("" = system language)
	ClusterKey        string      `json:"clusterKey"`
	ClusterName       string      `json:"clusterName"`
	HTTPPort          int         `json:"httpPort"`
	DiscPort          int         `json:"discoveryPort"`
	Advertise         string      `json:"advertise"` // ręczny adres IP (puste = auto)
	Seeds             []string    `json:"seeds"`     // znane adresy innych węzłów host:port
	SetupDone         bool        `json:"setupDone"`
	AutoJoin          string      `json:"autoJoin"`
	Paused            bool        `json:"paused"`       // praca wstrzymana zdalnie // ask | auto | off – samoczynne dołączanie po starcie / połączeniu z Wi‑Fi
	KeepScreenOn      bool        `json:"keepScreenOn"` // keep the system awake while the app runs (the screen may turn off)
	RAGEnabled        bool        `json:"ragEnabled"`
	RAGPrivate        bool        `json:"ragPrivate"` // private mode: new conversations are not saved in the swarm memory
	LoRAEnabled       bool        `json:"loraEnabled"`
	LoRAExact         bool        `json:"loraExact,omitempty"`
	LoRAModel         string      `json:"loraModel,omitempty"`
	LoRATrainer       string      `json:"loraTrainer,omitempty"` // no longer used (kept so old configs load)
	LoRAAdapter       string      `json:"loraAdapter,omitempty"` // LoRA adapter (.gguf) loaded with the model named in LoRAModel
	WebSearchEnabled  bool        `json:"webSearchEnabled"`
	WebSearchProvider string      `json:"webSearchProvider,omitempty"`
	SearXURL          string      `json:"searxUrl,omitempty"` // SearXNG address for web search
	Dirs              Dirs        `json:"dirs"`
	Limits            Limits      `json:"limits"`
	Llama             LlamaConfig `json:"llama"`
	Externals         []External  `json:"externals"`
	Tools             []Tool      `json:"tools"`
	// DownloadsKeepHours – finished downloads stay on the list this long: 0 – 24 h, -1 – until removed
	DownloadsKeepHours int          `json:"downloadsKeepHours,omitempty"`
	LogLevel           string       `json:"logLevel,omitempty"` // normal | verbose | debug (loguj wszystko)
	Schema             int          `json:"schema,omitempty"`   // wersja formatu pliku (migracje) – patrz migrate.go
	Bench              *BenchResult `json:"bench,omitempty"`
	Web                WebConfig    `json:"web"`

	path string
	mu   *sync.Mutex
}

// osDataDir – katalog danych w systemie (gdy tryb przenośny jest niedostępny).
func osDataDir() string {
	home, _ := os.UserHomeDir()
	switch {
	case runtime.GOOS == "windows":
		if a := os.Getenv("APPDATA"); a != "" {
			return filepath.Join(a, "IamTheSwarm")
		}
	case isAndroid():
		return filepath.Join(home, ".iamtheswarm")
	case runtime.GOOS == "darwin":
		return filepath.Join(home, "Library", "Application Support", "IamTheSwarm")
	}
	return filepath.Join(home, ".local", "share", "iamtheswarm")
}

// exeDir – katalog, w którym leży plik wykonywalny (po rozwiązaniu dowiązań).
func exeDir() string {
	e, err := os.Executable()
	if err != nil {
		return ""
	}
	if r, err := filepath.EvalSymlinks(e); err == nil {
		e = r
	}
	return filepath.Dir(e)
}

// dirWritable – czy w katalogu można utworzyć pliki (test zapisu).
func dirWritable(dir string) bool {
	if dir == "" {
		return false
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false
	}
	f := filepath.Join(dir, ".swarm-write-test")
	if err := os.WriteFile(f, []byte("ok"), 0o644); err != nil {
		return false
	}
	os.Remove(f)
	return true
}

// portableDataDir – katalog danych obok programu (tryb przenośny), jeśli katalog
// instalacji jest zapisywalny; inaczej "" i wracamy do katalogu systemowego.
func portableDataDir() string {
	d := exeDir()
	if d == "" {
		return ""
	}
	base := filepath.Join(d, "dane")
	if !dirWritable(base) {
		return ""
	}
	return base
}

// defaultDataDir – SWARM_DATA, potem tryb przenośny (obok programu),
// a gdy katalog instalacji jest tylko do odczytu – katalog systemowy.
func defaultDataDir() string {
	if d := os.Getenv("SWARM_DATA"); d != "" {
		return d
	}
	if p := portableDataDir(); p != "" {
		return p
	}
	return osDataDir()
}

func defaultDirs() Dirs {
	home, _ := os.UserHomeDir()
	base := filepath.Join(home, "Swarm")
	if b := os.Getenv("SWARM_DEFAULT_BASE"); b != "" { // aplikacja Android podaje katalog
		base = b
	} else if isAndroid() {
		// Termux: jeśli wykonano termux-setup-storage – pliki widoczne w pamięci telefonu
		if st, err := os.Stat(filepath.Join(home, "storage", "shared")); err == nil && st.IsDir() {
			base = filepath.Join(home, "storage", "shared", "Swarm")
		}
	}
	return Dirs{
		Models:    filepath.Join(base, "Modele"),
		Outputs:   filepath.Join(base, "Wyniki"),
		Downloads: filepath.Join(base, "Pobrane"),
		Cache:     filepath.Join(base, ".cache"),
	}
}

// defaultCtx – domyślny kontekst (tokeny); rdzeń zmniejsza go, gdy model albo pamięć nie pozwalają.
func defaultCtx() int {
	if isAndroid() {
		return 8192
	}
	return 16384
}

func defaultLimits() Limits {
	if isAndroid() {
		return Limits{Mode: "auto", MaxRAMPercent: 50, Slots: 1, MinBattery: 40, MaxTempC: 42, AllowCoordinator: true, Role: "auto"}
	}
	return Limits{Mode: "auto", MaxRAMPercent: 70, Slots: 1, MinBattery: 30, MaxTempC: 90, AllowCoordinator: true, Role: "auto"}
}

func loadConfig(dataDir string) (*Config, error) {
	os.MkdirAll(dataDir, 0o755)
	p := filepath.Join(dataDir, "config.json")
	c := &Config{
		NodeID:   newID(),
		HTTPPort: 7700,
		DiscPort: 7701,
		Dirs:     defaultDirs(),
		Limits:   defaultLimits(),
		Llama:    LlamaConfig{CtxSize: defaultCtx(), RPCPort: 50052, ShareRAM: true},
		path:     p,
		mu:       &sync.Mutex{},
	}
	if hn, err := os.Hostname(); err == nil {
		c.Name = hn
	}
	pdd := portableDataDir()
	portable := pdd != "" && dataDir == pdd && os.Getenv("SWARM_DATA") == ""
	if portable {
		c.Dirs.Cache = filepath.Join(dataDir, "cache") // cache idzie z danymi aplikacji (obok programu)
	}
	b, err := os.ReadFile(p)
	if err == nil {
		if err := json.Unmarshal(b, c); err == nil {
			migrateConfig(c)
		} else if err != nil {
			// a damaged file (power cut while saving, full disk) must not stop the app: keep it for
			// inspection and use the last good copy – without it the device would leave its swarm
			broken := fmt.Sprintf("%s.uszkodzony-%s", p, time.Now().Format("20060102-150405"))
			os.Rename(p, broken)
			restored := false
			if bb, e2 := os.ReadFile(p + ".bak"); e2 == nil {
				fresh := *c
				if json.Unmarshal(bb, &fresh) == nil {
					*c, restored = fresh, true
				}
			}
			log.Printf("Plik ustawień był uszkodzony (%v) – zachowany jako %s; %s", err,
				filepath.Base(broken), map[bool]string{true: "przywrócono ostatnią dobrą kopię", false: "start z ustawieniami domyślnymi"}[restored])
		}
	}
	if portable && c.Dirs.Cache == defaultDirs().Cache {
		c.Dirs.Cache = filepath.Join(dataDir, "cache") // stary domyślny cache → obok danych aplikacji
	}
	c.path = p
	if c.mu == nil {
		c.mu = &sync.Mutex{}
	}
	if c.NodeID == "" {
		c.NodeID = newID()
	}
	if c.Llama.RPCPort == 0 {
		c.Llama.RPCPort = 50052
	}
	if c.Llama.CtxSize == 0 || c.Llama.CtxSize == 4096 {
		c.Llama.CtxSize = defaultCtx() // 4096 – dawny domyślny kontekst; rdzeń sam zmniejsza, gdy brak pamięci
	}
	if c.Limits.Slots == 0 {
		c.Limits.Slots = 1
	}
	if c.AutoJoin == "" {
		c.AutoJoin = "ask"
	}
	if c.Tools == nil {
		c.Tools = []Tool{}
	}
	c.Limits.normalize()
	return c, c.Save()
}

func (c *Config) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.saveLocked()
}

func (c *Config) saveLocked() error {
	b, _ := json.MarshalIndent(c, "", "  ")
	tmp := c.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, c.path); err != nil {
		return err
	}
	// last good copy – used when config.json gets damaged
	if os.WriteFile(tmp, b, 0o600) == nil {
		os.Rename(tmp, c.path+".bak")
	}
	return nil
}

// Snapshot – kopia konfiguracji (bez blokady) do odczytu.
func (c *Config) Snapshot() Config {
	c.mu.Lock()
	defer c.mu.Unlock()
	b, _ := json.Marshal(c)
	var out Config
	json.Unmarshal(b, &out)
	out.path = c.path
	return out
}

func (c *Config) Update(fn func(c *Config)) error {
	c.mu.Lock()
	fn(c)
	c.mu.Unlock()
	return c.Save()
}

// normalize – spójność roli i zgody na koordynowanie.
func (l *Limits) normalize() {
	switch l.Role {
	case "agent", "prefer", "auto":
	default:
		if l.Role == "" && !l.AllowCoordinator && l.Mode != "" {
			l.Role = "agent"
		} else {
			l.Role = "auto"
		}
	}
	l.AllowCoordinator = l.Role != "agent"
	// values from the panel or an API client may be out of range (found in the failure simulation:
	// RAM 500 %, -5 threads were stored as they came)
	clamp := func(v, lo, hi int) int { return maxInt(lo, minInt(hi, v)) }
	l.MaxRAMPercent = clamp(l.MaxRAMPercent, 0, 100)
	l.MaxThreads = clamp(l.MaxThreads, 0, 1024)
	l.Slots = clamp(l.Slots, 0, 64)
	l.MinBattery = clamp(l.MinBattery, 0, 100)
	l.MaxTempC = clamp(l.MaxTempC, 0, 150)
	switch l.Mode {
	case "auto", "manual", "force":
	default:
		l.Mode = "auto"
	}
}
