package main

// Publiczne API AI roju dla innych aplikacji:
//  - zgodne z OpenAI:  /v1/chat/completions, /v1/completions, /v1/embeddings, /v1/models
//  - zgodne z Ollamą:  /api/chat, /api/generate, /api/tags, /api/show, /api/ps,
//                      /api/version, /api/embed, /api/embeddings
// Opcjonalnie drugi port (domyślnie 11434), na którym rój udaje Ollamę –
// programy obsługujące Ollamę podłączają się bez zmian.
// Zapytania idą przez rój: wybór urządzenia, modele zapasowe, przenoszenie pracy.

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// ---------- uprawnienia API AI ----------

// aiAuth – klucz roju, klucz aplikacji albo (jeśli włączone) dostęp bez klucza z sieci domowej.
func (a *App) aiAuth(h http.HandlerFunc) http.HandlerFunc { return a.aiAuthCore(h, true) }

// aiAuthKeyed – like aiAuth but WITHOUT the keyless open-LAN bypass. Used for file view/download:
// "open the AI to the LAN" must not also hand out the swarm's uploaded files and job outputs to
// anyone on the network. A real API key or a logged-in session is still required.
func (a *App) aiAuthKeyed(h http.HandlerFunc) http.HandlerFunc { return a.aiAuthCore(h, false) }

func (a *App) aiAuthCore(h http.HandlerFunc, allowOpenLAN bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cfg := a.cfg.Snapshot()
		if !cfg.SetupDone {
			httpErr(w, 503, "urządzenie nie jest jeszcze w roju")
			return
		}
		r.Header.Del("X-Swarm-User")
		k := keyFromRequest(r)
		ok := keyOK(r, cfg.ClusterKey)
		if !ok && strings.HasPrefix(k, "sess-") { // panel zalogowanego użytkownika
			if id := a.identity(r); id.Level >= lvlUser {
				ok = true
				r.Header.Set("X-Swarm-User", id.Name)
				r.Header.Set("X-Swarm-Role", id.Role)
			}
		}
		open := false
		a.cl.View(func(s *State) {
			open = s.Settings.APIOpenLAN
			for _, ak := range s.Settings.APIKeys {
				if k != "" && subtle.ConstantTimeCompare([]byte(k), []byte(ak.Key)) == 1 {
					ok = true
					if ak.Strict && r.Header.Get("X-Swarm-Strict") == "" {
						r.Header.Set("X-Swarm-Strict", "1")
					}
					if ak.WaitSec > 0 && r.Header.Get("X-Swarm-Wait") == "" {
						r.Header.Set("X-Swarm-Wait", fmt.Sprint(ak.WaitSec))
					}
				}
			}
		})
		if !ok && allowOpenLAN && open && isPrivateRequest(r) {
			ok = true
		}
		if !ok {
			httpErr(w, 401, "Brak lub zły klucz API (Ustawienia → API w panelu roju)")
			return
		}
		h(w, r)
	}
}

// filesAuth – GET pliku (podgląd/pobranie) wolno też aplikacjom z kluczem API.
func (a *App) filesAuth(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" && (strings.HasSuffix(r.URL.Path, "/view") || strings.HasSuffix(r.URL.Path, "/download")) {
			a.aiAuthKeyed(h)(w, r)
			return
		}
		a.need(lvlUser, h)(w, r)
	}
}

func isPrivateRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast())
}

func (a *App) aiRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/v1/completions", a.aiAuth(a.handleCompletionsLegacy))
	mux.HandleFunc("/v1/embeddings", a.aiAuth(a.handleOpenAIEmbeddings))
	mux.HandleFunc("/api/chat", a.aiAuth(a.handleOllamaChat))
	mux.HandleFunc("/api/generate", a.aiAuth(a.handleOllamaGenerate))
	mux.HandleFunc("/api/tags", a.aiAuth(a.handleOllamaTags))
	mux.HandleFunc("/api/show", a.aiAuth(a.handleOllamaShow))
	mux.HandleFunc("/api/ps", a.aiAuth(a.handleOllamaPs))
	mux.HandleFunc("/api/version", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"version": "0.13.0", "swarm": appVersion})
	})
	mux.HandleFunc("/api/embed", a.aiAuth(a.handleOllamaEmbed))
	mux.HandleFunc("/api/embeddings", a.aiAuth(a.handleOllamaEmbeddingsOld))
	mux.HandleFunc("/api/pull", a.aiAuth(func(w http.ResponseWriter, r *http.Request) {
		httpErr(w, 400, "Modele pobierasz w panelu roju (zakładka Modele)")
	}))
}

