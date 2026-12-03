package main

// Sprzątanie dysków:
//  1. plik usunięty w panelu (albo duplikat wyniku po scaleniu rojów) znika z dysku każdego
//     urządzenia, które miało kopię – także z tego, które wróci po tygodniu offline;
//  2. pliki w folderze „Wyniki”, o których rój nie wie (osierocone: np. powstały tuż przed
//     zanikiem prądu), zależnie od ustawienia: pojawiają się w panelu jako „odnalezione”,
//     są usuwane, albo zostają bez zmian.

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (a *Agent) cleanFiles() {
	cfg := a.cfg.Snapshot()
	if !cfg.SetupDone {
		return
	}
	type tomb struct{ id, path string }
	var dead []tomb
	known := map[string]bool{} // ścieżki znane rojowi na tym urządzeniu
	running := []string{}      // znaczniki folderów zadań w toku
	policy := "adopt"
	a.cl.View(func(s *State) {
		policy = s.Settings.OrphanFiles
		for id, t := range s.Deleted {
			if p := t.Paths[a.self.ID]; t.Kind == "file" && p != "" {
				dead = append(dead, tomb{id, p})
				known[filepath.Clean(p)] = true
			}
		}
		for _, f := range s.Files {
			if p := f.Paths[a.self.ID]; p != "" {
				known[filepath.Clean(p)] = true
			}
		}
		for _, j := range s.Jobs {
			if j.Status == "running" || j.Status == "queued" || j.Status == "paused" {
				if len(j.ID) >= 6 {
					running = append(running, "_"+j.ID[:6])
				}
			}
		}
	})
	// 1) skasowane pliki
	for _, t := range dead {
		if !insideDataDirs(cfg, t.path) {
			continue
		}
		if err := os.Remove(t.path); err == nil {
			logf("Usunięto z dysku: %s", t.path)
			removeEmptyParents(filepath.Dir(t.path), cfg.Dirs.Outputs, cfg.Dirs.Downloads)
		}
	}
	// 2) osierocone pliki (co 30 min)
	a.mu.Lock()
	due := time.Since(a.lastOrphanScan) > 30*time.Minute
	if due {
		a.lastOrphanScan = time.Now()
	}
	a.mu.Unlock()
	if !due || policy == "keep" {
		return
	}
	filepath.Walk(cfg.Dirs.Outputs, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			for _, m := range running {
				if strings.HasSuffix(info.Name(), m) {
					return filepath.SkipDir // zadanie jeszcze trwa
				}
			}
			return nil
		}
		if strings.HasPrefix(info.Name(), ".") || strings.HasSuffix(info.Name(), ".part") ||
			time.Since(info.ModTime()) < 15*time.Minute || known[filepath.Clean(p)] {
			return nil
		}
		if policy == "delete" {
			if os.Remove(p) == nil {
				logf("Usunięto osierocony plik: %s", p)
				removeEmptyParents(filepath.Dir(p), cfg.Dirs.Outputs)
			}
			return nil
		}
		a.cl.forwardJSON("/internal/file-adopt", map[string]any{"node": a.self.ID, "path": p, "name": info.Name(), "size": info.Size()}, nil)
		return nil
	})
}

func insideDataDirs(cfg Config, p string) bool {
	p = filepath.Clean(p)
	for _, d := range []string{cfg.Dirs.Outputs, cfg.Dirs.Downloads, cfg.Dirs.Cache} {
		if d != "" && strings.HasPrefix(p, filepath.Clean(d)+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}

func removeEmptyParents(dir string, roots ...string) {
	for i := 0; i < 4; i++ {
		for _, r := range roots {
			if filepath.Clean(dir) == filepath.Clean(r) {
				return
			}
		}
		if os.Remove(dir) != nil { // usuwa tylko pusty folder
			return
		}
		dir = filepath.Dir(dir)
	}
}

// handleFileAdopt – koordynator: osierocony plik z urządzenia staje się widoczny w panelu.
func (a *App) handleFileAdopt(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Node, Path, Name string
		Size             int64
	}
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	a.cl.Apply(func(st *State) {
		for _, f := range st.Files {
			if f.Paths[q.Node] == q.Path {
				return
			}
		}
		for _, t := range st.Deleted {
			if t.Paths[q.Node] == q.Path {
				return
			}
		}
		id := newID()
		st.Files[id] = &FileEntry{ID: id, Name: q.Name, Kind: "output", Size: q.Size, Found: true,
			Replicas: []string{q.Node}, Paths: map[string]string{q.Node: q.Path}, Created: time.Now()}
		st.addEvent("info", "Odnaleziono plik „"+q.Name+"” na "+st.nodeName(q.Node)+" (nie był w spisie – np. po zaniku prądu)")
	})
	writeJSON(w, 200, map[string]any{"ok": true})
}
