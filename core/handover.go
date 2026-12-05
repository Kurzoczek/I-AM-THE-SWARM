package main

// Ponowne uruchomienie aplikacji bez przerywania modeli i usług.
//
// Silnik (llama-server), rpc-server i usługi natywne działają jako osobne procesy z dziennikiem
// w pliku. Przy ponownym uruchomieniu aplikacji (aktualizacja, restart z panelu) rdzeń zapisuje
// ich numery w pliku „procesy.json” i ich nie zamyka. Nowy rdzeń sprawdza, czy procesy żyją
// (silnik – także czy odpowiada), i przejmuje je: załadowany model zostaje w pamięci, usługi
// działają bez przerwy. Kontenery (Podman/Docker) i tak działają niezależnie od aplikacji.
//
// Przed aktualizacją urządzenie może najpierw dokończyć bieżące zadania (nie bierze nowych).

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type procRec struct {
	PID     int    `json:"pid"`
	Port    int    `json:"port,omitempty"`
	Model   string `json:"model,omitempty"`
	Key     string `json:"key,omitempty"`
	Threads int    `json:"threads,omitempty"`
	Ctx     int    `json:"ctx,omitempty"`
	Bind    string `json:"bind,omitempty"`
	ID      string `json:"id,omitempty"`
	Sig     string `json:"sig,omitempty"`
	Exe     string `json:"exe,omitempty"` // nazwa programu – żeby nie zamknąć obcego procesu o tym samym PID
}

type procFile struct {
	T        time.Time `json:"t"`
	Keep     bool      `json:"keep"`     // zapisane celowo przy ponownym uruchomieniu – przejmij
	Services string    `json:"services"` // keep | restart (po aktualizacji)
	Llama    *procRec  `json:"llama,omitempty"`
	RPC      *procRec  `json:"rpc,omitempty"`
	Native   []procRec `json:"native,omitempty"`
}

var procMu sync.Mutex

// adoptedAt – kiedy przejęliśmy procesy po ponownym uruchomieniu (instalator paczki może zaraz
// jeszcze raz uruchomić usługę ponownie – wtedy też nie przerywamy modeli).
var adoptedAt atomic.Int64

func recentlyAdopted() bool {
	t := adoptedAt.Load()
	return t > 0 && time.Since(time.Unix(t, 0)) < 2*time.Minute
}

func procFilePath(dataDir string) string { return filepath.Join(dataDir, "procesy.json") }

// snapshot – procesy uruchomione przez to urządzenie.
func (a *App) procSnapshot() procFile {
	pf := procFile{T: time.Now()}
	b := a.ag.be
	b.mu.Lock()
	if b.proc != nil && b.ready {
		pf.Llama = &procRec{PID: b.proc.Pid, Port: b.port, Model: b.model, Key: b.rpcKey, Threads: b.threads, Ctx: b.ctx, Exe: "llama-server"}
	}
	if b.rpcProc != nil {
		pf.RPC = &procRec{PID: b.rpcProc.Pid, Bind: b.rpcBind, Port: a.cfg.Snapshot().Llama.RPCPort, Threads: b.rpcThreads, Exe: "rpc-server"}
	}
	b.mu.Unlock()
	s := a.ag.svc
	s.mu.Lock()
	for id, n := range s.native {
		if n.proc != nil {
			pf.Native = append(pf.Native, procRec{PID: n.proc.Pid, ID: id, Sig: n.sig})
		}
	}
	s.mu.Unlock()
	return pf
}

func (a *App) writeProcs(pf procFile) {
	procMu.Lock()
	defer procMu.Unlock()
	b, _ := json.MarshalIndent(pf, "", " ")
	tmp := procFilePath(a.dataDir) + ".tmp"
	if os.WriteFile(tmp, b, 0o600) == nil {
		os.Rename(tmp, procFilePath(a.dataDir))
	}
}

