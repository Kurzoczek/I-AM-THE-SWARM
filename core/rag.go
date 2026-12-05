package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type RAGEntry struct {
	ID      string    `json:"id"`
	Text    string    `json:"text"`
	Source  string    `json:"source,omitempty"`
	Created int64     `json:"created"`
	Vector  []float64 `json:"vector,omitempty"`
}

func randomHex(bytes int) string {
	b := make([]byte, bytes)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

var sensitivePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(?:password|passwd|secret|token|api[_ -]?key|cluster[_ -]?key)\b\s*[:=]\s*\S+`),
	regexp.MustCompile(`(?i)\b(?:\d[ -]?){13,19}\b`),
	regexp.MustCompile(`(?i)\b\d{2}[ -]?\d{2}[ -]?\d{3}[ -]?\d{3}[ -]?\d{1}\b`),
	regexp.MustCompile(`(?i)\b[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}\b`),
	regexp.MustCompile(`(?i)\b(?:\+?\d{1,3}[ -]?)?(?:\(?\d{2,4}\)?[ -]?)?\d{3}[ -]?\d{3,4}\b`),
	regexp.MustCompile(`(?i)\b(?:\d{1,3}\.){3}\d{1,3}(?:/\d{1,2})?\b`),
	regexp.MustCompile(`(?i)\b\d{11}\b`),
}

// filterSensitiveData redacts credentials and personal data before RAG persistence.
func filterSensitiveData(text string) (string, []string) {
	found := []string{}
	out := text
	names := []string{"credentials", "card/account number", "national identifier", "email", "phone", "IP address", "national identifier"}
	for i, re := range sensitivePatterns {
		if re.MatchString(out) {
			found = append(found, names[i])
			out = re.ReplaceAllString(out, "[REDACTED]")
		}
	}
	return out, found
}

func (a *App) ragPath() string {
	return filepath.Join(a.dataDir, "rag.json")
}

func (a *App) ragLoad() []RAGEntry {
	var out []RAGEntry
	b, err := os.ReadFile(a.ragPath())
	if err == nil {
		_ = json.Unmarshal(b, &out)
	}
	if a.cl != nil {
		a.cl.View(func(s *State) {
			if s.RAG != nil {
				known := map[string]bool{}
				for _, entry := range out {
					known[entry.ID] = true
				}
				for id, entry := range s.RAG {
					if s.RAGDeleted != nil && s.RAGDeleted[id].After(time.Time{}) {
						continue
					}
					if !known[id] && entry != nil {
						out = append(out, *entry)
					}
				}
			}
		})
	}
	return out
}

func (a *App) ragSave(entries []RAGEntry) error {
	b, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	tmp := a.ragPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, a.ragPath()); err != nil {
		return err
	}
	if a.cl != nil {
		a.cl.Apply(func(s *State) {
			if s.RAG == nil {
				s.RAG = map[string]*RAGEntry{}
			}
			if s.RAGDeleted == nil {
				s.RAGDeleted = map[string]time.Time{}
			}
			kept := map[string]bool{}
			for i := range entries {
				cp := entries[i]
				s.RAG[cp.ID] = &cp
				delete(s.RAGDeleted, cp.ID)
				kept[cp.ID] = true
			}
			for id := range s.RAG {
				if !kept[id] {
					delete(s.RAG, id)
					s.RAGDeleted[id] = time.Now()
				}
			}
		})
	}
	return nil
}

func cosine(a, b []float64) float64 {
	if len(a) == 0 || len(b) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, aa, bb float64
	for i := range a {
		dot += a[i] * b[i]
		aa += a[i] * a[i]
		bb += b[i] * b[i]
	}
	if aa == 0 || bb == 0 {
		return 0
	}
	return dot / (math.Sqrt(aa) * math.Sqrt(bb))
}

func (a *App) ragEmbed(ctx context.Context, text string) []float64 {
	vecs, _, err := a.embedVia(ctx, "swarm-embedding", []string{text})
	if err != nil || len(vecs) == 0 {
		return nil
	}
	return vecs[0]
}

func ragFallbackScore(query, text string) float64 {
	q := strings.ToLower(query)
	t := strings.ToLower(text)
	if q == "" || t == "" {
		return 0
	}
	hits := 0
	for _, word := range strings.Fields(q) {
		word = strings.Trim(word, ".,;:!?")
		if len(word) >= 3 && strings.Contains(t, word) {
			hits++
		}
	}
	return float64(hits) / float64(len(strings.Fields(q))+1)
}

func (a *App) findLoRAModel(model string) string {
	cfg := a.cfg.Snapshot()
	found := ""
	_ = filepath.WalkDir(cfg.Dirs.Models, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return nil
		}
		if strings.EqualFold(filepath.Ext(path), ".gguf") {
			name := strings.ToLower(filepath.Base(path))
			if model == "" || strings.Contains(name, strings.ToLower(model)) || found == "" {
				found = path
			}
		}
		return nil
	})
	return found
}

func (a *App) runLoRA(trainer, baseModel, dataset, adapter string) {
	textDataset := strings.TrimSuffix(dataset, ".jsonl") + ".txt"
	entries := a.ragLoad()
	var text strings.Builder
	for _, entry := range entries {
		text.WriteString(entry.Text)
		text.WriteString("\n\n")
	}
	if err := os.WriteFile(textDataset, []byte(text.String()), 0o600); err != nil {
		logf("LoRA: nie udało się przygotować danych treningowych: %v", err)
		return
	}
	args := []string{"-m", baseModel, "--train-data", textDataset, "--lora-fout", adapter}
	cmd := exec.Command(trainer, args...)
	cmd.Env = append(os.Environ(), "LLAMA_LOG_LEVEL=warn")
	out, err := cmd.CombinedOutput()
	if err != nil {
		logf("LoRA: trening nie powiódł się: %v — %s", err, shorten(string(out), 800))
		return
	}
	if _, err := os.Stat(adapter); err != nil {
		logf("LoRA: trener zakończył działanie, ale nie utworzył adaptera: %v", err)
		return
	}
	_ = a.cfg.Update(func(c *Config) { c.LoRAAdapter = adapter })
	logf("LoRA: utworzono adapter %s", adapter)
}

func (a *App) handleLoRA(w http.ResponseWriter, r *http.Request) {
	cfg := a.cfg.Snapshot()
	switch r.Method {
	case "GET":
		trainer := cfg.LoRATrainer
		if trainer == "" {
			trainer = findBinary("llama-finetune", "llama-train", "finetune")
		}
		if trainer != "" {
			_ = a.cfg.Update(func(c *Config) { c.LoRATrainer = trainer })
		}
		writeJSON(w, 200, map[string]any{"enabled": cfg.LoRAEnabled, "model": cfg.LoRAModel, "trainer": trainer, "adapter": cfg.LoRAAdapter, "entries": len(a.ragLoad())})
	case "POST":
		if cfg.RAGPrivate {
			httpErr(w, 403, "Uczenie jest zablokowane, gdy rozmowa jest oznaczona jako prywatna")
			return
		}
		var q struct {
			Model   string `json:"model"`
			Trainer string `json:"trainer"`
		}
		if err := readJSON(r, &q); err != nil {
			httpErr(w, 400, err.Error())
			return
		}
		if q.Model == "" {
			q.Model = cfg.LoRAModel
		}
		if q.Model == "" {
			httpErr(w, 422, "Wybierz model do douczania")
			return
		}
		trainingDir := filepath.Join(a.dataDir, "lora")
		if err := os.MkdirAll(trainingDir, 0o700); err != nil {
			httpErr(w, 500, err.Error())
			return
		}
		dataset := filepath.Join(trainingDir, "dataset.jsonl")
		f, err := os.OpenFile(dataset, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			httpErr(w, 500, err.Error())
			return
		}
		for _, entry := range a.ragLoad() {
			b, _ := json.Marshal(map[string]string{"text": entry.Text})
			_, _ = f.Write(append(b, '\n'))
		}
		_ = f.Close()
		if err := a.cfg.Update(func(c *Config) { c.LoRAEnabled = true; c.LoRAModel = q.Model }); err != nil {
			httpErr(w, 500, err.Error())
			return
		}
		trainer := strings.TrimSpace(q.Trainer)
		if trainer == "" {
			trainer = cfg.LoRATrainer
		}
		if trainer == "" {
			trainer = findBinary("llama-finetune", "llama-train", "finetune")
		}
		status := "prepared"
		adapter := filepath.Join(trainingDir, "adapter.gguf")
		if trainer != "" {
			baseModel := a.findLoRAModel(q.Model)
			if baseModel != "" {
				status = "running"
				go a.runLoRA(trainer, baseModel, dataset, adapter)
			} else {
				status = "prepared_missing_base_model"
			}
		} else {
			status = "prepared_missing_trainer"
		}
		writeJSON(w, 202, map[string]any{"ok": true, "status": status, "model": q.Model, "dataset": dataset, "trainer": trainer, "adapter": adapter})
	default:
		httpErr(w, 405, r.Method)
	}
}

func (a *App) handleRAG(w http.ResponseWriter, r *http.Request) {
	cfg := a.cfg.Snapshot()
	if strings.HasSuffix(r.URL.Path, "/search") {
		if r.Method != "GET" {
			httpErr(w, 405, r.Method)
			return
		}
		query := strings.TrimSpace(r.URL.Query().Get("q"))
		if query == "" {
			writeJSON(w, 200, map[string]any{"entries": []RAGEntry{}, "model": ""})
			return
		}
		queryVector := a.ragEmbed(r.Context(), query)
		type scored struct {
			entry RAGEntry
			score float64
		}
		scoredEntries := []scored{}
		for _, entry := range a.ragLoad() {
			score := ragFallbackScore(query, entry.Text)
			if len(queryVector) > 0 && len(entry.Vector) > 0 {
				score = cosine(queryVector, entry.Vector)
			}
			scoredEntries = append(scoredEntries, scored{entry: entry, score: score})
		}
		sort.Slice(scoredEntries, func(i, j int) bool {
			return scoredEntries[i].score > scoredEntries[j].score
		})
		out := []RAGEntry{}
		for _, item := range scoredEntries {
			if item.score > 0.05 {
				out = append(out, item.entry)
				if len(out) >= 8 {
					break
				}
			}
		}
		writeJSON(w, 200, map[string]any{"entries": out, "model": "swarm-embedding"})
		return
	}
	switch r.Method {
	case "GET":
		writeJSON(w, 200, map[string]any{"enabled": cfg.RAGEnabled, "private": cfg.RAGPrivate, "entries": a.ragLoad()})
	case "POST":
		if cfg.RAGPrivate {
			httpErr(w, 403, "Ta rozmowa jest prywatna – pamięć roju nie zapisuje danych")
			return
		}
		var q struct {
			Text   string `json:"text"`
			Source string `json:"source"`
		}
		if err := readJSON(r, &q); err != nil {
			httpErr(w, 400, err.Error())
			return
		}
		if !cfg.RAGEnabled {
			httpErr(w, 409, "Pamięć roju jest wyłączona")
			return
		}
		filtered, found := filterSensitiveData(q.Text)
		if strings.TrimSpace(filtered) == "" {
			httpErr(w, 422, "Nie zapisano: treść po filtrze jest pusta")
			return
		}
		entry := RAGEntry{
			ID: randomHex(12), Text: filtered, Source: q.Source,
			Created: time.Now().Unix(), Vector: a.ragEmbed(r.Context(), filtered),
		}
		entries := append(a.ragLoad(), entry)
		if err := a.ragSave(entries); err != nil {
			httpErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true, "redacted": found, "entry": entry})
	case "DELETE":
		id := strings.TrimPrefix(r.URL.Path, "/api/local/rag/")
		entries := a.ragLoad()
		kept := entries[:0]
		for _, entry := range entries {
			if id == "" || entry.ID != id {
				kept = append(kept, entry)
			}
		}
		if id == "" {
			kept = nil
		}
		if err := a.ragSave(kept); err != nil {
			httpErr(w, 500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	default:
		httpErr(w, 405, r.Method)
	}
}
