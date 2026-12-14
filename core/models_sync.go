package main

// Pliki modeli DOWOLNEGO rodzaju (GGUF, safetensors, ONNX, foldery modeli YuE2/ACE-Step/
// Stable Diffusion…): spis na każdym urządzeniu, automatyczne kopie na kilku urządzeniach
// (żeby wypadnięcie jednego nie zatrzymało roju) i dociąganie – od innego urządzenia
// przez Wi‑Fi albo, gdy żadna kopia nie działa, ze źródła w internecie.

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type ModelPart struct {
	Rel  string `json:"rel"` // ścieżka względem folderu Modele
	Size int64  `json:"size"`
}

type ModelFile struct {
	Name  string      `json:"name"`
	Kind  string      `json:"kind"` // gguf | dir | file
	Size  int64       `json:"size"`
	Files []ModelPart `json:"files"`
}

type EmergencyModel struct {
	Enabled bool   `json:"enabled"`
	Name    string `json:"name"`
	URL     string `json:"url"`
}

var modelExts = []string{".gguf", ".safetensors", ".ckpt", ".pt", ".pth", ".bin", ".onnx", ".tflite", ".pte", ".mlmodel"}

// scanModelFiles – spis wszystkich modeli w folderze Modele.
func scanModelFiles(dir string) []ModelFile {
	var out []ModelFile
	covered := map[string]bool{}
	// 1) modele GGUF (także wieloczęściowe) – nazwa jak w liście modeli LLM
	ggufs := map[string]*ModelFile{}
	filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.EqualFold(filepath.Ext(p), ".gguf") {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		base := strings.TrimSuffix(info.Name(), filepath.Ext(info.Name()))
		name := base
		if m := reSplit.FindStringSubmatch(base); m != nil {
			name = strings.TrimSuffix(base, m[0])
		}
		mf := ggufs[name]
		if mf == nil {
			mf = &ModelFile{Name: name, Kind: "gguf"}
			ggufs[name] = mf
		}
		mf.Files = append(mf.Files, ModelPart{Rel: filepath.ToSlash(rel), Size: info.Size()})
		mf.Size += info.Size()
		covered[filepath.ToSlash(rel)] = true
		return nil
	})
	for _, mf := range ggufs {
		out = append(out, *mf)
	}
	// 2) pozostałe pozycje najwyższego poziomu: foldery modeli i pojedyncze pliki
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		name := e.Name()
		if strings.HasPrefix(name, ".") || strings.HasSuffix(name, ".part") {
			continue
		}
		if e.IsDir() {
			mf := ModelFile{Name: name, Kind: "dir"}
			filepath.Walk(filepath.Join(dir, name), func(p string, info os.FileInfo, err error) error {
				if err != nil || info.IsDir() || strings.HasSuffix(p, ".part") {
					return nil
				}
				rel, _ := filepath.Rel(dir, p)
				rel = filepath.ToSlash(rel)
				if covered[rel] {
					return nil
				}
				mf.Files = append(mf.Files, ModelPart{Rel: rel, Size: info.Size()})
				mf.Size += info.Size()
				return nil
			})
			if len(mf.Files) > 0 {
				out = append(out, mf)
			}
			continue
		}
		if covered[name] {
			continue
		}
		ext := strings.ToLower(filepath.Ext(name))
		ok := false
		for _, x := range modelExts {
			if ext == x {
				ok = true
			}
		}
		if !ok {
			continue
		}
		if info, err := e.Info(); err == nil {
			out = append(out, ModelFile{Name: name, Kind: "file", Size: info.Size(), Files: []ModelPart{{Rel: name, Size: info.Size()}}})
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Name < out[b].Name })
	return out
}

func (a *Agent) localModelFile(name string) (ModelFile, bool) {
	for _, m := range scanModelFiles(a.cfg.Snapshot().Dirs.Models) {
		if m.Name == name {
			return m, true
		}
	}
	return ModelFile{}, false
}

// ---------- serwowanie plików modeli innym urządzeniom ----------

func (a *App) handleModelFile(w http.ResponseWriter, r *http.Request) {
	base := filepath.Clean(a.cfg.Snapshot().Dirs.Models)
	p := filepath.Clean(filepath.Join(base, filepath.FromSlash(r.URL.Query().Get("rel"))))
	if !strings.HasPrefix(p, base+string(os.PathSeparator)) {
		httpErr(w, 400, "zła ścieżka")
		return
	}
	http.ServeFile(w, r, p) // obsługuje Range – wznawianie po zerwaniu Wi‑Fi
}

// ---------- które modele mają mieć kopie i gdzie ----------

type wantedModel struct {
	Name    string
	Size    int64
	Holders []string // urządzenia (działające), które mają model
	Source  *ModelFile
	URL     string
	Targets []string // gdzie ma być kopia
}

