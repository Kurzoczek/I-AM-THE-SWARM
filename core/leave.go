package main

// Odłączenie urządzenia od roju – z pytaniem, co dalej:
//   quit     – zakończ działanie aplikacji (przy następnym uruchomieniu: kreator),
//   continue – działaj dalej samodzielnie jako osobny, nowy rój (modele i ustawienia zostają).

import (
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"time"
)

func bootstrapMarker(dataDir string) string { return filepath.Join(dataDir, "bootstrap-new-swarm") }

func (a *App) handleLeave(w http.ResponseWriter, r *http.Request) {
	var q struct{ Then string }
	if err := readJSON(r, &q); err != nil || (q.Then != "quit" && q.Then != "continue") {
		httpErr(w, 400, "then: quit | continue")
		return
	}
	who := r.Header.Get("X-Swarm-User")
	logf("Odłączanie od roju (%s, potem: %s)", who, q.Then)

	// 1) koordynator najpierw przekazuje rolę innemu urządzeniu
	if a.cl.IsLeader() {
		reports := a.cl.Reports()
		type cand struct {
			id string
			sc float64
		}
		var cs []cand
		a.cl.View(func(s *State) {
			for id := range s.Nodes {
				if r := reports[id]; id != a.self.ID && r != nil && time.Since(r.ReceivedAt) < 20*time.Second {
					cs = append(cs, cand{id, r.Suitability})
				}
			}
		})
		sort.Slice(cs, func(i, j int) bool { return cs[i].sc > cs[j].sc })
		for _, c := range cs {
			a.cl.Apply(func(st *State) {
				if !st.isVoter(c.id) {
					st.Voters = append(st.Voters, c.id)
				}
			})
			time.Sleep(1200 * time.Millisecond)
			if a.cl.TransferTo(c.id) {
				break
			}
		}
		for i := 0; i < 20 && a.cl.IsLeader() && len(cs) > 0; i++ {
			time.Sleep(500 * time.Millisecond)
		}
	}
	// 2) nowy koordynator usuwa to urządzenie z roju (jeśli jesteśmy sami – nie ma kogo pytać)
	if !a.cl.IsLeader() {
		var leader string
		a.cl.View(func(s *State) {
			if n := s.Nodes[s.Leader]; n != nil {
				leader = n.HTTP
			}
		})
		if leader != "" {
			req, _ := http.NewRequest("DELETE", "http://"+leader+"/api/nodes/"+a.self.ID, nil)
			req.Header.Set("Authorization", "Bearer "+a.cfg.Snapshot().ClusterKey)
			req.Header.Set("X-Swarm-Node", "1")
			req.Header.Set("X-Swarm-User", firstNonEmpty(who, "urządzenie"))
			req.Header.Set("X-Swarm-Role", "operator")
			if resp, err := httpClient.Do(req); err == nil {
				resp.Body.Close()
			}
		}
	}
	writeJSON(w, 200, map[string]any{"ok": true, "then": q.Then})

	// 3) to urządzenie: nowy osobny rój albo koniec działania
	go func() {
		time.Sleep(800 * time.Millisecond)
		a.shutdownAll()
		os.Remove(filepath.Join(a.dataDir, "state.json"))
		os.Remove(filepath.Join(a.dataDir, "meta.json"))
		if q.Then == "continue" {
			name := a.cfg.Snapshot().Name
			a.cfg.Update(func(c *Config) {
				c.ClusterKey = newKey()
				c.ClusterName = "Rój " + name
				c.Seeds = nil
				c.SetupDone = true
			})
			os.WriteFile(bootstrapMarker(a.dataDir), []byte(time.Now().Format(time.RFC3339)), 0o644)
			os.WriteFile(skipGateMarker(a.dataDir), []byte("leave"), 0o644)
			logf("Odłączono – start jako osobny rój")
			markCleanExit()
			os.Exit(exitRestart)
		}
		a.cfg.Update(func(c *Config) {
			c.ClusterKey = ""
			c.Seeds = nil
			c.SetupDone = false
		})
		logf("Odłączono od roju – zamykanie aplikacji")
		markCleanExit()
		os.Exit(exitQuit)
	}()
}

// maybeBootstrapNew – po „odłącz i działaj dalej”: nowy rój z tym jednym urządzeniem.
func (a *App) maybeBootstrapNew() {
	p := bootstrapMarker(a.dataDir)
	if _, err := os.Stat(p); err != nil {
		return
	}
	os.Remove(p)
	name := a.cfg.Snapshot().ClusterName
	a.cl.Bootstrap(name)
	logf("Utworzono nowy, osobny rój „%s”", name)
}