// ollamaServer – drugi port zgodny z Ollamą (np. 11434), uruchamiany gdy włączony.
func (a *App) ollamaServerLoop() {
	var srv *http.Server
	cur := 0
	for range time.Tick(3 * time.Second) {
		want := 0
		a.cl.View(func(s *State) { want = s.Settings.OllamaPort })
		if !a.cfg.Snapshot().SetupDone {
			want = 0
		}
		if want == cur {
			continue
		}
		if srv != nil {
			srv.Close()
			srv = nil
		}
		cur = want
		if want == 0 {
			continue
		}
		mux := http.NewServeMux()
		a.aiRoutes(mux)
		a.taskRoutes(mux)
		mux.HandleFunc("/v1/chat/completions", a.aiAuth(a.handleChatCompletions))
		mux.HandleFunc("/v1/models", a.aiAuth(a.handleModels))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("Ollama is running")) })
		s := &http.Server{Addr: fmt.Sprintf(":%d", want), Handler: browserGuard(mux), ReadHeaderTimeout: 15 * time.Second}
		srv = s
		go func() {
			if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				logf("Port zgodny z Ollamą %d niedostępny (%v) – może działa tu prawdziwa Ollama? Zmień port w Ustawieniach → API", want, err)
			}
		}()
		logf("API zgodne z Ollamą na porcie %d", want)
	}
}

// ---------- wspólny przebieg czatu przez rój ----------

type chatResult struct {
	Text, Finish, Model, Node, Job string
	History                        []string
}

// swarmChat – zleca czat rojowi i przekazuje kolejne fragmenty odpowiedzi.
func (a *App) swarmChat(ctx context.Context, body map[string]any, onDelta func(delta, model, node string)) (*chatResult, error) {
	strict, wait := policyFromBody(body)
	if p, ok := ctx.Value(policyKey{}).([2]int); ok {
		strict = strict || p[0] == 1
		if wait == 0 {
			wait = p[1]
		}
	}
	delete(body, "swarm")
	raw, _ := json.Marshal(body)
	model, _ := body["model"].(string)
	var job Job
	if err := a.cl.forwardJSON("/api/jobs", createJobReq{Kind: "chat", Title: chatTitle(body), Model: model, Request: raw, Origin: a.self.ID, Strict: strict, WaitSec: wait}, &job); err != nil {
		return nil, fmt.Errorf("nie udało się zlecić zadania: %v", err)
	}
	sub := a.cl.Subscribe()
	defer a.cl.Unsubscribe(sub)
	sent := 0
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	deadline := time.Now().Add(2 * time.Hour)
	for time.Now().Before(deadline) {
		var j Job
		ok := false
		node := ""
		a.cl.View(func(s *State) {
			if x := s.Jobs[job.ID]; x != nil {
				j, ok, node = *x, true, s.nodeName(x.Node)
			}
		})
		if ok {
			text := j.Partial
			if j.Status == "done" {
				text = j.Result
			}
			if len(text) > sent && onDelta != nil {
				onDelta(text[sent:], j.RunModel, node)
				sent = len(text)
			}
			switch j.Status {
			case "done":
				return &chatResult{Text: j.Result, Finish: j.Finish, Model: j.RunModel, Node: node, Job: j.ID, History: j.History}, nil
			case "failed":
				return nil, fmt.Errorf("%s", j.Error)
			case "cancelled":
				return nil, fmt.Errorf("anulowano")
			}
		}
		select {
		case <-ctx.Done():
			go a.cl.forwardJSON("/api/jobs/"+job.ID+"/cancel", map[string]any{}, nil)
			return nil, ctx.Err()
		case <-sub:
		case <-tick.C:
		}
	}
	return nil, fmt.Errorf("przekroczono czas")
}