func (a *Agent) computeWanted() []wantedModel {
	reports := a.cl.Reports()
	alive := func(id string) bool { r := reports[id]; return r != nil && time.Since(r.ReceivedAt) < 20*time.Second }
	var st Settings
	var nodeIDs []string
	a.cl.View(func(s *State) {
		st = s.Settings
		for id := range s.Nodes {
			nodeIDs = append(nodeIDs, id)
		}
	})
	copies := st.ModelCopies
	if copies <= 0 {
		copies = 2
	}
	want := map[string]int{} // nazwa → liczba kopii (0 = wszystkie urządzenia)
	if st.ModelCluster.Enabled && st.ModelCluster.Model != "" {
		want[st.ModelCluster.Model] = copies
	}
	for name, n := range st.ModelReplicas {
		if n > 0 {
			want[name] = n
		}
	}
	if st.EmergencyModel.Enabled && st.EmergencyModel.Name != "" {
		want[st.EmergencyModel.Name] = 0
	}
	var out []wantedModel
	for name, n := range want {
		wm := wantedModel{Name: name, URL: st.ModelSources[name]}
		if name == st.EmergencyModel.Name && wm.URL == "" {
			wm.URL = st.EmergencyModel.URL
		}
		for _, id := range nodeIDs {
			r := reports[id]
			if r == nil || !alive(id) {
				continue
			}
			for _, mf := range r.ModelFiles {
				if mf.Name == name {
					wm.Holders = append(wm.Holders, id)
					if wm.Source == nil {
						cp := mf
						wm.Source = &cp
						wm.Size = mf.Size
					}
				}
			}
		}
		// kandydaci: działające urządzenia z miejscem na dysku, najstabilniejsze pierwsze
		type cand struct {
			id string
			sc float64
		}
		var cs []cand
		for _, id := range nodeIDs {
			r := reports[id]
			if r == nil || !alive(id) {
				continue
			}
			has := containsStr(wm.Holders, id)
			free := r.Metrics.DiskFree["models"]
			if !has && wm.Size > 0 && free < uint64(float64(wm.Size)*1.2)+(1<<30) {
				continue
			}
			sc := r.Suitability + float64(r.RAMBudget)/1e11
			if has {
				sc += 10 // urządzenia, które już mają kopię, liczą się do limitu
			}
			cs = append(cs, cand{id, sc})
		}
		sort.Slice(cs, func(i, j int) bool {
			if cs[i].sc != cs[j].sc {
				return cs[i].sc > cs[j].sc
			}
			return cs[i].id < cs[j].id
		})
		limit := n
		if n == 0 || n > len(cs) {
			limit = len(cs)
		}
		for _, c := range cs[:limit] {
			wm.Targets = append(wm.Targets, c.id)
		}
		out = append(out, wm)
	}
	return out
}

// syncModels – pętla agenta: pobiera kopie modeli, które powinny być na tym urządzeniu.
func (a *Agent) syncModels() {
	if !a.cfg.Snapshot().SetupDone || modelsMoving.Load() {
		return
	}
	for _, wm := range a.computeWanted() {
		if !containsStr(wm.Targets, a.self.ID) || containsStr(wm.Holders, a.self.ID) {
			continue
		}
		a.mu.Lock()
		busy := a.pulling["model:"+wm.Name]
		if !busy {
			a.pulling["model:"+wm.Name] = true
		}
		a.mu.Unlock()
		if busy {
			continue
		}
		go func(wm wantedModel) {
			defer func() { a.mu.Lock(); delete(a.pulling, "model:"+wm.Name); a.mu.Unlock() }()
			if err := a.pullModel(context.Background(), wm); err != nil {
				logf("Kopia modelu %s nieudana: %v", wm.Name, err)
			} else {
				a.be.Rescan()
				logf("Model %s skopiowany na to urządzenie", wm.Name)
			}
		}(wm)
	}
}