// procWatch – co 30 s spis procesów (gdyby aplikacja zakończyła się awaryjnie, następne
// uruchomienie zamknie osierocone silniki zamiast zostawiać je w pamięci).
func (a *App) procWatch() {
	for range time.Tick(30 * time.Second) {
		if a.exiting.Load() {
			return
		}
		a.writeProcs(a.procSnapshot())
	}
}

// adoptProcs – przy starcie: przejmij procesy z poprzedniego uruchomienia albo zamknij osierocone.
func (a *App) adoptProcs() {
	procMu.Lock()
	raw, err := os.ReadFile(procFilePath(a.dataDir))
	os.Remove(procFilePath(a.dataDir))
	procMu.Unlock()
	if err != nil {
		return
	}
	var pf procFile
	if json.Unmarshal(raw, &pf) != nil {
		return
	}
	keep := pf.Keep && time.Since(pf.T) < 20*time.Minute
	if keep {
		adoptedAt.Store(time.Now().Unix())
	}
	kill := func(r *procRec, exe string) {
		if r != nil && r.PID > 0 && processAlive(r.PID) && procIs(r.PID, exe) {
			if p, err := os.FindProcess(r.PID); err == nil {
				p.Kill()
				name := exe
				if name == "" {
					name = "usługi " + r.ID
				}
				logf("Zamknięto osierocony proces %s (PID %d)", name, r.PID)
			}
		}
	}
	if !keep {
		kill(pf.Llama, "llama-server")
		kill(pf.RPC, "rpc-server")
		for i := range pf.Native {
			kill(&pf.Native[i], "")
		}
		return
	}
	if pf.Llama != nil {
		if a.ag.be.adopt(*pf.Llama) {
			logf("Model %s działa dalej – przejęto silnik po ponownym uruchomieniu (PID %d)", pf.Llama.Model, pf.Llama.PID)
		} else {
			kill(pf.Llama, "llama-server")
		}
	}
	if pf.RPC != nil && !a.ag.be.adoptRPC(*pf.RPC) {
		kill(pf.RPC, "rpc-server")
	}
	s := a.ag.svc
	s.mu.Lock()
	for _, r := range pf.Native {
		if pf.Services == "restart" {
			rr := r
			s.mu.Unlock()
			kill(&rr, "")
			s.mu.Lock()
			continue
		}
		s.adopted[r.ID] = r
	}
	s.restartContainers = pf.Services == "restart"
	s.mu.Unlock()
}

// adopt – przejęcie działającego llama-server.
func (b *Backend) adopt(r procRec) bool {
	if r.PID <= 0 || !processAlive(r.PID) || !procIs(r.PID, "llama-server") {
		return false
	}
	c := http.Client{Timeout: 3 * time.Second}
	resp, err := c.Get(fmt.Sprintf("http://127.0.0.1:%d/health", r.Port))
	if err != nil {
		return false
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		return false
	}
	p, err := os.FindProcess(r.PID)
	if err != nil {
		return false
	}
	exited := make(chan struct{})
	b.mu.Lock()
	b.proc, b.exited, b.port, b.model, b.rpcKey, b.threads, b.ready, b.lastUse = p, exited, r.Port, r.Model, r.Key, r.Threads, true, time.Now()
	b.ctx = r.Ctx
	b.logPath = filepath.Join(b.cfg.Snapshot().Dirs.Cache, "llama-server.log")
	b.mu.Unlock()
	go watchAdopted(r.PID, exited, func() {
		b.mu.Lock()
		if b.proc == p {
			b.proc, b.ready = nil, false
		}
		b.mu.Unlock()
	})
	return true
}

func (b *Backend) adoptRPC(r procRec) bool {
	if r.PID <= 0 || !processAlive(r.PID) || !procIs(r.PID, "rpc-server") {
		return false
	}
	p, err := os.FindProcess(r.PID)
	if err != nil {
		return false
	}
	b.mu.Lock()
	b.rpcProc, b.rpcBind, b.rpcThreads = p, r.Bind, r.Threads
	b.mu.Unlock()
	go watchAdopted(r.PID, make(chan struct{}), func() {
		b.mu.Lock()
		if b.rpcProc == p {
			b.rpcProc = nil
		}
		b.mu.Unlock()
	})
	logf("rpc-server działa dalej (przejęty po ponownym uruchomieniu)")
	return true
}

