package main

import (
	"encoding/json"
	"sort"
	"time"
)

// ===== Stan replikowany na wszystkie urządzenia =====

type NodeInfo struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	HTTP     string    `json:"http"` // ip:port
	Platform string    `json:"platform"`
	Arch     string    `json:"arch"`
	Joined   time.Time `json:"joined"`
	MAC      string    `json:"mac,omitempty"` // do wybudzania (Wake-on-LAN)
}

type Job struct {
	Lease    string   `json:"lease,omitempty"`    // Uniquely identifies this assignment, even on the same host.
	RPCNodes []string `json:"rpcNodes,omitempty"` // Node IDs aligned with RPC endpoints.

	Warmup   bool              `json:"warmup,omitempty"` // one-shot model preload, never retry after loss of the device
	ID       string            `json:"id"`
	Kind     string            `json:"kind"` // chat | tool
	Title    string            `json:"title"`
	Model    string            `json:"model"`    // żądany model ("auto" = dowolny najlepszy)
	RunModel string            `json:"runModel"` // faktycznie użyty
	Request  json.RawMessage   `json:"request,omitempty"`
	Tool     string            `json:"tool,omitempty"`
	Params   map[string]string `json:"params,omitempty"`
	Status   string            `json:"status"`       // queued | running | paused | done | failed | cancelled
	By       string            `json:"by,omitempty"` // konto, które utworzyło zadanie (limit i audyt)
	Node     string            `json:"node"`
	RPC      []string          `json:"rpc,omitempty"`     // węzły RAM przy dzieleniu modelu
	Split    []float64         `json:"split,omitempty"`   // proporcje podziału (--tensor-split)
	Strict   bool              `json:"strict,omitempty"`  // tylko pełny model – bez schodzenia w dół
	WaitSec  int               `json:"waitSec,omitempty"` // własny czas czekania (0 = z ustawień)
	Partial  string            `json:"partial,omitempty"`
	Thinking string            `json:"thinking,omitempty"` // „myślenie” modelu (reasoning_content)
	Result   string            `json:"result,omitempty"`
	Finish   string            `json:"finish,omitempty"`
	Ctx      int               `json:"ctx,omitempty"`    // kontekst modelu, który odpowiadał (tokeny)
	Tokens   int               `json:"tokens,omitempty"` // rozmowa razem z odpowiedzią (tokeny)
	Speed    *genSpeed         `json:"speed,omitempty"`  // generation speed of the answer (tok/s)
	Error    string            `json:"error,omitempty"`
	Log      string            `json:"log,omitempty"`
	Progress float64           `json:"progress"`
	Note     string            `json:"note,omitempty"`
	Attempts int               `json:"attempts"`
	Origin   string            `json:"origin"`           // urządzenie, z którego zlecono
	SaveTo   string            `json:"saveTo,omitempty"` // "" = wg ustawień klastra; worker|origin|<nodeID>
	Files    []string          `json:"files,omitempty"`
	History  []string          `json:"history,omitempty"` // na których urządzeniach liczono
	Created  time.Time         `json:"created"`
	Started  time.Time         `json:"started"`
	Updated  time.Time         `json:"updated"`
	Finished time.Time         `json:"finished"`
}

type FileEntry struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Job      string            `json:"job,omitempty"`
	Kind     string            `json:"kind"` // output | upload | download
	Size     int64             `json:"size"`
	Replicas []string          `json:"replicas"`
	Paths    map[string]string `json:"paths"`
	Targets  []string          `json:"targets"` // gdzie ma trafić kopia
	Created  time.Time         `json:"created"`
	Found    bool              `json:"found,omitempty"` // odnaleziony na dysku (nie był w spisie)
}

type Event struct {
	T     time.Time `json:"t"`
	Level string    `json:"level"` // info | warn | error | ok
	Text  string    `json:"text"`
}