// pullModel – od innego urządzenia (Wi‑Fi, z wznawianiem) albo z internetu.
func (a *Agent) pullModel(ctx context.Context, wm wantedModel) error {
	cfg := a.cfg.Snapshot()
	if wm.Source != nil && len(wm.Holders) > 0 {
		var addr string
		a.cl.View(func(s *State) {
			for _, h := range wm.Holders {
				if n := s.Nodes[h]; n != nil && h != a.self.ID {
					addr = n.HTTP
					return
				}
			}
		})
		if addr != "" {
			for _, part := range wm.Source.Files {
				dst := filepath.Join(cfg.Dirs.Models, filepath.FromSlash(part.Rel))
				if st, err := os.Stat(dst); err == nil && st.Size() == part.Size {
					continue
				}
				if err := a.pullModelPart(ctx, addr, part, dst, cfg.ClusterKey); err != nil {
					return err
				}
			}
			return nil
		}
	}
	if wm.URL != "" {
		name := filepath.Base(strings.Split(wm.URL, "?")[0])
		if !strings.Contains(name, ".") {
			name = wm.Name + ".gguf"
		}
		info, err := a.dl.Start(wm.URL, "models", name)
		if err != nil {
			return err
		}
		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(3 * time.Second):
			}
			// by id, not from List() – that one shows only the newest entries, and a finished entry
			// can be removed by hand; a missing entry used to keep this loop waiting forever
			d, ok := a.dl.Get(info.ID)
			if !ok {
				if fileExists(filepath.Join(cfg.Dirs.Models, name)) {
					return nil
				}
				return fmt.Errorf("pobieranie %s zniknęło z listy", name)
			}
			switch d.Status {
			case "gotowe":
				return nil
			case "błąd", "anulowane":
				return fmt.Errorf("pobieranie: %s", d.Error)
			}
		}
	}
	return fmt.Errorf("żadne działające urządzenie nie ma modelu i nie znam jego źródła w internecie")
}

func (a *Agent) pullModelPart(ctx context.Context, addr string, part ModelPart, dst, key string) error {
	os.MkdirAll(filepath.Dir(dst), 0o755)
	tmp := dst + ".part"
	for attempt := 0; attempt < 20; attempt++ {
		var have int64
		if st, err := os.Stat(tmp); err == nil {
			have = st.Size()
		}
		req, _ := http.NewRequestWithContext(ctx, "GET", "http://"+addr+"/internal/model-file?rel="+url.QueryEscape(part.Rel), nil)
		req.Header.Set("Authorization", "Bearer "+key)
		if have > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
		}
		resp, err := httpClient.Do(req)
		if err == nil && (resp.StatusCode == 200 || resp.StatusCode == 206) {
			flags := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
			if resp.StatusCode == 206 {
				flags = os.O_CREATE | os.O_WRONLY | os.O_APPEND
			}
			f, ferr := os.OpenFile(tmp, flags, 0o644)
			if ferr != nil {
				resp.Body.Close()
				return ferr
			}
			_, err = io.Copy(f, resp.Body)
			f.Close()
			resp.Body.Close()
			if err == nil {
				if st, _ := os.Stat(tmp); st != nil && st.Size() == part.Size {
					return os.Rename(tmp, dst)
				}
			}
		} else if resp != nil {
			resp.Body.Close()
		}
		time.Sleep(time.Duration(minInt(30, 2+attempt*2)) * time.Second) // Wi‑Fi zerwane – wznawiamy
	}
	return fmt.Errorf("nie udało się skopiować %s", part.Rel)
}

// ensureModelArg – parametr narzędzia typu „model”: jeśli pliku nie ma tutaj, dociągamy go.
func (a *Agent) ensureModelArg(ctx context.Context, name string, status func(string)) (string, error) {
	cfg := a.cfg.Snapshot()
	models := cfg.Dirs.Models
	if mf, ok := a.localModelFile(name); ok {
		if mf.Kind == "dir" {
			return filepath.Join(models, name), nil
		}
		return filepath.Join(models, filepath.FromSlash(mf.Files[0].Rel)), nil
	}
	for _, path := range cfg.LinkedModels {
		if m, err := diskModelAt(path, false); err == nil && m.Name == name {
			return path, nil
		}
	}
	// może to bezpośrednia ścieżka
	if _, err := os.Stat(name); err == nil {
		return name, nil
	}
	for _, wm := range a.computeWantedFor(name) {
		if status != nil {
			status("Dociąganie modelu " + name + " na to urządzenie…")
		}
		if err := a.pullModel(ctx, wm); err != nil {
			return "", err
		}
		return a.ensureModelArg(ctx, name, nil)
	}
	return "", fmt.Errorf("model %q nie jest dostępny w roju", name)
}

func (a *Agent) computeWantedFor(name string) []wantedModel {
	reports := a.cl.Reports()
	wm := wantedModel{Name: name}
	a.cl.View(func(s *State) { wm.URL = s.Settings.ModelSources[name] })
	for id, r := range reports {
		if time.Since(r.ReceivedAt) > 20*time.Second || id == a.self.ID {
			continue
		}
		for _, mf := range r.ModelFiles {
			if mf.Name == name {
				wm.Holders = append(wm.Holders, id)
				if wm.Source == nil {
					cp := mf
					wm.Source = &cp
				}
			}
		}
	}
	if wm.Source == nil && wm.URL == "" {
		return nil
	}
	return []wantedModel{wm}
}
