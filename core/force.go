package main

// Tryb „Wymuś” z samoczynnym łagodzeniem: gdy system operacyjny siłowo zamknie proces roju
// (silnik modeli, rpc-server, narzędzie albo całą aplikację – np. przy braku pamięci), urządzenie
// przechodzi o krok niżej: wątki −1 i RAM −1 GB, aż do wartości trybu automatycznego. Krok jest
// zapisany na dysku (przetrwa ponowne uruchomienie) i zeruje się, gdy w panelu zmienisz tryb albo limity.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

type forceBackoff struct {
	Step   int       `json:"step"`
	Sig    string    `json:"sig"`              // ustawienia, których dotyczy krok
	Last   time.Time `json:"last,omitempty"`   // ostatnie siłowe zamknięcie
	Reason string    `json:"reason,omitempty"` // co zostało zamknięte
}

var (
	forceMu    sync.Mutex
	forceSt    forceBackoff
	forcePath  string
	forceEvent func(level, text string) // zdarzenie w panelu (ustawia aplikacja)
	forceMode  func() (bool, string)    // czy tryb Wymuś i podpis ustawień (ustawia aplikacja)
)

func forceSig(L Limits) string { return fmt.Sprintf("%d/%d", L.MaxThreads, L.MaxRAMPercent) }

func loadForce(dataDir string) {
	forceMu.Lock()
	defer forceMu.Unlock()
	forcePath = filepath.Join(dataDir, "wymuszanie.json")
	if b, err := os.ReadFile(forcePath); err == nil {
		json.Unmarshal(b, &forceSt)
	}
}

func saveForceLocked() {
	if forcePath == "" {
		return
	}
	b, _ := json.Marshal(forceSt)
	if os.WriteFile(forcePath+".tmp", b, 0o644) == nil {
		os.Rename(forcePath+".tmp", forcePath)
	}
}

// forceStep – bieżący krok łagodzenia dla tych ustawień (inne ustawienia albo tryb – od zera).
func forceStep(L Limits) int {
	forceMu.Lock()
	defer forceMu.Unlock()
	if L.Mode != "force" {
		if forceSt.Step != 0 || forceSt.Sig != "" {
			forceSt = forceBackoff{}
			saveForceLocked()
		}
		return 0
	}
	if forceSt.Sig != forceSig(L) {
		forceSt = forceBackoff{Sig: forceSig(L)}
		saveForceLocked()
	}
	return forceSt.Step
}

// forceAtFloor – czy wartości po łagodzeniu doszły już do trybu automatycznego (dalej nie ma po co schodzić).
var forceAtFloor bool

// forceKilled – system siłowo zamknął proces roju; w trybie Wymuś – krok niżej.
func forceKilled(what string) {
	if forceMode == nil {
		return
	}
	on, sig := forceMode()
	if !on {
		return
	}
	forceMu.Lock()
	if forceSt.Sig != sig {
		forceSt = forceBackoff{Sig: sig}
	}
	if forceAtFloor {
		forceMu.Unlock()
		logf("Tryb Wymuś: system zamknął %s – ustawienia są już na poziomie trybu automatycznego", what)
		return
	}
	forceSt.Step++
	forceSt.Last, forceSt.Reason = time.Now(), what
	step := forceSt.Step
	saveForceLocked()
	forceMu.Unlock()
	msg := fmt.Sprintf("Tryb Wymuś: system siłowo zamknął %s – lżejsze ustawienia (krok %d: wątki −%d, RAM −%d GB)", what, step, step, step)
	logf("%s", msg)
	if forceEvent != nil {
		forceEvent("warn", msg)
	}
}

func forceStatus() forceBackoff {
	forceMu.Lock()
	defer forceMu.Unlock()
	return forceSt
}

// ---------- czy poprzednie uruchomienie aplikacji zostało zabite ----------

type aliveMark struct {
	PID   int       `json:"pid"`
	T     time.Time `json:"t"`
	Clean bool      `json:"clean"`
}

var alivePath string

// startAliveMark – przy starcie: sprawdza, czy poprzednia aplikacja skończyła się nagle (bez zamknięcia,
// bez ponownego uruchomienia komputera, przed chwilą jeszcze działała), i zaczyna własny znacznik.
func startAliveMark(dataDir string) (killedBefore bool) {
	alivePath = filepath.Join(dataDir, "dziala.json")
	if runtime.GOOS == "windows" {
		// Windows nie zamyka procesów przy braku pamięci (odmawia przydziału), a aplikacja zatrzymuje rdzeń
		// siłowo – nagły koniec nie oznacza tu zamknięcia przez system; liczą się kody wyjścia silnika
		return false
	}
	var prev aliveMark
	if b, err := os.ReadFile(alivePath); err == nil && json.Unmarshal(b, &prev) == nil && !prev.Clean && !prev.T.IsZero() {
		age := time.Since(prev.T)
		up := systemUptime()
		rebooted := up > 0 && up < age
		killedBefore = age < 90*time.Second && !rebooted && !processAlive(prev.PID)
	}
	go func() {
		time.Sleep(5 * time.Second) // po starcie (np. zajęty port kończy aplikację wcześniej – to nie jest zamknięcie przez system)
		for {
			writeAlive(false)
			time.Sleep(15 * time.Second)
		}
	}()
	return killedBefore
}

func writeAlive(clean bool) {
	if alivePath == "" {
		return
	}
	b, _ := json.Marshal(aliveMark{PID: os.Getpid(), T: time.Now(), Clean: clean})
	os.WriteFile(alivePath, b, 0o644)
}

// markCleanExit – przed każdym zwykłym zakończeniem aplikacji (zamknięcie, restart, aktualizacja).
func markCleanExit() { writeAlive(true) }

// systemUptime – czas od uruchomienia systemu (0 – nieznany).
func systemUptime() time.Duration {
	b, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	f, err := strconv.ParseFloat(strings.Fields(string(b) + " 0")[0], 64)
	if err != nil {
		return 0
	}
	return time.Duration(f * float64(time.Second))
}