func watchAdopted(pid int, exited chan struct{}, gone func()) {
	for processAlive(pid) {
		time.Sleep(2 * time.Second)
	}
	close(exited)
	gone()
}

// ---------- ponowne uruchomienie / aktualizacja ----------

// restartKeep – zakończ rdzeń z kodem code, zostawiając modele i usługi (wg ustawień).
func (a *App) restartKeep(code int, keepModels bool, services string) {
	a.exiting.Store(true)
	pf := a.procSnapshot()
	pf.Keep, pf.Services = true, services
	b := a.ag.be
	if !keepModels {
		b.Stop()
		b.EnsureRPC(false)
		pf.Llama, pf.RPC = nil, nil
	}
	if services == "restart" {
		a.ag.svc.stopNative()
		pf.Native = nil
	}
	a.writeProcs(pf)
	ensureRPCTunnelServer(false, 0)
	markCleanExit()
	os.Exit(code)
}

// shutdownAll – pełne zamknięcie (zakończenie aplikacji, odłączenie od roju).
func (a *App) shutdownAll() {
	a.exiting.Store(true)
	a.shutdown()
	a.ag.svc.stopNative()
	procMu.Lock()
	os.Remove(procFilePath(a.dataDir))
	procMu.Unlock()
}

func (s *ServiceRunner) stopNative() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, n := range s.native {
		close(n.stop)
		if n.proc != nil {
			n.proc.Kill()
		}
		delete(s.native, id)
	}
}

// RestartAll – ponowne uruchomienie usług tego urządzenia (natywnych i kontenerów).
func (s *ServiceRunner) RestartAll() int {
	s.mu.Lock()
	engine := s.engine
	n := 0
	for _, x := range s.native {
		if x.proc != nil {
			x.proc.Kill() // pętla usługi uruchomi ją od nowa
			n++
		}
	}
	s.mu.Unlock()
	if engine != "" {
		if out, err := runTool(30*time.Second, engine, "ps", "--filter", "name=swarm-", "--format", "{{.Names}}"); err == nil {
			for _, name := range strings.Fields(out) {
				runTool(2*time.Minute, engine, "restart", name)
				n++
			}
		}
	}
	return n
}

// updateRestartPolicy – co zrobić z modelami i usługami przy aktualizacji.
func (a *App) updateRestartPolicy() (drain bool, drainMin int, keepModels bool, services string) {
	drain, drainMin, keepModels, services = true, 15, true, "keep"
	a.cl.View(func(s *State) {
		st := s.Settings
		drain = st.UpdateRestart != "now"
		if st.UpdateDrainMin > 0 {
			drainMin = st.UpdateDrainMin
		}
		keepModels = st.UpdateModels != "reload"
		if st.UpdateServices == "restart" {
			services = "restart"
		}
	})
	return
}

// drainForUpdate – nie bierz nowych zadań i poczekaj na zakończenie bieżących (najwyżej maxMin minut).
func (a *App) drainForUpdate(maxMin int, progress func(string)) {
	a.ag.draining.Store(true)
	deadline := time.Now().Add(time.Duration(maxMin) * time.Minute)
	for time.Now().Before(deadline) {
		a.ag.mu.Lock()
		n := len(a.ag.active)
		a.ag.mu.Unlock()
		if n == 0 {
			return
		}
		if progress != nil {
			progress(fmt.Sprintf("czeka na zakończenie %d zadań", n))
		}
		time.Sleep(3 * time.Second)
	}
	logf("Aktualizacja: minął czas oczekiwania na zadania – dokończy je inne urządzenie")
}

// exeReplaced – Linux: plik programu został podmieniony (np. instalacja paczki .deb).
func exeReplaced() bool {
	l, err := os.Readlink("/proc/self/exe")
	return err == nil && strings.HasSuffix(l, " (deleted)")
}
