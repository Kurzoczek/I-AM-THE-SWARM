package main

import (
	"fmt"
	"sync/atomic"
	"time"
)

// All values on the wire and in the replicated state are integer milliseconds.
type timingSpec struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Group   string `json:"group"`
	Default int    `json:"default"`
	Min     int    `json:"min"`
	Max     int    `json:"max"`
}

var timingSpecs = []timingSpec{
	{"control", "Kontrola stanu koordynatora", "Rój", 100, 50, 250},
	{"heartbeat", "Sygnał koordynatora do roju", "Rój", 450, 200, 900},
	{"schedule", "Przydzielanie zadań", "Rój", 700, 200, 3000},
	{"report", "Raport urządzenia", "Rój", 1500, 500, 2000},
	{"adapt", "Ocena obciążenia i limitów urządzenia", "Rój", 5000, 1000, 15000},
	{"ping", "Pomiar opóźnień sieciowych", "Rój", 6000, 2000, 60000},
	{"pingTimeout", "Limit czasu pomiaru opóźnienia", "Rój", 2000, 250, 5000},
	{"panel", "Odświeżanie panelu", "Panel", 1500, 500, 30000},
	{"plan", "Ponowne sprawdzenie planu klastra w tle", "Panel", 3000, 1000, 60000},
	{"cache", "Pamięć podręczna ustawień urządzenia", "Panel", 30000, 1000, 300000},
	{"chat", "Przesyłanie fragmentów odpowiedzi czatu", "Zadania", 800, 200, 5000},
	{"tool", "Raport postępu narzędzia", "Zadania", 2000, 500, 30000},
	{"loading", "Postęp ładowania modelu", "Zadania", 10000, 1000, 20000},
	{"files", "Synchronizacja plików", "Pliki i modele", 3000, 1000, 60000},
	{"models", "Synchronizacja modeli", "Pliki i modele", 20000, 5000, 300000},
	{"importFirst", "Pierwsze sprawdzenie postępu importu", "Pliki i modele", 450, 100, 5000},
	{"importNext", "Kolejne sprawdzenia postępu importu", "Pliki i modele", 900, 250, 10000},
	{"scan", "Limit skanowania folderów modeli", "Pliki i modele", 45000, 5000, 600000},
	{"expiry", "Ważność wyników skanowania", "Pliki i modele", 1800000, 60000, 14400000},
	{"idle", "Zwolnienie nieużywanego modelu", "Pliki i modele", 600000, 60000, 86400000},
	{"retry", "Ponowienie startu RPC po błędzie", "RPC", 30000, 5000, 600000},
	{"missing", "Ponowienie przy braku programu lub błędnej ścieżce", "RPC", 300000, 60000, 3600000},
}

type timings map[string]int

var timingDefaults = func() timings {
	d := timings{}
	for _, s := range timingSpecs {
		d[s.Key] = s.Default
	}
	return d
}()

func (v timings) ms(key string) int {
	if n := v[key]; n > 0 {
		return n
	}
	return timingDefaults[key]
}
func (v timings) validate() error {
	for key := range v {
		if _, ok := timingDefaults[key]; !ok {
			return fmt.Errorf("Nieznany parametr czasu")
		}
	}
	for _, s := range timingSpecs {
		if n, ok := v[s.Key]; ok && (n < s.Min || n > s.Max) {
			return fmt.Errorf("%s – zakres %d–%d ms", s.Label, s.Min, s.Max)
		}
	}
	if v.ms("control")*2 > v.ms("heartbeat") {
		return fmt.Errorf("Sygnał koordynatora wymaga co najmniej dwóch cykli kontroli")
	}
	if v.ms("pingTimeout") >= v.ms("ping") {
		return fmt.Errorf("Limit pomiaru musi być krótszy niż odstęp między pomiarami")
	}
	if v.ms("retry") > v.ms("missing") {
		return fmt.Errorf("Przy braku programu odczekaj co najmniej tyle, co po innym błędzie RPC")
	}
	return nil
}

// One core process runs one swarm. Publish an immutable snapshot when the
// coordinator changes settings or a follower installs replicated state.
var currentTimings atomic.Pointer[timings]

func publishTimings(v timings) {
	prev := currentTimings.Load()
	if prev != nil && len(v) == len(*prev) {
		equal := true
		for k, n := range v {
			if (*prev)[k] != n {
				equal = false
				break
			}
		}
		if equal {
			return
		}
	}
	if v.validate() != nil {
		v = nil
	}
	copy := timings{}
	for k, n := range v {
		copy[k] = n
	}
	currentTimings.Store(&copy)
}
func interval(key string) time.Duration {
	var v timings
	if p := currentTimings.Load(); p != nil {
		v = *p
	}
	return time.Duration(v.ms(key)) * time.Millisecond
}
