package main

// Łączenie rojów po awarii sieci.
//
// Gdy sieć się rozpadnie, każda grupa urządzeń, która się nadal widzi, wybiera własnego
// koordynatora (przejęcie awaryjne) i pracuje dalej. Po powrocie sieci wygrywa silniejsza
// grupa (więcej urządzeń, potem więcej pamięci), ale NIC nie jest nadpisywane: urządzenia
// słabszej grupy wysyłają swój stan nowemu koordynatorowi, a ten scala zadania, wyniki,
// pliki, zdarzenia, urządzenia i ustawienia. Zadania policzone podwójnie zostawiają jeden
// wynik, a pliki duplikatu są usuwane z dysków.

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"time"
)

// Tomb – ślad po usuniętym zadaniu lub pliku (żeby scalanie go nie przywróciło,
// a urządzenia wiedziały, które pliki skasować z dysku).
type Tomb struct {
	T     time.Time         `json:"t"`
	Kind  string            `json:"kind"` // job | file | node
	Paths map[string]string `json:"paths,omitempty"`
}

const tombTTL = 30 * 24 * time.Hour

func (s *State) delJob(id string) {
	if _, ok := s.Jobs[id]; !ok {
		return
	}
	delete(s.Jobs, id)
	s.Deleted[id] = Tomb{T: time.Now(), Kind: "job"}
}

func (s *State) delFile(id string) {
	f, ok := s.Files[id]
	if !ok {
		return
	}
	paths := map[string]string{}
	for k, v := range f.Paths {
		paths[k] = v
	}
	delete(s.Files, id)
	s.Deleted[id] = Tomb{T: time.Now(), Kind: "file", Paths: paths}
}

func (s *State) pruneTombs() {
	for id, t := range s.Deleted {
		if time.Since(t.T) > tombTTL {
			delete(s.Deleted, id)
		}
	}
}

type mergeStats struct {
	Jobs, Updated, Files, Nodes, Dups int
	Settings                          bool
}

func jobRank(j *Job) int {
	switch j.Status {
	case "done":
		return 3
	case "failed", "cancelled":
		return 2
	}
	return 1
}

// mergeFrom – dołącza do s wszystko, co ma o, a czego s nie ma (albo ma starsze).
func (s *State) mergeFrom(o *State) mergeStats {
	var ms mergeStats
	if s.RAG == nil {
		s.RAG = map[string]*RAGEntry{}
	}
	if s.RAGDeleted == nil {
		s.RAGDeleted = map[string]time.Time{}
	}
	for id := range s.RAGDeleted {
		delete(s.RAG, id)
	}
	for id, deletedAt := range o.RAGDeleted {
		if _, exists := s.RAGDeleted[id]; !exists {
			s.RAGDeleted[id] = deletedAt
			delete(s.RAG, id)
		}
	}
	for id, entry := range o.RAG {
		if _, deleted := s.RAGDeleted[id]; deleted {
			continue
		}
		if current := s.RAG[id]; current == nil || entry.Created > current.Created {
			cp := *entry
			s.RAG[id] = &cp
		}
	}
	// usunięcia z drugiej strony
	for id, t := range o.Deleted {
		if _, ok := s.Deleted[id]; ok {
			continue
		}
		switch t.Kind {
		case "job":
			if j := s.Jobs[id]; j != nil {
				if j.Updated.Before(t.T) {
					s.delJob(id)
				}
				continue
			}
		case "file":
			if f := s.Files[id]; f != nil {
				for k, v := range t.Paths {
					if f.Paths == nil {
						f.Paths = map[string]string{}
					}
					f.Paths[k] = v
				}
				s.delFile(id)
				continue
			}
		}
		s.Deleted[id] = t
	}
	// urządzenia
	for id, n := range o.Nodes {
		if n == nil {
			continue
		}
		if deleted, ok := s.Deleted["node:"+id]; ok && !n.Joined.After(deleted.T) {
			continue
		}
		if s.Nodes[id] == nil {
			cp := *n
			s.Nodes[id] = &cp
			ms.Nodes++
		}
	}
	// pliki (przed zadaniami – duplikaty wyników trzeba umieć usunąć)
	for id, f := range o.Files {
		if _, dead := s.Deleted[id]; dead {
			continue
		}
		cur := s.Files[id]
		if cur == nil {
			cp := *f
			s.Files[id] = &cp
			ms.Files++
			continue
		}
		for _, r := range f.Replicas {
			cur.Replicas = appendUnique(cur.Replicas, r)
		}
		for _, t := range f.Targets {
			cur.Targets = appendUnique(cur.Targets, t)
		}
		if cur.Paths == nil {
			cur.Paths = map[string]string{}
		}
		for k, v := range f.Paths {
			if cur.Paths[k] == "" {
				cur.Paths[k] = v
			}
		}
	}
	// zadania
	for id, oj := range o.Jobs {
		if _, dead := s.Deleted[id]; dead {
			continue
		}
		cur := s.Jobs[id]
		if cur == nil {
			cp := *oj
			s.Jobs[id] = &cp
			ms.Jobs++
			continue
		}
		rc, ro := jobRank(cur), jobRank(oj)
		switch {
		case rc == 3 && ro == 3:
			// policzone dwa razy (po obu stronach awarii) – zostaje jeden wynik
			for _, fid := range oj.Files {
				if _, ok := s.Files[fid]; ok && !containsStr(cur.Files, fid) {
					s.delFile(fid)
					ms.Dups++
				}
			}
		case ro > rc || (ro == rc && oj.Updated.After(cur.Updated)):
			// wygrywa wersja z drugiej strony; pliki wyniku „przegranej” wersji – usuwamy
			if rc == 3 {
				for _, fid := range cur.Files {
					if _, ok := s.Files[fid]; ok && !containsStr(oj.Files, fid) {
						s.delFile(fid)
						ms.Dups++
					}
				}
			}
			cp := *oj
			s.Jobs[id] = &cp
			ms.Updated++
		}
	}
	// zdarzenia – suma, bez powtórzeń
	seen := map[string]bool{}
	var evs []Event
	for _, e := range append(append([]Event(nil), s.Events...), o.Events...) {
		k := e.T.Format(time.RFC3339Nano) + e.Text
		if !seen[k] {
			seen[k] = true
			evs = append(evs, e)
		}
	}
	sort.SliceStable(evs, func(a, b int) bool { return evs[a].T.Before(evs[b].T) })
	if len(evs) > 400 {
		evs = evs[len(evs)-400:]
	}
	s.Events = evs
	// ustawienia: nowsza zmiana wygrywa; klucze API i źródła modeli – suma
	keys := s.Settings.APIKeys
	sources := s.Settings.ModelSources
	if o.SettingsAt.After(s.SettingsAt) {
		s.Settings = o.Settings
		s.SettingsAt = o.SettingsAt
		ms.Settings = true
	}
	for _, k := range append(keys, o.Settings.APIKeys...) {
		found := false
		for _, x := range s.Settings.APIKeys {
			if x.Key == k.Key {
				found = true
			}
		}
		if !found {
			s.Settings.APIKeys = append(s.Settings.APIKeys, k)
		}
	}
	if s.Settings.ModelSources == nil {
		s.Settings.ModelSources = map[string]string{}
	}
	for _, m := range []map[string]string{sources, o.Settings.ModelSources} {
		for k, v := range m {
			if s.Settings.ModelSources[k] == "" {
				s.Settings.ModelSources[k] = v
			}
		}
	}
	for k, t := range o.RoutineRun {
		if t.After(s.RoutineRun[k]) {
			s.RoutineRun[k] = t
		}
	}
	return ms
}