type Settings struct {
	Timings           timings             `json:"timings,omitempty"`
	Compute           ComputePolicy       `json:"compute"`
	ClusterName       string              `json:"clusterName"`
	DefaultModel      string              `json:"defaultModel"`
	Fallbacks         map[string][]string `json:"fallbacks"`    // model → zapasowe
	OutputPolicy      string              `json:"outputPolicy"` // worker | origin | node
	OutputNode        string              `json:"outputNode"`
	MaxVoters         int                 `json:"maxVoters"`
	EmergencyTakeover bool                `json:"emergencyTakeover"`
	AllowSharding     bool                `json:"allowSharding"`
	KeepJobs          int                 `json:"keepJobs"`
	APIKeys           []APIKey            `json:"apiKeys"`
	ModelCluster      ModelCluster        `json:"modelCluster"`    // jeden duży model na wielu urządzeniach
	DegradeWaitSec    int                 `json:"degradeWaitSec"`  // ile czekać na mocniejsze urządzenia przed mniejszym modelem
	ModelCopies       int                 `json:"modelCopies"`     // ile kopii pliku modelu klastra trzymać
	ModelReplicas     map[string]int      `json:"modelReplicas"`   // dodatkowe modele do kopiowania (nazwa → liczba kopii)
	ModelSources      map[string]string   `json:"modelSources"`    // skąd pobrano model (dociąganie z internetu)
	EmergencyModel    EmergencyModel      `json:"emergencyModel"`  // mały model na każdym urządzeniu
	OrphanFiles       string              `json:"orphanFiles"`     // adopt | delete | keep – pliki, o których rój nie wie
	WakeAutoApprove   []string            `json:"wakeAutoApprove"` // urządzenia dołączające bez pytania
	Transport         string              `json:"transport"`       // tls | plain – szyfrowanie między urządzeniami
	TransportRPC      string              `json:"transportRpc"`    // tls | plain – dzielenie modelu (llama.cpp RPC)
	LocalAccess       string              `json:"localAccess"`     // "" = panel na urządzeniu bez logowania | login
	UpdateChannel     string              `json:"updateChannel"`   // beta | stable
	HFToken           string              `json:"hfToken"`         // token Hugging Face (modele z akceptacją licencji)
	UpdateAuto        string              `json:"updateAuto"`      // notify | ask | install
	UpdateSilent      map[string]bool     `json:"updateSilent"`    // urządzenie → koordynator aktualizuje je bez pytania
	UpdateRestart     string              `json:"updateRestart"`   // drain (najpierw dokończ zadania) | now
	UpdateDrainMin    int                 `json:"updateDrainMin"`  // ile najwyżej czekać na zadania (min)
	UpdateModels      string              `json:"updateModels"`    // keep (model zostaje w pamięci) | reload
	ModelPurposes     map[string][]string `json:"modelPurposes"`   // model → chat/code/vision/embedding (ręcznie)
	APIOpenLAN        bool                `json:"apiOpenLan"`      // API AI bez klucza z sieci domowej
	OllamaPort        int                 `json:"ollamaPort"`      // 0 = wyłączone; np. 11434
	UpdateKey         string              `json:"updateKey"`       // zaufany klucz publiczny aktualizacji (ed25519 base64); pusty = stała wbudowana
	SignActions       string              `json:"signActions"`     // "" / off | audit | enforce – podpisywanie działań użytkowników (JSON)
	Routines          []Routine           `json:"routines"`
}

// APIKey – osobny klucz dla zewnętrznej aplikacji (można go odwołać).
type APIKey struct {
	Name    string    `json:"name"`
	Key     string    `json:"key"`
	Created time.Time `json:"created"`
	Strict  bool      `json:"strict"`  // ta aplikacja zawsze chce pełny model
	WaitSec int       `json:"waitSec"` // własny czas czekania na mocniejsze urządzenia
}

type State struct {
	Schema       int                   `json:"schema,omitempty"` // wersja formatu state.json (migracje) – patrz migrate.go
	Version      uint64                `json:"version"`
	Term         uint64                `json:"term"`
	Leader       string                `json:"leader"`
	Nodes        map[string]*NodeInfo  `json:"nodes"`
	Voters       []string              `json:"voters"`
	Jobs         map[string]*Job       `json:"jobs"`
	Files        map[string]*FileEntry `json:"files"`
	Events       []Event               `json:"events"`
	Settings     Settings              `json:"settings"`
	RoutineRun   map[string]time.Time  `json:"routineRun"`
	Deleted      map[string]Tomb       `json:"deleted"`      // ślady usunięć (scalanie rojów, kasowanie plików z dysków)
	SettingsAt   time.Time             `json:"settingsAt"`   // kiedy ostatnio zmieniono ustawienia
	WakeRequests map[string]*WakeReq   `json:"wakeRequests"` // urządzenia proszące o zgodę na dołączenie
	Users        map[string]*User      `json:"users"`        // konta (nazwa małymi literami → konto)
	Update       UpdateInfo            `json:"update"`
	UpdateRun    UpdateRun             `json:"updateRun"`
	Sessions     map[string]*Session   `json:"sessions"` // skrót tokenu → sesja
	RAG          map[string]*RAGEntry  `json:"rag,omitempty"`
	RAGDeleted   map[string]time.Time  `json:"ragDeleted,omitempty"` // deleted memory entries (so merges do not bring them back)
}

