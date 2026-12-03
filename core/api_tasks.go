package main

// API zadań wg przeznaczenia: obrazy, muzyka, wideo, mowa, transkrypcja i dowolne
// zadania. Rój sam wybiera narzędzie (silnik) i urządzenie, które je ma.
//
//   POST /v1/images/generations      – jak OpenAI (prompt, size, n, response_format)
//   POST /v1/audio/speech            – jak OpenAI (input, voice) → plik audio
//   POST /v1/audio/transcriptions    – jak OpenAI (multipart: file, language) → tekst
//   POST /v1/music/generations       – prompt, lyrics, duration → zadanie (asynchronicznie)
//   GET  /v1/music/generations/{id}
//   POST /v1/videos                  – prompt, seconds, size → zadanie (asynchronicznie)
//   GET  /v1/videos/{id}, /v1/videos/{id}/content
//   POST /v1/swarm/tasks             – {purpose|tool, params, wait}
//   GET  /v1/swarm/tasks/{id}
//   GET  /v1/swarm/capabilities      – co rój potrafi teraz (modele i narzędzia wg przeznaczenia)

import (
	"context"
	"encoding/base64"
	"encoding/json"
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

func (a *App) taskRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/v1/images/generations", a.aiAuth(a.handleImages))
	mux.HandleFunc("/v1/audio/speech", a.aiAuth(a.handleSpeech))
	mux.HandleFunc("/v1/audio/transcriptions", a.aiAuth(a.handleTranscriptions))
	mux.HandleFunc("/v1/music/generations", a.aiAuth(a.handlePurposeCreate("music")))
	mux.HandleFunc("/v1/music/generations/", a.aiAuth(a.handleTaskGet))
	mux.HandleFunc("/v1/videos", a.aiAuth(a.handlePurposeCreate("video")))
	mux.HandleFunc("/v1/videos/", a.aiAuth(a.handleTaskGet))
	mux.HandleFunc("/v1/swarm/tasks", a.aiAuth(a.handlePurposeCreate("")))
	mux.HandleFunc("/v1/swarm/tasks/", a.aiAuth(a.handleTaskGet))
	mux.HandleFunc("/v1/swarm/capabilities", a.aiAuth(a.handleCapabilities))
	mux.HandleFunc("/v1/swarm/multi", a.aiAuth(a.handleMulti))
}

// pickTool – narzędzie o danym przeznaczeniu dostępne w roju (lub wskazane z nazwy).
func (a *App) pickTool(purpose, name string) (ToolInfo, error) {
	count := map[string]int{}
	tools := map[string]ToolInfo{}
	for _, r := range a.cl.Reports() {
		if time.Since(r.ReceivedAt) > 20*time.Second {
			continue
		}
		for _, t := range r.Tools {
			if (name != "" && t.Name == name) || (name == "" && t.Purpose == purpose) {
				count[t.Name]++
				tools[t.Name] = t
			}
		}
	}
	best, bc := "", 0
	for n, c := range count {
		if c > bc || (c == bc && n < best) {
			best, bc = n, c
		}
	}
	if best == "" {
		if name != "" {
			return ToolInfo{}, fmt.Errorf("żadne dostępne urządzenie nie ma narzędzia %q", name)
		}
		return ToolInfo{}, fmt.Errorf("w roju nie ma narzędzia do: %s (dodaj je w panelu: Urządzenia → Ustawienia → Narzędzia)", purposeName(purpose))
	}
	return tools[best], nil
}

func purposeName(p string) string {
	m := map[string]string{"image": "obrazów", "music": "muzyki", "video": "wideo", "speech": "mowy (TTS)", "transcription": "transkrypcji", "other": "innych zadań"}
	if v, ok := m[p]; ok {
		return v
	}
	return p
}

func paramString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		if x == float64(int64(x)) {
			return fmt.Sprint(int64(x))
		}
		return fmt.Sprint(x)
	case bool:
		return fmt.Sprint(x)
	case nil:
		return ""
	default:
		b, _ := json.Marshal(x)
		return string(b)
	}
}

// createToolTask – zlecenie zadania narzędzia (przez koordynatora).
func (a *App) createToolTask(purpose, toolName string, params map[string]string, saveTo string) (*Job, ToolInfo, error) {
	return a.createToolTaskP(purpose, toolName, params, saveTo, false, 0)
}

