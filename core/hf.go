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
	"sync"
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
	// rozmiar modelu: liczba parametrów (safetensors / gguf) i miejsce zajmowane przez repozytorium
	Safetensors *struct {
		Total int64 `json:"total"`
	} `json:"safetensors,omitempty"`
	GGUF *struct {
		Total int64 `json:"total"`
	} `json:"gguf,omitempty"`
	UsedStorage int64 `json:"usedStorage,omitempty"`
}

// pola listy modeli – z „expand” Hugging Face zwraca tylko wskazane, więc podajemy wszystkie potrzebne
var hfExpand = []string{"downloads", "likes", "pipeline_tag", "library_name", "tags", "lastModified", "createdAt",
	"gated", "trendingScore", "safetensors", "gguf", "usedStorage"}

func hfExpandQuery() string {
	v := url.Values{}
	for _, e := range hfExpand {
		v.Add("expand[]", e)
	}
	return v.Encode()
}

// hfList – lista modeli z rozmiarami; gdy Hugging Face nie przyjmie „expand” – zwykła lista.
func (a *App) hfList(ctx context.Context, v url.Values, out *[]hfModel) error {
	if err := a.hfGet(ctx, hfAPI+"/models?"+v.Encode()+"&"+hfExpandQuery(), out); err == nil {
		return nil
	}
	*out = nil
	return a.hfGet(ctx, hfAPI+"/models?"+v.Encode(), out)
}

// params – liczba parametrów modelu (0 – nieznana).
func (m hfModel) params() int64 {
	if m.GGUF != nil && m.GGUF.Total > 0 {
		return m.GGUF.Total
	}
	if m.Safetensors != nil {
		return m.Safetensors.Total
	}
	return 0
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
			if err := a.hfList(ctx, v, &part); err != nil {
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
		if err := a.hfList(ctx, v, &all); err != nil {
			httpErr(w, 502, err.Error())
			return
		}
	}
	out := make([]map[string]any, 0, len(all))
	for _, m := range all {
		out = append(out, hfSummary(m))
	}
	writeJSON(w, 200, out)
}

// hfSummary – skrót o modelu dla panelu (lista wyników, producenci, aplikacje).
func hfSummary(m hfModel) map[string]any {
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
	lic := ""
	for _, t := range m.Tags {
		if strings.HasPrefix(t, "license:") {
			lic = strings.TrimPrefix(t, "license:")
		}
	}
	tr := assessTrust(trustInput{author: strings.Split(m.ID, "/")[0], downloads: m.Downloads, likes: m.Likes, created: m.CreatedAt, license: lic})
	return map[string]any{"id": m.ID, "downloads": m.Downloads, "likes": m.Likes, "pipeline": m.Pipeline,
		"library": m.Library, "tags": m.Tags, "updated": m.LastModified, "gated": gated, "uncensored": uncens,
		"gguf": containsStr(m.Tags, "gguf") || m.Library == "gguf", "trust": tr, "license": lic,
		"params": m.params(), "storage": m.UsedStorage}
}