// ---------- wysyłanie stanu „przegranej” grupy do nowego koordynatora ----------

func (c *Cluster) sendMerge(old *State, leaderHTTP string) {
	if leaderHTTP == "" || (len(old.Jobs) == 0 && len(old.Files) == 0 && len(old.Deleted) == 0) {
		return
	}
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	json.NewEncoder(zw).Encode(old)
	zw.Close()
	key := c.cfg.Snapshot().ClusterKey
	for attempt := 0; attempt < 10; attempt++ {
		req, _ := http.NewRequest("POST", "http://"+leaderHTTP+"/internal/merge", bytes.NewReader(buf.Bytes()))
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/gzip")
		resp, err := httpClient.Do(req)
		if err == nil {
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
			if resp.StatusCode == 200 {
				return
			}
		}
		time.Sleep(3 * time.Second)
		c.mu.Lock()
		if c.leaderHTTP != "" {
			leaderHTTP = c.leaderHTTP
		}
		c.mu.Unlock()
	}
}

func (a *App) handleMerge(w http.ResponseWriter, r *http.Request) {
	zr, err := gzip.NewReader(r.Body)
	if err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	var o State
	if err := json.NewDecoder(zr).Decode(&o); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	o.fix()
	_, err = a.cl.Apply(func(st *State) {
		ms := st.mergeFrom(&o)
		if ms.Jobs+ms.Updated+ms.Files+ms.Nodes+ms.Dups > 0 || ms.Settings {
			msg := fmt.Sprintf("Połączono roje po awarii sieci (stan od %s): zadania nowe %d, zaktualizowane %d, pliki %d, urządzenia %d",
				st.nodeName(o.Leader), ms.Jobs, ms.Updated, ms.Files, ms.Nodes)
			if ms.Dups > 0 {
				msg += fmt.Sprintf(", usunięte duplikaty wyników %d", ms.Dups)
			}
			if ms.Settings {
				msg += ", przyjęto nowsze ustawienia"
			}
			st.addEvent("ok", msg)
		}
	})
	if err != nil {
		httpErr(w, 503, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// ---------- siła grupy (kto wygrywa po powrocie sieci) ----------

type GroupScore struct {
	N   int    `json:"n"`   // urządzeń w grupie
	RAM uint64 `json:"ram"` // suma pamięci do obliczeń
	ID  string `json:"id"`  // rozstrzygnięcie remisu
}

func (g GroupScore) better(o GroupScore) bool {
	if g.N != o.N {
		return g.N > o.N
	}
	if g.RAM>>28 != o.RAM>>28 { // różnice < 256 MB pomijamy
		return g.RAM > o.RAM
	}
	return g.ID > o.ID
}

func (c *Cluster) groupScoreLocked() GroupScore {
	g := GroupScore{N: 1, ID: c.self.ID}
	if r := c.reports[c.self.ID]; r != nil {
		g.RAM += r.RAMBudget
	}
	for id, t := range c.ackTime {
		if id != c.self.ID && time.Since(t) < 8*time.Second {
			g.N++
			if r := c.reports[id]; r != nil {
				g.RAM += r.RAMBudget
			}
		}
	}
	return g
}
