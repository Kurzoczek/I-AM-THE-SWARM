package main

// Kilka modeli w jednym zadaniu.
//
//  swarm-auto  – rój sam dobiera model do zadania (obraz → model wizyjny, kod → model do kodu,
//                reszta → czat). Gdy wiadomość ma obrazy, a najlepszy model tekstowy ich nie widzi,
//                najpierw model multimodalny opisuje obrazy, potem model tekstowy odpowiada.
//  /v1/swarm/multi – to samo pytanie do kilku modeli naraz (na różnych urządzeniach),
//                odpowiedzi obok siebie i – opcjonalnie – jedna połączona odpowiedź.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

var reCodeAsk = regexp.MustCompile("(?i)(```|\\bkod\\w*|\\bfunkcj\\w*|\\bskrypt\\w*|python|javascript|typescript|golang|\\bjava\\b|kotlin|c\\+\\+|\\bsql\\b|regex|bash|kompil|stack ?trace|exception|traceback|\\bbug\\w*|refaktor|\\bapi\\b)")

// lastUserText / hasImages – analiza wiadomości w formacie OpenAI.
func lastUserText(body map[string]any) string {
	msgs, _ := body["messages"].([]any)
	for i := len(msgs) - 1; i >= 0; i-- {
		m, _ := msgs[i].(map[string]any)
		if m["role"] != "user" {
			continue
		}
		switch c := m["content"].(type) {
		case string:
			return c
		case []any:
			var sb strings.Builder
			for _, p := range c {
				if pm, ok := p.(map[string]any); ok && pm["type"] == "text" {
					sb.WriteString(fmt.Sprint(pm["text"]))
				}
			}
			return sb.String()
		}
	}
	return ""
}

func hasImages(body map[string]any) bool {
	msgs, _ := body["messages"].([]any)
	for _, x := range msgs {
		m, _ := x.(map[string]any)
		if parts, ok := m["content"].([]any); ok {
			for _, p := range parts {
				if pm, ok := p.(map[string]any); ok && (pm["type"] == "image_url" || pm["type"] == "input_image") {
					return true
				}
			}
		}
	}
	return false
}

// lastUserHasImage – czy OSTATNIA wiadomość użytkownika zawiera obraz (nie tylko historia rozmowy).
func lastUserHasImage(body map[string]any) bool {
	msgs, _ := body["messages"].([]any)
	for i := len(msgs) - 1; i >= 0; i-- {
		m, _ := msgs[i].(map[string]any)
		if m["role"] != "user" {
			continue
		}
		if parts, ok := m["content"].([]any); ok {
			for _, p := range parts {
				if pm, ok := p.(map[string]any); ok && (pm["type"] == "image_url" || pm["type"] == "input_image") {
					return true
				}
			}
		}
		return false // liczy się tylko najnowsza wiadomość użytkownika
	}
	return false
}

// stripImages – usuwa obrazy ze wszystkich wiadomości, zostawiając tekst. Dla modelu tekstowego,
// żeby obrazy z wcześniejszych wiadomości nie blokowały czatu tekstowego (model bez mmproj je odrzuca).
func stripImages(body map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range body {
		out[k] = v
	}
	msgs, _ := body["messages"].([]any)
	nm := make([]any, 0, len(msgs))
	for _, x := range msgs {
		m, ok := x.(map[string]any)
		if !ok {
			nm = append(nm, x)
			continue
		}
		parts, ok := m["content"].([]any)
		if !ok {
			nm = append(nm, x) // treść tekstowa (string) – bez zmian
			continue
		}
		kept := make([]any, 0, len(parts))
		for _, p := range parts {
			if pm, ok := p.(map[string]any); ok && (pm["type"] == "image_url" || pm["type"] == "input_image") {
				continue // pomiń obraz
			}
			kept = append(kept, p)
		}
		nmsg := map[string]any{}
		for k, v := range m {
			nmsg[k] = v
		}
		if len(kept) == 0 {
			nmsg["content"] = "" // wiadomość była samym obrazem – zostaje pusta tura
		} else {
			nmsg["content"] = kept
		}
		nm = append(nm, nmsg)
	}
	out["messages"] = nm
	return out
}

