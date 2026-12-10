package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sync"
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
	Models    string `json:"models"`
	Outputs   string `json:"outputs"`
	Downloads string `json:"downloads"`
	Cache     string `json:"cache"`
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
	NodeID            string       `json:"nodeId"`
	Name              string       `json:"name"`
	Lang              string       `json:"lang,omitempty"` // application language ("" = system language)
	ClusterKey        string       `json:"clusterKey"`
	ClusterName       string       `json:"clusterName"`
	HTTPPort          int          `json:"httpPort"`
	DiscPort          int          `json:"discoveryPort"`
	Advertise         string       `json:"advertise"` // ręczny adres IP (puste = auto)
	Seeds             []string     `json:"seeds"`     // znane adresy innych węzłów host:port
	SetupDone         bool         `json:"setupDone"`
	AutoJoin          string       `json:"autoJoin"`
	Paused            bool         `json:"paused"`       // praca wstrzymana zdalnie // ask | auto | off – samoczynne dołączanie po starcie / połączeniu z Wi‑Fi
	KeepScreenOn      bool         `json:"keepScreenOn"` // keep the system awake while the app runs (the screen may turn off)
	RAGEnabled        bool         `json:"ragEnabled"`
	RAGPrivate        bool         `json:"ragPrivate"` // private mode: new conversations are not saved in the swarm memory
	LoRAEnabled       bool         `json:"loraEnabled"`
	LoRAModel         string       `json:"loraModel,omitempty"`
	LoRATrainer       string       `json:"loraTrainer,omitempty"` // no longer used (kept so old configs load)
	LoRAAdapter       string       `json:"loraAdapter,omitempty"` // LoRA adapter (.gguf) loaded with the model named in LoRAModel
	WebSearchEnabled  bool         `json:"webSearchEnabled"`
	WebSearchProvider string       `json:"webSearchProvider,omitempty"`
	SearXURL          string       `json:"searxUrl,omitempty"` // SearXNG address for web search
	Dirs              Dirs         `json:"dirs"`
	Limits            Limits       `json:"limits"`
	Llama             LlamaConfig  `json:"llama"`
	Externals         []External   `json:"externals"`
	Tools             []Tool       `json:"tools"`
	Bench             *BenchResult `json:"bench,omitempty"`
	Web               WebConfig    `json:"web"`

	path string
	mu   *sync.Mutex
}

func defaultDataDir() string {
	if d := os.Getenv("SWARM_DATA"); d != "" {
		return d
	}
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
	b, err := os.ReadFile(p)
	if err == nil {
		if err := json.Unmarshal(b, c); err != nil {
			return nil, err
		}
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
	b, _ := json.MarshalIndent(c, "", "  ")
	tmp := c.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, c.path)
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
}