func (a *App) createToolTaskP(purpose, toolName string, params map[string]string, saveTo string, strict bool, wait int) (*Job, ToolInfo, error) {
	t, err := a.pickTool(purpose, toolName)
	if err != nil {
		return nil, t, err
	}
	title := firstNonEmpty(t.Title, t.Name)
	if p := params["prompt"]; p != "" {
		title += ": " + shorten(p, 50)
	}
	var job Job
	err = a.cl.forwardJSON("/api/jobs", createJobReq{Kind: "tool", Tool: t.Name, Title: title, Params: params, Origin: a.self.ID, SaveTo: firstNonEmpty(saveTo, "worker"), Strict: strict, WaitSec: wait}, &job)
	return &job, t, err
}

// waitJob – czeka na zakończenie zadania (odczyt z replikowanego stanu).
func (a *App) waitJob(ctx context.Context, id string, timeout time.Duration) (Job, error) {
	sub := a.cl.Subscribe()
	defer a.cl.Unsubscribe(sub)
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		var j Job
		ok := false
		a.cl.View(func(s *State) {
			if x := s.Jobs[id]; x != nil {
				j, ok = *x, true
			}
		})
		if ok {
			switch j.Status {
			case "done":
				return j, nil
			case "failed":
				return j, fmt.Errorf("%s", firstNonEmpty(j.Error, "zadanie nieudane"))
			case "cancelled":
				return j, fmt.Errorf("anulowano")
			}
		}
		select {
		case <-ctx.Done():
			return j, ctx.Err()
		case <-sub:
		case <-time.After(time.Second):
		}
	}
	return Job{}, fmt.Errorf("przekroczono czas oczekiwania – sprawdź zadanie później")
}

func (a *App) fileURL(r *http.Request, fid string) string {
	host := r.Host
	if host == "" {
		host = selfHTTP()
	}
	return fmt.Sprintf("http://%s/api/files/%s/view?key=%s", host, fid, url.QueryEscape(keyFromRequest(r)))
}

// readFileBytes – zawartość pliku z roju (lokalnie albo z urządzenia, które go ma).
func (a *App) readFileBytes(ctx context.Context, fid string) ([]byte, string, error) {
	fe, addr, ok := a.ag.fileSource(fid)
	if !ok {
		return nil, "", fmt.Errorf("brak pliku")
	}
	if addr == "self" {
		b, err := os.ReadFile(fe.Paths[a.self.ID])
		return b, fe.Name, err
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", "http://"+addr+"/internal/file/"+fid, nil)
	req.Header.Set("Authorization", "Bearer "+a.cfg.Snapshot().ClusterKey)
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 2<<30))
	return b, fe.Name, err
}

func (a *App) jobFiles(j Job) []FileEntry {
	var out []FileEntry
	a.cl.View(func(s *State) {
		for _, fid := range j.Files {
			if f := s.Files[fid]; f != nil {
				out = append(out, *f)
			}
		}
	})
	return out
}

// ---------- obrazy (zgodne z OpenAI) ----------

func (a *App) handleImages(w http.ResponseWriter, r *http.Request) {
	var q map[string]any
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, "zły JSON")
		return
	}
	params := map[string]string{}
	for k, v := range q {
		params[k] = paramString(v)
	}
	if sz := params["size"]; strings.Contains(sz, "x") {
		p := strings.SplitN(sz, "x", 2)
		params["width"], params["height"] = p[0], p[1]
	}
	tool, _ := q["tool"].(string)
	job, _, err := a.createToolTask("image", tool, params, "")
	if err != nil {
		httpErr(w, 503, err.Error())
		return
	}
	j, err := a.waitJob(r.Context(), job.ID, 30*time.Minute)
	if err != nil {
		httpErr(w, 500, err.Error())
		return
	}
	b64 := paramString(q["response_format"]) == "b64_json"
	var data []any
	for _, f := range a.jobFiles(j) {
		item := map[string]any{"revised_prompt": params["prompt"]}
		if b64 {
			b, _, err := a.readFileBytes(r.Context(), f.ID)
			if err == nil {
				item["b64_json"] = base64.StdEncoding.EncodeToString(b)
			}
		} else {
			item["url"] = a.fileURL(r, f.ID)
		}
		data = append(data, item)
	}
	writeJSON(w, 200, map[string]any{"created": time.Now().Unix(), "data": data, "swarm": map[string]any{"job": j.ID, "node": a.nodeNameOf(j.Node)}})
}

// ---------- mowa (TTS) ----------

