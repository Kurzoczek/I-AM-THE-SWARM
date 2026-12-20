package main

// Restarting the app without interrupting loaded models.
//
// The engine (llama-server) and rpc-server run as separate processes logging to files. When the
// app restarts (update, restart from the panel) the core saves their PIDs in "procesy.json" and
// leaves them running. The new core checks that they are alive (the engine also that it answers)
// and adopts them: the loaded model stays in memory.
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
	T     time.Time `json:"t"`
	Keep  bool      `json:"keep"` // zapisane celowo przy ponownym uruchomieniu – przejmij
	Llama *procRec  `json:"llama,omitempty"`
	RPC   *procRec  `json:"rpc,omitempty"`
	// Native – services started by older app versions (the services feature was removed);
	// read only to close those leftover processes.
	Native []procRec `json:"native,omitempty"`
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
		pf.RPC = &procRec{PID: b.rpcProc.Pid, Bind: b.rpcBind, Port: b.rpcPort, Threads: b.rpcThreads, Exe: "rpc-server"}
	}
	b.mu.Unlock()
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
					name = "dawnej usługi " + r.ID
				}
				logf("Zamknięto osierocony proces %s (PID %d)", name, r.PID)
			}
		}
	}
	for i := range pf.Native {
		kill(&pf.Native[i], "")
	}
	if !keep {
		kill(pf.Llama, "llama-server")
		kill(pf.RPC, "rpc-server")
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
	b.rpcPort = r.Port
	b.rpcReady = false
	go b.watchRPCStart(p, r.Port)
	b.mu.Unlock()
	go watchAdopted(r.PID, make(chan struct{}), func() {
		b.mu.Lock()
		if b.rpcProc == p {
			b.rpcProc = nil
			b.stopRPCLocked()
			b.rpcIssue = "exit"
			b.rpcFailAt = time.Now()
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

// restartKeep – zakończ rdzeń z kodem code, zostawiając model w pamięci (wg ustawień).
func (a *App) restartKeep(code int, keepModels bool) {
	a.exiting.Store(true)
	pf := a.procSnapshot()
	pf.Keep = true
	b := a.ag.be
	if !keepModels {
		b.Stop()
		b.EnsureRPC(false)
		pf.Llama, pf.RPC = nil, nil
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
	procMu.Lock()
	os.Remove(procFilePath(a.dataDir))
	procMu.Unlock()
}

// updateRestartPolicy – co zrobić z modelami przy aktualizacji.
func (a *App) updateRestartPolicy() (drain bool, drainMin int, keepModels bool) {
	drain, drainMin, keepModels = true, 15, true
	a.cl.View(func(s *State) {
		st := s.Settings
		drain = st.UpdateRestart != "now"
		if st.UpdateDrainMin > 0 {
			drainMin = st.UpdateDrainMin
		}
		keepModels = st.UpdateModels != "reload"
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