func newState(name string) *State {
	s := &State{
		Nodes:      map[string]*NodeInfo{},
		Jobs:       map[string]*Job{},
		Files:      map[string]*FileEntry{},
		RAG:        map[string]*RAGEntry{},
		RAGDeleted: map[string]time.Time{},
		Settings: Settings{
			ClusterName:       name,
			DefaultModel:      "auto",
			Fallbacks:         map[string][]string{},
			OutputPolicy:      "origin",
			MaxVoters:         5,
			EmergencyTakeover: true,
			AllowSharding:     true,
			KeepJobs:          150,
		},
	}
	s.fix()
	return s
}

func (s *State) fix() {
	migrateState(s)
	if s.Nodes == nil {
		s.Nodes = map[string]*NodeInfo{}
	}
	if s.Jobs == nil {
		s.Jobs = map[string]*Job{}
	}
	if s.Files == nil {
		s.Files = map[string]*FileEntry{}
	}
	if s.RoutineRun == nil {
		s.RoutineRun = map[string]time.Time{}
	}
	if s.Users == nil {
		s.Users = map[string]*User{}
	}
	if s.Sessions == nil {
		s.Sessions = map[string]*Session{}
	}
	if s.Settings.UpdateChannel == "" {
		s.Settings.UpdateChannel = "beta"
	}
	if s.Settings.UpdateAuto == "" {
		s.Settings.UpdateAuto = "ask"
	}
	if s.Settings.UpdateRestart == "" {
		s.Settings.UpdateRestart = "drain"
	}
	if s.Settings.UpdateDrainMin <= 0 {
		s.Settings.UpdateDrainMin = 15
	}
	if s.Settings.UpdateModels == "" {
		s.Settings.UpdateModels = "keep"
	}
	if s.Settings.Transport == "" {
		s.Settings.Transport = "tls"
	}
	if s.Settings.TransportRPC == "" {
		s.Settings.TransportRPC = "tls"
	}
	if s.WakeRequests == nil {
		s.WakeRequests = map[string]*WakeReq{}
	}
	if s.Deleted == nil {
		s.Deleted = map[string]Tomb{}
	}
	if s.Settings.Fallbacks == nil {
		s.Settings.Fallbacks = map[string][]string{}
	}
	if s.Settings.DegradeWaitSec == 0 {
		s.Settings.DegradeWaitSec = 60
	}
	if s.Settings.ModelCopies == 0 {
		s.Settings.ModelCopies = 2
	}
	if s.Settings.ModelSources == nil {
		s.Settings.ModelSources = map[string]string{}
	}
	if s.Settings.EmergencyModel.Name == "" && s.Settings.EmergencyModel.URL == "" {
		s.Settings.EmergencyModel = EmergencyModel{Enabled: true, Name: "Qwen3-0.6B-Q8_0",
			URL: "https://huggingface.co/ggml-org/Qwen3-0.6B-GGUF/resolve/main/Qwen3-0.6B-Q8_0.gguf"}
	}
	if s.Settings.OrphanFiles == "" {
		s.Settings.OrphanFiles = "adopt"
	}
	if s.Settings.MaxVoters == 0 {
		s.Settings.MaxVoters = 5
	}
	if s.Settings.KeepJobs == 0 {
		s.Settings.KeepJobs = 150
	}
}

func (s *State) clone() *State {
	b, _ := json.Marshal(s)
	var c State
	json.Unmarshal(b, &c)
	c.fix()
	return &c
}

// newerThan – porównanie (term, wersja).
func (s *State) newerThan(o *State) bool {
	if o == nil {
		return true
	}
	if s.Term != o.Term {
		return s.Term > o.Term
	}
	return s.Version > o.Version
}

func (s *State) addEvent(level, text string) {
	logf("[zdarzenie%s] %s", map[string]string{"warn": " ⚠", "error": " ✖", "err": " ✖"}[level], text) // dziennik koordynatora
	s.Events = append(s.Events, Event{T: time.Now(), Level: level, Text: text})
	if len(s.Events) > 400 {
		s.Events = s.Events[len(s.Events)-400:]
	}
}

func (s *State) nodeName(id string) string {
	if n, ok := s.Nodes[id]; ok && n.Name != "" {
		return n.Name
	}
	if id == "" {
		return "—"
	}
	return id[:minInt(6, len(id))]
}

func (s *State) isVoter(id string) bool {
	for _, v := range s.Voters {
		if v == id {
			return true
		}
	}
	return false
}

// pruneJobs – usuwa najstarsze zakończone zadania (pliki zostają).
func (s *State) pruneJobs() {
	var done []*Job
	for _, j := range s.Jobs {
		if j.Status == "done" || j.Status == "failed" || j.Status == "cancelled" {
			done = append(done, j)
		}
	}
	if len(done) <= s.Settings.KeepJobs {
		return
	}
	sort.Slice(done, func(a, b int) bool { return done[a].Updated.Before(done[b].Updated) })
	for _, j := range done[:len(done)-s.Settings.KeepJobs] {
		s.delJob(j.ID)
	}
}