func (a *App) handleSpeech(w http.ResponseWriter, r *http.Request) {
	var q map[string]any
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, "zły JSON")
		return
	}
	params := map[string]string{}
	for k, v := range q {
		params[k] = paramString(v)
	}
	params["text"] = params["input"]
	params["prompt"] = params["input"]
	tool, _ := q["tool"].(string)
	job, _, err := a.createToolTask("speech", tool, params, "")
	if err != nil {
		httpErr(w, 503, err.Error())
		return
	}
	j, err := a.waitJob(r.Context(), job.ID, 15*time.Minute)
	if err != nil {
		httpErr(w, 500, err.Error())
		return
	}
	files := a.jobFiles(j)
	if len(files) == 0 {
		httpErr(w, 500, "narzędzie nie utworzyło pliku audio")
		return
	}
	b, name, err := a.readFileBytes(r.Context(), files[0].ID)
	if err != nil {
		httpErr(w, 500, err.Error())
		return
	}
	ct := map[string]string{".mp3": "audio/mpeg", ".wav": "audio/wav", ".ogg": "audio/ogg", ".flac": "audio/flac", ".opus": "audio/opus"}[strings.ToLower(filepath.Ext(name))]
	w.Header().Set("Content-Type", firstNonEmpty(ct, "application/octet-stream"))
	w.Write(b)
}

// ---------- transkrypcja ----------

func (a *App) handleTranscriptions(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(256 << 20); err != nil {
		httpErr(w, 400, "oczekiwano multipart/form-data z polem file")
		return
	}
	f, hdr, err := r.FormFile("file")
	if err != nil {
		httpErr(w, 400, "brak pliku")
		return
	}
	defer f.Close()
	dir := filepath.Join(a.cfg.Snapshot().Dirs.Downloads, "Wgrane")
	os.MkdirAll(dir, 0o755)
	dst := uniquePath(filepath.Join(dir, safeName(hdr.Filename)))
	out, err := os.Create(dst)
	if err != nil {
		httpErr(w, 500, err.Error())
		return
	}
	n, _ := io.Copy(out, f)
	out.Close()
	var reg struct {
		ID string `json:"id"`
	}
	if err := a.cl.forwardJSON("/internal/file-add", map[string]any{"name": filepath.Base(dst), "size": n, "node": a.self.ID, "path": dst, "kind": "upload"}, &reg); err != nil {
		httpErr(w, 503, err.Error())
		return
	}
	params := map[string]string{"audio": reg.ID, "input": reg.ID, "file": reg.ID}
	for k, v := range r.MultipartForm.Value {
		if len(v) > 0 && k != "file" {
			params[k] = v[0]
		}
	}
	if params["language"] != "" {
		params["lang"] = params["language"]
	}
	job, _, err := a.createToolTask("transcription", r.FormValue("tool"), params, "")
	if err != nil {
		httpErr(w, 503, err.Error())
		return
	}
	j, err := a.waitJob(r.Context(), job.ID, 60*time.Minute)
	if err != nil {
		httpErr(w, 500, err.Error())
		return
	}
	text := ""
	for _, fe := range a.jobFiles(j) {
		if strings.HasSuffix(strings.ToLower(fe.Name), ".txt") {
			if b, _, err := a.readFileBytes(r.Context(), fe.ID); err == nil {
				text = strings.TrimSpace(string(b))
				break
			}
		}
	}
	writeJSON(w, 200, map[string]any{"text": text, "swarm": map[string]any{"job": j.ID}})
}

// ---------- zadania asynchroniczne: muzyka, wideo, dowolne ----------

func (a *App) handlePurposeCreate(defPurpose string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			httpErr(w, 405, "POST")
			return
		}
		var q map[string]any
		if err := readJSON(r, &q); err != nil {
			httpErr(w, 400, "zły JSON")
			return
		}
		purpose := firstNonEmpty(paramString(q["purpose"]), defPurpose)
		tool := paramString(q["tool"])
		params := map[string]string{}
		src := q
		if p, ok := q["params"].(map[string]any); ok {
			src = p
		}
		for k, v := range src {
			params[k] = paramString(v)
		}
		if s := params["seconds"]; s != "" && params["duration"] == "" {
			params["duration"] = s
		}
		if purpose == "" && tool == "" {
			httpErr(w, 400, "podaj purpose (image, music, video, speech, transcription) albo tool")
			return
		}
		strict, wait := requestPolicy(r, q)
		delete(params, "swarm")
		job, t, err := a.createToolTaskP(purpose, tool, params, paramString(q["save_to"]), strict, wait)
		if err != nil {
			httpErr(w, 503, err.Error())
			return
		}
		if b, _ := q["wait"].(bool); b {
			j, err := a.waitJob(r.Context(), job.ID, 3*time.Hour)
			if err != nil {
				httpErr(w, 500, err.Error())
				return
			}
			writeJSON(w, 200, a.taskJSON(r, j))
			return
		}
		writeJSON(w, 202, map[string]any{"id": job.ID, "object": "swarm.task", "status": "queued", "tool": t.Name, "purpose": firstNonEmpty(purpose, t.Purpose)})
	}
}