// autoPurpose – do czego potrzebny jest model.
func autoPurpose(body map[string]any) string {
	if hasImages(body) {
		return "vision"
	}
	if reCodeAsk.MatchString(lastUserText(body)) {
		return "code"
	}
	return "chat"
}

// visionPipeline – obrazy opisuje model multimodalny, a odpowiada mocniejszy model tekstowy.
// Zwraca nowe treści wiadomości (obrazy zastąpione opisem) i nazwę modelu, który opisał obrazy.
func (a *App) visionPipeline(ctx context.Context, body map[string]any) (map[string]any, string, error) {
	desc := map[string]any{
		"model": "swarm-vision",
		"messages": []any{
			map[string]any{"role": "system", "content": "Describe in detail every image in the user's message: what it shows, the text in the image (transcribe it), numbers, charts, details important for the question. Do not answer the question – only describe the images. Write in the language of the user's message."},
			lastUserMessage(body),
		},
	}
	res, err := a.swarmChat(ctx, desc, nil)
	if err != nil {
		return nil, "", err
	}
	out := map[string]any{}
	for k, v := range body {
		out[k] = v
	}
	msgs, _ := body["messages"].([]any)
	var nm []any
	for _, x := range msgs {
		m, _ := x.(map[string]any)
		parts, ok := m["content"].([]any)
		if !ok {
			nm = append(nm, x)
			continue
		}
		var sb strings.Builder
		for _, p := range parts {
			pm, _ := p.(map[string]any)
			if pm["type"] == "text" {
				sb.WriteString(fmt.Sprint(pm["text"]))
			}
		}
		sb.WriteString("\n\n[Description of the attached images – prepared by model " + res.Model + "]\n" + res.Text)
		cp := map[string]any{}
		for k, v := range m {
			cp[k] = v
		}
		cp["content"] = sb.String()
		nm = append(nm, cp)
	}
	out["messages"] = nm
	return out, res.Model, nil
}

func lastUserMessage(body map[string]any) any {
	msgs, _ := body["messages"].([]any)
	for i := len(msgs) - 1; i >= 0; i-- {
		if m, _ := msgs[i].(map[string]any); m["role"] == "user" {
			return m
		}
	}
	return map[string]any{"role": "user", "content": ""}
}

// resolveAuto – „swarm-auto”: wybór modelu (i ewentualnie łańcuch dwóch modeli) przed zleceniem.
func (a *App) resolveAuto(ctx context.Context, body map[string]any) (map[string]any, string) {
	p := autoPurpose(body)
	note := ""
	if p == "vision" {
		// czy rój ma mocniejszy model tekstowy niż modele wizyjne? wtedy łańcuch: opis → odpowiedź
		if bestText, bestVision := a.bestModelSizes(); bestText > bestVision*13/10 && bestVision > 0 {
			if nb, vm, err := a.visionPipeline(ctx, body); err == nil {
				body, p = nb, "chat"
				if reCodeAsk.MatchString(lastUserText(body)) {
					p = "code"
				}
				note = "obrazy opisał " + vm
			}
		}
	}
	body["model"] = "swarm-" + p
	return body, note
}

// bestModelSizes – największy model tekstowy i największy wizyjny dostępny w roju.
func (a *App) bestModelSizes() (text, vision int64) {
	var over map[string][]string
	a.cl.View(func(s *State) { over = s.Settings.ModelPurposes })
	for _, r := range a.cl.Reports() {
		if time.Since(r.ReceivedAt) > 20*time.Second {
			continue
		}
		for _, m := range r.Models {
			ps := modelPurposes(m.Name, over)
			if m.Vision || hasPurpose(ps, "vision") {
				if m.Size > vision {
					vision = m.Size
				}
			} else if hasPurpose(ps, "chat") && m.Size > text {
				text = m.Size
			}
		}
	}
	return
}

// ---------- kilka modeli naraz ----------

type multiAnswer struct {
	Model string  `json:"model"`
	Asked string  `json:"asked"`
	Node  string  `json:"node,omitempty"`
	Text  string  `json:"text"`
	Error string  `json:"error,omitempty"`
	Sec   float64 `json:"seconds"`
}

