package main

import (
	"testing"
	"time"
)

// Zadanie policzone po obu stronach awarii sieci: zostaje jeden wynik, plik duplikatu idzie do kasacji.
func TestMergeDuplicateAndTombs(t *testing.T) {
	now := time.Now()
	a, b := newState("t"), newState("t")
	job := func(status string, files []string, upd time.Time) *Job {
		return &Job{ID: "j1", Title: "x", Status: status, Files: files, Updated: upd}
	}
	a.Jobs["j1"] = job("done", []string{"fa"}, now)
	a.Files["fa"] = &FileEntry{ID: "fa", Name: "a.wav", Replicas: []string{"A"}, Paths: map[string]string{"A": "/out/a.wav"}}
	b.Jobs["j1"] = job("done", []string{"fb"}, now.Add(time.Second))
	b.Files["fb"] = &FileEntry{ID: "fb", Name: "b.wav", Replicas: []string{"C"}, Paths: map[string]string{"C": "/out/b.wav"}}
	// zadanie usunięte po stronie A nie może wrócić ze strony B
	b.Jobs["j2"] = &Job{ID: "j2", Status: "done", Updated: now.Add(-time.Hour)}
	a.Deleted["j2"] = Tomb{T: now, Kind: "job"}
	// zadanie tylko po stronie B
	b.Jobs["j3"] = &Job{ID: "j3", Status: "done", Updated: now}
	// zadanie w toku po A, gotowe po B – wygrywa gotowe
	a.Jobs["j4"] = &Job{ID: "j4", Status: "running", Updated: now.Add(time.Minute)}
	b.Jobs["j4"] = &Job{ID: "j4", Status: "done", Updated: now}

	ms := a.mergeFrom(b)
	if a.Jobs["j2"] != nil {
		t.Fatal("usunięte zadanie wróciło")
	}
	if a.Jobs["j3"] == nil || a.Jobs["j4"].Status != "done" {
		t.Fatal("brak zadania z drugiej strony albo zły status")
	}
	if a.Files["fb"] != nil || a.Deleted["fb"].Paths["C"] != "/out/b.wav" || a.Files["fa"] == nil || ms.Dups != 1 {
		t.Fatalf("duplikat nieobsłużony: %+v", ms)
	}
	// ponowne scalenie niczego nie zmienia
	if ms2 := a.mergeFrom(b); ms2.Jobs+ms2.Updated+ms2.Files+ms2.Dups != 0 {
		t.Fatalf("scalanie nie jest idempotentne: %+v", ms2)
	}
}

func TestGroupScore(t *testing.T) {
	big := GroupScore{N: 2, RAM: 1 << 30, ID: "A"}
	small := GroupScore{N: 1, RAM: 8 << 30, ID: "Z"}
	if !big.better(small) || small.better(big) {
		t.Fatal("więcej urządzeń powinno wygrać")
	}
}

func TestAssessTrust(t *testing.T) {
	good := assessTrust(trustInput{author: "bartowski", downloads: 250000, likes: 300, created: time.Now().AddDate(-1, 0, 0),
		files: []string{"m-Q4_K_M.gguf"}, license: "apache-2.0", haveSecurity: true, scanned: true})
	if good.Level != "trusted" {
		t.Fatalf("znany autor i popularny model: %+v", good)
	}
	bad := assessTrust(trustInput{author: "ktos", downloads: 3, created: time.Now(), files: []string{"model.bin"},
		haveSecurity: true, unsafe: []string{"model.bin"}})
	if bad.Level != "untrusted" {
		t.Fatalf("niebezpieczne pliki: %+v", bad)
	}
}