func (a *App) taskJSON(r *http.Request, j Job) map[string]any {
	var files []any
	for _, f := range a.jobFiles(j) {
		files = append(files, map[string]any{"id": f.ID, "name": f.Name, "size": f.Size, "url": a.fileURL(r, f.ID)})
	}
	st := map[string]string{"queued": "queued", "paused": "queued", "running": "in_progress", "done": "completed", "failed": "failed", "cancelled": "cancelled"}[j.Status]
	var nodeName string
	a.cl.View(func(s *State) { nodeName = s.nodeName(j.Node) })
	return map[string]any{"id": j.ID, "object": "swarm.task", "status": st, "progress": j.Progress, "tool": j.Tool,
		"node": nodeName, "note": j.Note, "error": j.Error, "result": j.Result, "files": files, "created_at": j.Created.Unix()}
}

func (a *App) handleTaskGet(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(r.URL.Path, "/")
	parts := strings.Split(path, "/")
	var id, action string
	for i, p := range parts {
		if p == "generations" || p == "videos" || p == "tasks" {
			if i+1 < len(parts) {
				id = parts[i+1]
			}
			if i+2 < len(parts) {
				action = parts[i+2]
			}
		}
	}
	var j Job
	ok := false
	a.cl.View(func(s *State) {
		if x := s.Jobs[id]; x != nil {
			j, ok = *x, true
		}
	})
	if !ok {
		httpErr(w, 404, "nie ma takiego zadania")
		return
	}
	if r.Method == "DELETE" {
		a.cl.forwardJSON("/api/jobs/"+id+"/cancel", map[string]any{}, nil)
		writeJSON(w, 200, map[string]any{"id": id, "deleted": true})
		return
	}
	if action == "content" {
		files := a.jobFiles(j)
		if len(files) == 0 {
			httpErr(w, 404, "zadanie nie ma jeszcze pliku wynikowego")
			return
		}
		a.streamFile(w, r, files[0].ID, true)
		return
	}
	writeJSON(w, 200, a.taskJSON(r, j))
}

// ---------- co rój potrafi ----------

func (a *App) handleCapabilities(w http.ResponseWriter, r *http.Request) {
	var overrides map[string][]string
	a.cl.View(func(s *State) { overrides = s.Settings.ModelPurposes })
	purposes := map[string][]string{}
	add := func(p, what string) {
		for _, x := range purposes[p] {
			if x == what {
				return
			}
		}
		purposes[p] = append(purposes[p], what)
	}
	for _, m := range a.swarmModels() {
		for _, p := range modelPurposes(m.Name, overrides) {
			add(p, "model:"+m.Name)
		}
	}
	for _, rep := range a.cl.Reports() {
		if time.Since(rep.ReceivedAt) > 20*time.Second {
			continue
		}
		for _, t := range rep.Tools {
			add(firstNonEmpty(t.Purpose, "other"), "tool:"+t.Name)
		}
	}
	for _, v := range purposes {
		sort.Strings(v)
	}
	writeJSON(w, 200, map[string]any{"purposes": purposes,
		"virtual_models": []string{"auto", "swarm-auto", "swarm-chat", "swarm-code", "swarm-vision", "swarm-embedding"},
		"endpoints": map[string]string{"chat": "/v1/chat/completions", "image": "/v1/images/generations", "music": "/v1/music/generations",
			"video": "/v1/videos", "speech": "/v1/audio/speech", "transcription": "/v1/audio/transcriptions", "embedding": "/v1/embeddings", "any": "/v1/swarm/tasks"}})
}

func (a *App) nodeNameOf(id string) string {
	var n string
	a.cl.View(func(s *State) { n = s.nodeName(id) })
	return n
}