// handleHFBatch – /api/hf/batch?repos=a/b,c/d: skrót o kilku wskazanych modelach naraz
// (polecane modele producentów i aplikacji). Brakujące repozytoria są oznaczane „missing”.
func (a *App) handleHFBatch(w http.ResponseWriter, r *http.Request) {
	var repos []string
	for _, x := range strings.Split(r.URL.Query().Get("repos"), ",") {
		if x = strings.Trim(strings.TrimSpace(x), "/"); validRepo(x) && len(repos) < 24 {
			repos = append(repos, x)
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	out := make([]map[string]any, len(repos))
	var wg sync.WaitGroup
	for i, repo := range repos {
		wg.Add(1)
		go func(i int, repo string) {
			defer wg.Done()
			var m hfModel
			err := a.hfGet(ctx, hfAPI+"/models/"+repo+"?"+hfExpandQuery(), &m)
			if err != nil || m.ID == "" {
				m = hfModel{}
				err = a.hfGet(ctx, hfAPI+"/models/"+repo, &m) // bez dodatkowych pól
			}
			if err != nil || m.ID == "" {
				msg := "nie znaleziono"
				if err != nil {
					msg = err.Error()
				}
				out[i] = map[string]any{"id": repo, "missing": true, "error": msg}
				return
			}
			out[i] = hfSummary(m)
		}(i, repo)
	}
	wg.Wait()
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

// ---------- opinie, popularność i zaufanie ----------

// autorzy: oficjalne organizacje twórców modeli i znani, sprawdzeni autorzy kwantyzacji
var trustedAuthors = map[string]bool{
	"meta-llama": true, "qwen": true, "google": true, "mistralai": true, "microsoft": true, "nvidia": true,
	"deepseek-ai": true, "ibm-granite": true, "allenai": true, "huggingfacetb": true, "stabilityai": true,
	"black-forest-labs": true, "wan-ai": true, "ace-step": true, "openai": true, "coherelabs": true,
	"cohereforai": true, "tiiuae": true, "apple": true, "speakleash": true, "lightricks": true, "tencent": true,
	"zai-org": true, "thudm": true, "moonshotai": true, "facebook": true, "ggml-org": true, "bartowski": true,
	"unsloth": true, "lmstudio-community": true, "thebloke": true, "mradermacher": true, "second-state": true,
	"quantfactory": true, "maziyarpanahi": true, "comfy-org": true, "openbmb": true, "hexgrad": true,
}

type trustInfo struct {
	Level   string   `json:"level"` // trusted | likely | caution | untrusted
	Label   string   `json:"label"`
	Score   int      `json:"score"`
	Reasons []string `json:"reasons"`
}

type trustInput struct {
	author           string
	downloads, likes int64
	created          time.Time
	files            []string
	license          string
	scanned          bool
	unsafe, caution  []string
	haveSecurity     bool
}

func assessTrust(t trustInput) trustInfo {
	score := 0
	var why []string
	if trustedAuthors[strings.ToLower(t.author)] {
		score += 35
		why = append(why, "znany autor: "+t.author)
	} else {
		why = append(why, "autor spoza listy znanych twórców i kwantyzatorów")
	}
	switch {
	case t.downloads > 100000:
		score += 25
		why = append(why, "bardzo popularny (ponad 100 tys. pobrań)")
	case t.downloads > 10000:
		score += 18
		why = append(why, "popularny (ponad 10 tys. pobrań)")
	case t.downloads > 1000:
		score += 10
		why = append(why, "ponad tysiąc pobrań")
	case t.downloads > 100:
		score += 4
	default:
		why = append(why, "mało pobrań – mało kto go sprawdził")
	}
	switch {
	case t.likes > 500:
		score += 15
	case t.likes > 100:
		score += 10
	case t.likes > 10:
		score += 5
	}
	if !t.created.IsZero() && time.Since(t.created) > 30*24*time.Hour {
		score += 5
	} else if !t.created.IsZero() {
		why = append(why, "opublikowany niedawno (mniej niż miesiąc temu)")
	}
	pickle := 0
	for _, f := range t.files {
		lf := strings.ToLower(f)
		if strings.HasSuffix(lf, ".bin") || strings.HasSuffix(lf, ".pt") || strings.HasSuffix(lf, ".pth") || strings.HasSuffix(lf, ".ckpt") || strings.HasSuffix(lf, ".pkl") {
			pickle++
		}
	}
	if len(t.files) > 0 {
		if pickle == 0 {
			score += 10
			why = append(why, "tylko bezpieczne formaty plików (GGUF / safetensors)")
		} else {
			score -= 20
			why = append(why, fmt.Sprintf("%d plik(ów) w formacie pickle (.bin/.pt/.ckpt) – mogą uruchomić kod przy wczytaniu", pickle))
		}
	}
	if t.license != "" {
		score += 5
	} else {
		why = append(why, "brak podanej licencji")
	}
	if t.haveSecurity {
		if len(t.unsafe) > 0 {
			score -= 60
			why = append(why, "skaner Hugging Face oznaczył pliki jako niebezpieczne: "+strings.Join(t.unsafe, ", "))
		} else if len(t.caution) > 0 {
			score -= 15
			why = append(why, "skaner Hugging Face zaleca ostrożność: "+strings.Join(t.caution, ", "))
		} else if t.scanned {
			score += 5
			why = append(why, "pliki sprawdzone skanerem Hugging Face – bez zastrzeżeń")
		}
	}
	ti := trustInfo{Score: score, Reasons: why}
	switch {
	case score >= 70:
		ti.Level, ti.Label = "trusted", "Zaufany"
	case score >= 45:
		ti.Level, ti.Label = "likely", "Raczej zaufany"
	case score >= 25:
		ti.Level, ti.Label = "caution", "Ostrożnie"
	default:
		ti.Level, ti.Label = "untrusted", "Niezaufany"
	}
	return ti
}

// handleHFInfo – /api/hf/info?repo=: popularność, opinie społeczności (dyskusje), skan bezpieczeństwa, ocena zaufania.
func (a *App) handleHFInfo(w http.ResponseWriter, r *http.Request) {
	repo := strings.Trim(r.URL.Query().Get("repo"), "/")
	if !validRepo(repo) {
		httpErr(w, 400, "zła nazwa repozytorium")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	var m struct {
		ID           string    `json:"id"`
		Author       string    `json:"author"`
		Downloads    int64     `json:"downloads"`
		DownloadsAll int64     `json:"downloadsAllTime"`
		Likes        int64     `json:"likes"`
		CreatedAt    time.Time `json:"createdAt"`
		LastModified time.Time `json:"lastModified"`
		Pipeline     string    `json:"pipeline_tag"`
		Tags         []string  `json:"tags"`
		Gated        any       `json:"gated"`
		CardData     struct {
			License any `json:"license"`
		} `json:"cardData"`
		Siblings []struct {
			Name string `json:"rfilename"`
		} `json:"siblings"`
		Security *struct {
			ScansDone       bool `json:"scansDone"`
			FilesWithIssues []struct {
				Path  string `json:"path"`
				Level string `json:"level"`
			} `json:"filesWithIssues"`
		} `json:"securityRepoStatus"`
	}
	if err := a.hfGet(ctx, hfAPI+"/models/"+repo+"?securityStatus=true&expand[]=downloadsAllTime&expand[]=downloads&expand[]=likes&expand[]=author&expand[]=createdAt&expand[]=lastModified&expand[]=pipeline_tag&expand[]=tags&expand[]=gated&expand[]=cardData&expand[]=siblings&expand[]=securityRepoStatus", &m); err != nil {
		// starsze API bez „expand” – zwykłe zapytanie
		if err2 := a.hfGet(ctx, hfAPI+"/models/"+repo+"?securityStatus=true", &m); err2 != nil {
			httpErr(w, 502, err2.Error())
			return
		}
	}
	if m.Author == "" {
		m.Author = strings.Split(repo, "/")[0]
	}
	in := trustInput{author: m.Author, downloads: m.Downloads, likes: m.Likes, created: m.CreatedAt}
	for _, s := range m.Siblings {
		in.files = append(in.files, s.Name)
	}
	if l := fmt.Sprint(m.CardData.License); m.CardData.License != nil && l != "" {
		in.license = l
	}
	if m.Security != nil {
		in.haveSecurity, in.scanned = true, m.Security.ScansDone
		for _, f := range m.Security.FilesWithIssues {
			if strings.EqualFold(f.Level, "unsafe") {
				in.unsafe = append(in.unsafe, f.Path)
			} else {
				in.caution = append(in.caution, f.Path)
			}
		}
	}
	// opinie społeczności: dyskusje na stronie modelu (Hugging Face nie ma ocen gwiazdkowych)
	var disc struct {
		Count       int `json:"count"`
		Discussions []struct {
			Num    int       `json:"num"`
			Title  string    `json:"title"`
			Status string    `json:"status"`
			PR     bool      `json:"isPullRequest"`
			Date   time.Time `json:"createdAt"`
			Author struct {
				Name string `json:"name"`
			} `json:"author"`
			Comments int `json:"numComments"`
		} `json:"discussions"`
	}
	a.hfGet(ctx, hfAPI+"/models/"+repo+"/discussions", &disc)
	var opinions []map[string]any
	for _, d := range disc.Discussions {
		if d.PR || len(opinions) >= 8 {
			continue
		}
		opinions = append(opinions, map[string]any{"title": d.Title, "status": d.Status, "date": d.Date, "author": d.Author.Name,
			"comments": d.Comments, "url": fmt.Sprintf("https://huggingface.co/%s/discussions/%d", repo, d.Num)})
	}
	writeJSON(w, 200, map[string]any{"repo": repo, "author": m.Author, "downloads": m.Downloads, "downloadsAll": m.DownloadsAll,
		"likes": m.Likes, "created": m.CreatedAt, "updated": m.LastModified, "license": in.license, "pipeline": m.Pipeline,
		"discussions": disc.Count, "opinions": opinions, "security": m.Security, "trust": assessTrust(in), "tags": m.Tags})
}