// handleMulti – POST /v1/swarm/multi {models:[...], messages:[...], combine:"model"|""}
func (a *App) handleMulti(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Models   []string       `json:"models"`
		Messages []any          `json:"messages"`
		Combine  string         `json:"combine"`
		Swarm    map[string]any `json:"swarm"`
	}
	if err := readJSON(r, &q); err != nil || len(q.Messages) == 0 {
		httpErr(w, 400, "podaj models i messages")
		return
	}
	if len(q.Models) < 2 {
		q.Models = []string{"swarm-chat", "swarm-code"}
	}
	if len(q.Models) > 6 {
		q.Models = q.Models[:6]
	}
	ctx := withPolicy(r)
	out := make([]multiAnswer, len(q.Models))
	var wg sync.WaitGroup
	for i, m := range q.Models {
		wg.Add(1)
		go func(i int, m string) {
			defer wg.Done()
			t0 := time.Now()
			body := map[string]any{"model": m, "messages": q.Messages}
			if q.Swarm != nil {
				body["swarm"] = q.Swarm
			}
			addChatResponseLanguage(body, a.deviceLang())
			res, err := a.swarmChat(ctx, body, nil)
			out[i] = multiAnswer{Asked: m, Model: m, Sec: time.Since(t0).Seconds()}
			if err != nil {
				out[i].Error = err.Error()
				return
			}
			out[i].Model, out[i].Node, out[i].Text = res.Model, res.Node, res.Text
		}(i, m)
	}
	wg.Wait()
	resp := map[string]any{"object": "swarm.multi", "answers": out}
	if q.Combine != "" {
		var sb strings.Builder
		sb.WriteString("User question:\n" + lastUserText(map[string]any{"messages": q.Messages}) + "\n\nAnswers of different models:\n")
		ok := 0
		for i, x := range out {
			if x.Error == "" {
				ok++
				sb.WriteString(fmt.Sprintf("\n--- Answer %d (%s) ---\n%s\n", i+1, x.Model, x.Text))
			}
		}
		if ok >= 2 {
			body := map[string]any{"model": q.Combine, "messages": []any{
				map[string]any{"role": "system", "content": "Compare the answers of several models to the same question. Write one best answer: combine the accurate parts, fix mistakes, point out where the models disagreed. Answer in the language of the question."},
				map[string]any{"role": "user", "content": sb.String()},
			}}
			if q.Swarm != nil {
				body["swarm"] = q.Swarm
			}
			addChatResponseLanguage(body, a.deviceLang())
			res, err := a.swarmChat(ctx, body, nil)
			if err == nil {
				resp["combined"] = map[string]any{"model": res.Model, "text": res.Text}
			} else {
				resp["combinedError"] = err.Error()
			}
		}
	}
	b, _ := json.Marshal(resp)
	w.Header().Set("Content-Type", "application/json")
	w.Write(b)
}

// visionSupport – czy model rozumie obrazy (vis) i czy w ogóle jest konkretnym modelem (known).
// Modele wirtualne („auto”, „swarm-…”) nie są „known” – rój sam dobierze model multimodalny.
func (a *App) visionSupport(model string) (vis, known bool) {
	if model == "" || model == "auto" || strings.HasPrefix(model, "swarm-") || strings.HasPrefix(model, "auto:") {
		return model == "swarm-vision" && a.anyVisionModel(), false
	}
	for _, rep := range a.cl.Reports() {
		for _, m := range rep.Models {
			if m.Name == model {
				known = true
				if m.Vision || m.Source != "local" {
					return true, true
				}
			}
		}
	}
	return false, known
}

// anyVisionModel – czy któreś działające urządzenie ma model z projektorem obrazu.
func (a *App) anyVisionModel() bool {
	for _, rep := range a.cl.Reports() {
		if time.Since(rep.ReceivedAt) > time.Minute {
			continue
		}
		for _, m := range rep.Models {
			if m.Vision {
				return true
			}
		}
	}
	return false
}
