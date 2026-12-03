package main

// Przeglądarka modeli Hugging Face (przez rdzeń: panel działa też na telefonie i bez CORS).
//   /api/hf/models  – wyszukiwanie z filtrami (kategoria, biblioteka, sortowanie, język, licencja,
//                     autor, nieocenzurowane)
//   /api/hf/files   – pliki repozytorium (z rozmiarami)
//   /api/hf/download – pobranie wybranych plików (albo całego repozytorium) na urządzenie

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strings"
	"time"
)

const hfAPI = "https://huggingface.co/api"

type hfModel struct {
	ID           string    `json:"id"`
	Downloads    int64     `json:"downloads"`
	Likes        int64     `json:"likes"`
	Pipeline     string    `json:"pipeline_tag"`
	Library      string    `json:"library_name"`
	Tags         []string  `json:"tags"`
	LastModified time.Time `json:"lastModified"`
	CreatedAt    time.Time `json:"createdAt"`
	Gated        any       `json:"gated"`
	Trending     float64   `json:"trendingScore"`
}

func (a *App) hfToken() string {
	var t string
	a.cl.View(func(s *State) { t = s.Settings.HFToken })
	return t
}

func (a *App) hfGet(ctx context.Context, u string, out any) error {
	req, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
	req.Header.Set("User-Agent", "IamTheSwarm/"+appVersion)
	if t := a.hfToken(); t != "" {
		req.Header.Set("Authorization", "Bearer "+t)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("brak połączenia z Hugging Face: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return fmt.Errorf("Hugging Face odmówił dostępu (model wymaga akceptacji licencji albo tokenu – Ustawienia → Hugging Face)")
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("Hugging Face: %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

var uncensoredTerms = []string{"uncensored", "abliterated", "unfiltered", "unaligned"}

func (a *App) handleHFModels(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	search := strings.TrimSpace(q.Get("search"))
	limit := 40
	fmt.Sscan(q.Get("limit"), &limit)
	if limit <= 0 || limit > 100 {
		limit = 40
	}
	sortBy := q.Get("sort")
	switch sortBy {
	case "trending":
		sortBy = "trendingScore"
	case "downloads", "likes", "lastModified", "createdAt":
	default:
		sortBy = "downloads"
	}
	base := url.Values{}
	base.Set("sort", sortBy)
	base.Set("direction", "-1")
	base.Set("limit", fmt.Sprint(limit))
	for _, k := range []string{"pipeline_tag", "library", "author", "language"} {
		if v := q.Get(k); v != "" {
			base.Set(k, v)
		}
	}
	var filters []string
	if v := q.Get("license"); v != "" {
		filters = append(filters, "license:"+v)
	}
	if v := q.Get("tag"); v != "" {
		filters = append(filters, v)
	}
	for _, f := range filters {
		base.Add("filter", f)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()

	var all []hfModel
	if q.Get("uncensored") == "1" {
		// Hugging Face nie ma filtra „nieocenzurowane” – szukamy po typowych nazwach takich modeli
		seen := map[string]bool{}
		words := strings.Fields(strings.ToLower(search))
		for _, t := range uncensoredTerms {
			v := cloneValues(base)
			v.Set("search", t)
			var part []hfModel
			if err := a.hfGet(ctx, hfAPI+"/models?"+v.Encode(), &part); err != nil {
				httpErr(w, 502, err.Error())
				return
			}
			for _, m := range part {
				id := strings.ToLower(m.ID)
				ok := !seen[m.ID]
				for _, wd := range words {
					if !strings.Contains(id, wd) {
						ok = false
					}
				}
				if ok {
					seen[m.ID] = true
					all = append(all, m)
				}
			}
		}
		sort.Slice(all, func(i, j int) bool {
			switch sortBy {
			case "likes":
				return all[i].Likes > all[j].Likes
			case "lastModified":
				return all[i].LastModified.After(all[j].LastModified)
			case "createdAt":
				return all[i].CreatedAt.After(all[j].CreatedAt)
			case "trendingScore":
				return all[i].Trending > all[j].Trending
			}
			return all[i].Downloads > all[j].Downloads
		})
		if len(all) > limit {
			all = all[:limit]
		}
	} else {
		v := cloneValues(base)
		if search != "" {
			v.Set("search", search)
		}
		if err := a.hfGet(ctx, hfAPI+"/models?"+v.Encode(), &all); err != nil {
			httpErr(w, 502, err.Error())
			return
		}
	}
	out := make([]map[string]any, 0, len(all))
	for _, m := range all {
		gated := false
		switch g := m.Gated.(type) {
		case bool:
			gated = g
		case string:
			gated = g != "" && g != "false"
		}
		uncens := false
		for _, t := range uncensoredTerms {
			if strings.Contains(strings.ToLower(m.ID), t) {
				uncens = true
			}
		}
		out = append(out, map[string]any{"id": m.ID, "downloads": m.Downloads, "likes": m.Likes, "pipeline": m.Pipeline,
			"library": m.Library, "tags": m.Tags, "updated": m.LastModified, "gated": gated, "uncensored": uncens,
			"gguf": containsStr(m.Tags, "gguf") || m.Library == "gguf"})
	}
	writeJSON(w, 200, out)
}

func cloneValues(v url.Values) url.Values {
	c := url.Values{}
	for k, xs := range v {
		c[k] = append([]string(nil), xs...)
	}
	return c
}

func (a *App) handleHFFiles(w http.ResponseWriter, r *http.Request) {
	repo := strings.Trim(r.URL.Query().Get("repo"), "/")
	if !validRepo(repo) {
		httpErr(w, 400, "zła nazwa repozytorium")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	var tree []struct {
		Type string `json:"type"`
		Path string `json:"path"`
		Size int64  `json:"size"`
		LFS  *struct {
			Size int64 `json:"size"`
		} `json:"lfs"`
	}
	if err := a.hfGet(ctx, hfAPI+"/models/"+repo+"/tree/main?recursive=true", &tree); err != nil {
		httpErr(w, 502, err.Error())
		return
	}
	var files []map[string]any
	var total int64
	for _, f := range tree {
		if f.Type != "file" {
			continue
		}
		size := f.Size
		if f.LFS != nil && f.LFS.Size > 0 {
			size = f.LFS.Size
		}
		total += size
		files = append(files, map[string]any{"path": f.Path, "size": size})
	}
	writeJSON(w, 200, map[string]any{"repo": repo, "files": files, "total": total})
}

func validRepo(repo string) bool {
	p := strings.Split(repo, "/")
	if len(p) != 2 {
		return false
	}
	for _, x := range p {
		if x == "" || x == "." || x == ".." || strings.ContainsAny(x, " ?#\\") {
			return false
		}
	}
	return true
}

// handleHFDownload – {repo, files:[...] (puste = całe repozytorium), node}: pliki trafiają do
// folderu Modele/<repo> na wybranym urządzeniu (pojedynczy plik .gguf – prosto do folderu Modele).
func (a *App) handleHFDownload(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Repo  string   `json:"repo"`
		Files []string `json:"files"`
		Node  string   `json:"node"`
	}
	if err := readJSON(r, &q); err != nil || !validRepo(q.Repo) {
		httpErr(w, 400, "zła nazwa repozytorium")
		return
	}
	if len(q.Files) == 0 {
		var tree []struct {
			Type string `json:"type"`
			Path string `json:"path"`
		}
		if err := a.hfGet(r.Context(), hfAPI+"/models/"+q.Repo+"/tree/main?recursive=true", &tree); err != nil {
			httpErr(w, 502, err.Error())
			return
		}
		for _, f := range tree {
			if f.Type == "file" {
				q.Files = append(q.Files, f.Path)
			}
		}
	}
	folder := strings.ReplaceAll(q.Repo, "/", "__")
	single := len(q.Files) == 1 && strings.HasSuffix(strings.ToLower(q.Files[0]), ".gguf") && !strings.Contains(strings.ToLower(q.Files[0]), "mmproj")
	node := firstNonEmpty(q.Node, a.self.ID)
	started := 0
	var errs []string
	for _, f := range q.Files {
		if strings.Contains(f, "..") {
			continue
		}
		u := "https://huggingface.co/" + q.Repo + "/resolve/main/" + escapePath(f)
		name := folder + "/" + f
		if single {
			name = path.Base(f)
		}
		body := map[string]any{"url": u, "dir": "models", "name": name}
		var err error
		if node == a.self.ID {
			_, err = a.ag.dl.Start(u, "models", name)
		} else {
			err = a.callNode(node, "POST", "/api/local/download", body, nil)
		}
		if err != nil {
			errs = append(errs, f+": "+err.Error())
		} else {
			started++
		}
	}
	a.cl.Apply(func(st *State) {
		if started > 0 && single { // źródło do dociągania – tylko gdy to jeden plik modelu
			st.Settings.ModelSources[strings.TrimSuffix(path.Base(q.Files[0]), path.Ext(q.Files[0]))] = "https://huggingface.co/" + q.Repo + "/resolve/main/" + escapePath(q.Files[0])
		}
		if started > 0 {
			st.addEvent("info", fmt.Sprintf("Pobieranie z Hugging Face: %s (%d plik.) → %s", q.Repo, started, st.nodeName(node)))
		}
	})
	writeJSON(w, 200, map[string]any{"started": started, "errors": errs})
}

func escapePath(p string) string {
	parts := strings.Split(p, "/")
	for i, x := range parts {
		parts[i] = url.PathEscape(x)
	}
	return strings.Join(parts, "/")
}
