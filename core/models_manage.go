package main

// Usuwanie modeli: z jednego urządzenia albo z całego roju.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// handleLocalModelDelete – /api/local/models/delete {name}: usuwa pliki modelu z tego urządzenia.
func (a *App) handleLocalModelDelete(w http.ResponseWriter, r *http.Request) {
	var q struct{ Name string }
	if err := readJSON(r, &q); err != nil || q.Name == "" {
		httpErr(w, 400, "podaj nazwę modelu")
		return
	}
	n, err := a.deleteLocalModel(q.Name)
	if err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true, "freed": n})
}

func (a *App) deleteLocalModel(name string) (int64, error) {
	cfg := a.cfg.Snapshot()
	base := filepath.Clean(cfg.Dirs.Models)
	mf, ok := a.ag.localModelFile(name)
	if !ok {
		return 0, fmt.Errorf("na tym urządzeniu nie ma modelu „%s”", name)
	}
	if a.ag.be.Loaded() == name {
		a.ag.be.Stop() // model w pamięci – najpierw zwalniamy
	}
	var freed int64
	inside := func(p string) bool {
		p = filepath.Clean(p)
		return strings.HasPrefix(p, base+string(os.PathSeparator))
	}
	if mf.Kind == "dir" {
		p := filepath.Join(base, name)
		if !inside(p) {
			return 0, fmt.Errorf("zła ścieżka")
		}
		freed = mf.Size
		if err := os.RemoveAll(p); err != nil {
			return 0, err
		}
	} else {
		for _, part := range mf.Files {
			p := filepath.Join(base, filepath.FromSlash(part.Rel))
			if !inside(p) {
				continue
			}
			if err := os.Remove(p); err == nil {
				freed += part.Size
				removeEmptyParents(filepath.Dir(p), base)
			}
		}
	}
	a.ag.be.Rescan()
	logf("Usunięto model %s (%s)", name, fmtBytes(freed))
	return freed, nil
}

// handleModelDelete – /api/models/delete {name, node} (koordynator): node="" → ze wszystkich urządzeń.
func (a *App) handleModelDelete(w http.ResponseWriter, r *http.Request) {
	var q struct{ Name, Node string }
	if err := readJSON(r, &q); err != nil || q.Name == "" {
		httpErr(w, 400, "podaj nazwę modelu")
		return
	}
	who := r.Header.Get("X-Swarm-User")
	var targets []string
	if q.Node != "" {
		targets = []string{q.Node}
	} else {
		for id, rep := range a.cl.Reports() {
			if time.Since(rep.ReceivedAt) > 20*time.Second {
				continue
			}
			for _, mf := range rep.ModelFiles {
				if mf.Name == q.Name {
					targets = append(targets, id)
				}
			}
		}
		// rój nie ma go już odtwarzać ani pobierać
		a.cl.Apply(func(st *State) {
			delete(st.Settings.ModelReplicas, q.Name)
			delete(st.Settings.ModelSources, q.Name)
			if st.Settings.EmergencyModel.Name == q.Name {
				st.Settings.EmergencyModel.Enabled = false
			}
			if st.Settings.ModelCluster.Model == q.Name {
				st.Settings.ModelCluster.Enabled = false
			}
			st.SettingsAt = time.Now()
		})
	}
	var done, failed []string
	var freed int64
	for _, id := range targets {
		var res struct{ Freed int64 }
		var err error
		if id == a.self.ID {
			res.Freed, err = a.deleteLocalModel(q.Name)
		} else {
			err = a.callNode(id, "POST", "/api/local/models/delete", map[string]any{"name": q.Name}, &res)
		}
		var name string
		a.cl.View(func(s *State) { name = s.nodeName(id) })
		if err != nil {
			failed = append(failed, name+": "+err.Error())
		} else {
			done = append(done, name)
			freed += res.Freed
		}
	}
	a.cl.Apply(func(st *State) {
		where := "ze wszystkich urządzeń"
		if q.Node != "" {
			where = "z " + st.nodeName(q.Node)
		}
		st.addEvent("info", fmt.Sprintf("Usunięto model „%s” %s (%s zwolnione) – %s", q.Name, where, fmtBytes(freed), who))
	})
	writeJSON(w, 200, map[string]any{"ok": len(failed) == 0, "done": done, "failed": failed, "freed": freed})
}

// callNode – wywołanie API innego urządzenia w imieniu roju (klucz roju; przez TLS, gdy włączone).
func (a *App) callNode(id, method, path string, body, out any) error {
	var addr string
	a.cl.View(func(s *State) {
		if n := s.Nodes[id]; n != nil {
			addr = n.HTTP
		}
	})
	if addr == "" {
		return fmt.Errorf("nieznane urządzenie")
	}
	req, _ := http.NewRequest(method, "http://"+addr+path, jsonBody(body))
	req.Header.Set("Authorization", "Bearer "+a.cfg.Snapshot().ClusterKey)
	req.Header.Set("X-Swarm-Node", "1")
	req.Header.Set("X-Swarm-User", "rój")
	req.Header.Set("X-Swarm-Role", "admin")
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 2000))
		return fmt.Errorf("%s", errMessage(b, resp.Status))
	}
	if out != nil {
		return jsonDecode(resp.Body, out)
	}
	return nil
}

func fmtBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.0f MB", float64(n)/(1<<20))
	}
	return fmt.Sprintf("%d B", n)
}

func errMessage(b []byte, def string) string {
	var e struct {
		Error struct{ Message string }
	}
	if json.Unmarshal(b, &e) == nil && e.Error.Message != "" {
		return e.Error.Message
	}
	return def
}

func jsonDecode(r io.Reader, out any) error { return json.NewDecoder(r).Decode(out) }