// ---------- OpenAI: /v1/completions (starszy format) ----------

func (a *App) handleCompletionsLegacy(w http.ResponseWriter, r *http.Request) {
	var q map[string]any
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, "zły JSON")
		return
	}
	prompt, _ := q["prompt"].(string)
	body := map[string]any{"model": q["model"], "messages": []any{map[string]any{"role": "user", "content": prompt}}}
	addChatResponseLanguage(body, a.deviceLang())
	for _, k := range []string{"temperature", "max_tokens", "top_p", "stop", "seed"} {
		if v, ok := q[k]; ok {
			body[k] = v
		}
	}
	res, err := a.swarmChat(withPolicy(r), body, nil)
	if err != nil {
		httpErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"id": "cmpl-" + res.Job, "object": "text_completion", "created": time.Now().Unix(), "model": res.Model,
		"choices": []any{map[string]any{"index": 0, "text": res.Text, "finish_reason": res.Finish}}})
}

// ---------- embeddingi (bez kolejki – krótkie zapytania) ----------

// pickEmbedNode – urządzenie z danym modelem (lub dowolnym modelem „embed”).
func (a *App) pickEmbedNode(model string) (string, string, error) {
	reports := a.cl.Reports()
	var bestNode, bestModel string
	best := -1.0
	for id, r := range reports {
		if time.Since(r.ReceivedAt) > 20*time.Second || !r.Accepting {
			continue
		}
		for _, m := range r.Models {
			match := m.Name == model
			if model == "" || model == "auto" {
				match = strings.Contains(strings.ToLower(m.Name), "embed")
			}
			if !match {
				continue
			}
			sc := nodeScore(r, m.Loaded, len(r.Running))
			if sc > best {
				best, bestNode, bestModel = sc, id, m.Name
			}
		}
	}
	if bestNode == "" {
		return "", "", fmt.Errorf("żadne dostępne urządzenie nie ma modelu do embeddingów %q", model)
	}
	return bestNode, bestModel, nil
}

func (a *App) embedVia(ctx context.Context, model string, inputs []string) ([][]float64, string, error) {
	node, m, err := a.pickEmbedNode(model)
	if err != nil {
		return nil, "", err
	}
	req := map[string]any{"model": m, "input": inputs}
	var out struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	if node == a.self.ID {
		b, _ := json.Marshal(req)
		res, err := a.localEmbed(ctx, m, b)
		if err != nil {
			return nil, "", err
		}
		json.Unmarshal(res, &out)
	} else {
		var addr string
		a.cl.View(func(s *State) {
			if n := s.Nodes[node]; n != nil {
				addr = n.HTTP
			}
		})
		if err := callJSON(ctx, "POST", "http://"+addr+"/internal/embed", a.cfg.Snapshot().ClusterKey, req, &out, 10*time.Minute); err != nil {
			return nil, "", err
		}
	}
	var vecs [][]float64
	for _, d := range out.Data {
		vecs = append(vecs, d.Embedding)
	}
	return vecs, m, nil
}

// localEmbed – embeddingi na tym urządzeniu (llama-server w trybie --embeddings albo serwer zewnętrzny).
func (a *App) localEmbed(ctx context.Context, model string, body []byte) ([]byte, error) {
	a.ag.mu.Lock()
	threads := a.ag.threads
	a.ag.mu.Unlock()
	base, key, err := a.ag.be.EnsureMode(ctx, model, nil, threads, true, nil)
	if err != nil {
		return nil, err
	}
	req, _ := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(base, "/")+"/v1/embeddings", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("silnik: HTTP %d: %s", resp.StatusCode, shorten(string(b), 300))
	}
	return b, nil
}

func (a *App) handleInternalEmbed(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(io.LimitReader(r.Body, 64<<20))
	var q struct {
		Model string `json:"model"`
	}
	json.Unmarshal(b, &q)
	res, err := a.localEmbed(r.Context(), q.Model, b)
	if err != nil {
		httpErr(w, 500, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(res)
}

func toInputs(v any) []string {
	switch x := v.(type) {
	case string:
		return []string{x}
	case []any:
		var out []string
		for _, e := range x {
			if s, ok := e.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

func (a *App) handleOpenAIEmbeddings(w http.ResponseWriter, r *http.Request) {
	var q map[string]any
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, "zły JSON")
		return
	}
	model, _ := q["model"].(string)
	vecs, m, err := a.embedVia(r.Context(), model, toInputs(q["input"]))
	if err != nil {
		httpErr(w, 500, err.Error())
		return
	}
	var data []any
	for i, v := range vecs {
		data = append(data, map[string]any{"object": "embedding", "index": i, "embedding": v})
	}
	writeJSON(w, 200, map[string]any{"object": "list", "model": m, "data": data})
}

// ---------- Ollama ----------

func ollamaOptions(body map[string]any, opts map[string]any) {
	if opts == nil {
		return
	}
	m := map[string]string{"temperature": "temperature", "top_p": "top_p", "top_k": "top_k", "seed": "seed", "stop": "stop",
		"num_predict": "max_tokens", "repeat_penalty": "repeat_penalty", "presence_penalty": "presence_penalty", "frequency_penalty": "frequency_penalty", "min_p": "min_p"}
	for k, v := range opts {
		if t, ok := m[k]; ok {
			body[t] = v
		}
	}
}

func ollamaMessages(in []any) []any {
	var out []any
	for _, x := range in {
		m, ok := x.(map[string]any)
		if !ok {
			continue
		}
		msg := map[string]any{"role": m["role"], "content": m["content"]}
		if imgs, ok := m["images"].([]any); ok && len(imgs) > 0 {
			parts := []any{map[string]any{"type": "text", "text": m["content"]}}
			for _, im := range imgs {
				if s, ok := im.(string); ok {
					parts = append(parts, map[string]any{"type": "image_url", "image_url": map[string]any{"url": "data:image/png;base64," + s}})
				}
			}
			msg["content"] = parts
		}
		out = append(out, msg)
	}
	return out
}

func languageName(code string) string {
	switch normLang(code) {
	case "pl":
		return "Polish"
	case "en":
		return "English"
	case "zh":
		return "Simplified Chinese"
	case "hi":
		return "Hindi"
	case "es":
		return "Spanish"
	case "fr":
		return "French"
	case "uk":
		return "Ukrainian"
	default:
		return "English"
	}
}

// addChatResponseLanguage adds the application language as a default answer language.
// An explicit language request from the user takes precedence.
func addChatResponseLanguage(body map[string]any, defaultLang string) {
	code := normLang(defaultLang)
	if swarm, ok := body["swarm"].(map[string]any); ok {
		if requested := normLang(fmt.Sprint(swarm["lang"])); requested != "" {
			code = requested
		}
	}
	if code == "" {
		code = "en"
	}
	instruction := fmt.Sprintf("Answer in %s by default, because it is the language selected in the application. If the user explicitly asks for another language in the current conversation, answer in the explicitly requested language instead.", languageName(code))
	messages, _ := body["messages"].([]any)
	inserted := false
	for _, item := range messages {
		message, ok := item.(map[string]any)
		if ok && message["role"] == "system" {
			if text, ok := message["content"].(string); ok {
				message["content"] = instruction + "\n\n" + text
				inserted = true
			}
			break
		}
	}
	if !inserted {
		body["messages"] = append([]any{map[string]any{"role": "system", "content": instruction}}, messages...)
	}
}

type ndjson struct {
	w  http.ResponseWriter
	f  http.Flusher
	mu sync.Mutex
}

func newNDJSON(w http.ResponseWriter) *ndjson {
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.WriteHeader(200)
	f, _ := w.(http.Flusher)
	return &ndjson{w: w, f: f}
}

func (n *ndjson) send(v any) {
	n.mu.Lock()
	defer n.mu.Unlock()
	b, _ := json.Marshal(v)
	n.w.Write(append(b, '\n'))
	if n.f != nil {
		n.f.Flush()
	}
}

func boolDefault(v any, d bool) bool {
	if b, ok := v.(bool); ok {
		return b
	}
	return d
}

func (a *App) ollamaRun(w http.ResponseWriter, r *http.Request, body map[string]any, stream bool, isChat bool) {
	reqModel, _ := body["model"].(string)
	start := time.Now()
	var out *ndjson
	if stream {
		out = newNDJSON(w)
	}
	piece := func(delta, model string) map[string]any {
		x := map[string]any{"model": firstNonEmpty(model, reqModel), "created_at": time.Now().UTC().Format(time.RFC3339Nano), "done": false}
		if isChat {
			x["message"] = map[string]any{"role": "assistant", "content": delta}
		} else {
			x["response"] = delta
		}
		return x
	}
	res, err := a.swarmChat(withPolicy(r), body, func(delta, model, node string) {
		if stream {
			out.send(piece(delta, model))
		}
	})
	if err != nil {
		if stream {
			out.send(map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	final := piece("", res.Model)
	if !stream {
		final = piece(res.Text, res.Model)
	}
	reason := res.Finish
	if reason == "" {
		reason = "stop"
	}
	final["done"], final["done_reason"] = true, reason
	final["total_duration"] = time.Since(start).Nanoseconds()
	final["eval_count"] = len(strings.Fields(res.Text))
	final["swarm"] = map[string]any{"node": res.Node, "job": res.Job}
	if !isChat {
		final["context"] = []int{}
	}
	if stream {
		out.send(final)
		return
	}
	writeJSON(w, 200, final)
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func (a *App) handleOllamaChat(w http.ResponseWriter, r *http.Request) {
	var q map[string]any
	if err := readJSON(r, &q); err != nil {
		writeJSON(w, 400, map[string]any{"error": "zły JSON"})
		return
	}
	msgs, _ := q["messages"].([]any)
	body := map[string]any{"model": q["model"], "messages": ollamaMessages(msgs)}
	addChatResponseLanguage(body, a.deviceLang())
	opts, _ := q["options"].(map[string]any)
	ollamaOptions(body, opts)
	if f, ok := q["format"].(string); ok && f == "json" {
		body["response_format"] = map[string]any{"type": "json_object"}
	}
	a.ollamaRun(w, r, body, boolDefault(q["stream"], true), true)
}

func (a *App) handleOllamaGenerate(w http.ResponseWriter, r *http.Request) {
	var q map[string]any
	if err := readJSON(r, &q); err != nil {
		writeJSON(w, 400, map[string]any{"error": "zły JSON"})
		return
	}
	prompt, _ := q["prompt"].(string)
	if prompt == "" {
		// zapytanie „załaduj model” bez treści
		writeJSON(w, 200, map[string]any{"model": q["model"], "created_at": time.Now().UTC().Format(time.RFC3339Nano), "response": "", "done": true, "done_reason": "load"})
		return
	}
	var msgs []any
	if sys, ok := q["system"].(string); ok && sys != "" {
		msgs = append(msgs, map[string]any{"role": "system", "content": sys})
	}
	user := map[string]any{"role": "user", "content": prompt}
	if imgs, ok := q["images"].([]any); ok {
		user["images"] = imgs
	}
	msgs = append(msgs, user)
	body := map[string]any{"model": q["model"], "messages": ollamaMessages(msgs)}
	addChatResponseLanguage(body, a.deviceLang())
	opts, _ := q["options"].(map[string]any)
	ollamaOptions(body, opts)
	a.ollamaRun(w, r, body, boolDefault(q["stream"], true), false)
}

func (a *App) swarmModels() []ModelInfo {
	seen := map[string]ModelInfo{}
	for _, rep := range a.cl.Reports() {
		if time.Since(rep.ReceivedAt) > 20*time.Second {
			continue
		}
		for _, m := range rep.Models {
			if x, ok := seen[m.Name]; !ok || m.Loaded && !x.Loaded {
				seen[m.Name] = m
			}
		}
	}
	var out []ModelInfo
	for _, m := range seen {
		out = append(out, m)
	}
	return out
}

func ollamaModelEntry(m ModelInfo) map[string]any {
	return map[string]any{"name": m.Name, "model": m.Name, "modified_at": time.Now().UTC().Format(time.RFC3339), "size": m.Size,
		"digest": fmt.Sprintf("%x", []byte(m.Name)), "details": map[string]any{"format": "gguf", "family": "swarm", "parameter_size": "", "quantization_level": ""}}
}

func (a *App) handleOllamaTags(w http.ResponseWriter, r *http.Request) {
	list := []any{ollamaModelEntry(ModelInfo{Name: "auto"})}
	for _, m := range a.swarmModels() {
		list = append(list, ollamaModelEntry(m))
	}
	writeJSON(w, 200, map[string]any{"models": list})
}

func (a *App) handleOllamaPs(w http.ResponseWriter, r *http.Request) {
	var list []any
	for _, m := range a.swarmModels() {
		if m.Loaded {
			e := ollamaModelEntry(m)
			e["size_vram"] = 0
			e["expires_at"] = time.Now().Add(10 * time.Minute).UTC().Format(time.RFC3339)
			list = append(list, e)
		}
	}
	writeJSON(w, 200, map[string]any{"models": list})
}

func (a *App) handleOllamaShow(w http.ResponseWriter, r *http.Request) {
	var q map[string]any
	readJSON(r, &q)
	name, _ := q["model"].(string)
	if name == "" {
		name, _ = q["name"].(string)
	}
	caps := []string{"completion"}
	if strings.Contains(strings.ToLower(name), "embed") {
		caps = []string{"embedding"}
	}
	writeJSON(w, 200, map[string]any{"modelfile": "", "parameters": "", "template": "", "license": "",
		"details": map[string]any{"format": "gguf", "family": "swarm"}, "model_info": map[string]any{}, "capabilities": caps})
}

func (a *App) handleOllamaEmbed(w http.ResponseWriter, r *http.Request) {
	var q map[string]any
	if err := readJSON(r, &q); err != nil {
		writeJSON(w, 400, map[string]any{"error": "zły JSON"})
		return
	}
	model, _ := q["model"].(string)
	vecs, m, err := a.embedVia(r.Context(), model, toInputs(q["input"]))
	if err != nil {
		writeJSON(w, 500, map[string]any{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"model": m, "embeddings": vecs})
}

func (a *App) handleOllamaEmbeddingsOld(w http.ResponseWriter, r *http.Request) {
	var q map[string]any
	if err := readJSON(r, &q); err != nil {
		writeJSON(w, 400, map[string]any{"error": "zły JSON"})
		return
	}
	model, _ := q["model"].(string)
	prompt, _ := q["prompt"].(string)
	vecs, _, err := a.embedVia(r.Context(), model, []string{prompt})
	if err != nil || len(vecs) == 0 {
		msg := "brak wyniku"
		if err != nil {
			msg = err.Error()
		}
		writeJSON(w, 500, map[string]any{"error": msg})
		return
	}
	writeJSON(w, 200, map[string]any{"embedding": vecs[0]})
}

// ---------- polityka: tylko pełny model / czas czekania ----------

type policyKey struct{}

// policyFromBody – pole "swarm": {"strict": true, "wait": 120} w treści żądania.
func policyFromBody(body map[string]any) (bool, int) {
	sw, _ := body["swarm"].(map[string]any)
	if sw == nil {
		return false, 0
	}
	strict, _ := sw["strict"].(bool)
	wait := 0
	if v, ok := sw["wait"].(float64); ok {
		wait = int(v)
	}
	return strict, wait
}

// requestPolicy – z treści, nagłówków (X-Swarm-Strict, X-Swarm-Wait) i polityki klucza API.
func requestPolicy(r *http.Request, body map[string]any) (bool, int) {
	strict, wait := policyFromBody(body)
	if h := r.Header.Get("X-Swarm-Strict"); h == "1" || strings.EqualFold(h, "true") {
		strict = true
	}
	if wait == 0 {
		fmt.Sscanf(r.Header.Get("X-Swarm-Wait"), "%d", &wait)
	}
	return strict, wait
}

// withPolicy – przekazanie polityki do swarmChat przez kontekst żądania.
func withPolicy(r *http.Request) context.Context {
	strict, wait := requestPolicy(r, nil)
	s := 0
	if strict {
		s = 1
	}
	return context.WithValue(r.Context(), policyKey{}, [2]int{s, wait})
}
