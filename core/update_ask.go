package main

// Pytanie o instalację aktualizacji (ustawienie „Nowa wersja: zapytaj o instalację”).
// Każde urządzenie pyta swojego użytkownika: Android – powiadomienie z przyciskami,
// Windows – okno z pytaniem, Linux – powiadomienie pulpitu, macOS – okno systemowe,
// a w panelu – pasek z przyciskami. Odpowiedź: zainstaluj teraz / później (24 h) / pomiń tę wersję.

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type updateAsk struct {
	Tag   string    `json:"tag"`
	Until time.Time `json:"until,omitempty"` // „później” – nie pytaj do tej chwili
	Skip  bool      `json:"skip,omitempty"`  // „pomiń tę wersję”
}

func (a *App) askFile() string { return filepath.Join(a.dataDir, "aktualizacja-pytanie.json") }

func (a *App) loadAsk() updateAsk {
	var q updateAsk
	if b, err := os.ReadFile(a.askFile()); err == nil {
		json.Unmarshal(b, &q)
	}
	return q
}

func (a *App) saveAsk(q updateAsk) {
	b, _ := json.Marshal(q)
	os.WriteFile(a.askFile(), b, 0o600)
}

// updateOffer – wydanie, o którego instalację trzeba teraz zapytać na tym urządzeniu (albo nil).
func (a *App) updateOffer() *Release {
	var rel *Release
	mode := ""
	silent := false
	a.cl.View(func(s *State) {
		rel, mode, silent = s.channelRelease(), s.Settings.UpdateAuto, s.Settings.UpdateSilent[a.self.ID]
	})
	if mode != "ask" || silent || rel == nil || !a.ag.upd.newer(rel) { // „bez pytania” – zainstaluje koordynator
		return nil
	}
	a.ag.upd.mu.Lock()
	busy := a.ag.upd.busy
	a.ag.upd.mu.Unlock()
	if busy {
		return nil
	}
	q := a.loadAsk()
	if q.Tag == rel.Tag && (q.Skip || time.Now().Before(q.Until)) {
		return nil
	}
	return rel
}

// answerUpdate – odpowiedź użytkownika: install | later | skip.
func (a *App) answerUpdate(action string) {
	var rel *Release
	a.cl.View(func(s *State) { rel = s.channelRelease() })
	if rel == nil {
		return
	}
	switch action {
	case "later":
		a.saveAsk(updateAsk{Tag: rel.Tag, Until: time.Now().Add(24 * time.Hour)})
		logf("Aktualizacja %s – przypomnę za 24 h", rel.Tag)
	case "skip":
		a.saveAsk(updateAsk{Tag: rel.Tag, Skip: true})
		logf("Aktualizacja %s – pominięta", rel.Tag)
	default:
		os.Remove(a.askFile())
		go a.ag.upd.install(a)
	}
}

func (a *App) handleLocalUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var q struct{ Action string }
		readJSON(r, &q)
		a.answerUpdate(q.Action)
	}
	var rel *Release
	a.cl.View(func(s *State) { rel = s.channelRelease() })
	st := a.ag.upd.status(rel)
	out := map[string]any{"status": st}
	b, _ := json.Marshal(st)
	json.Unmarshal(b, &out) // zgodność: pola stanu na najwyższym poziomie
	if o := a.updateOffer(); o != nil {
		out["ask"] = map[string]string{"tag": o.Tag, "name": o.Name}
	}
	writeJSON(w, 200, out)
}

// desktopUpdateAsk – Linux (powiadomienie z przyciskami) i macOS (okno): pytanie o instalację.
// Aplikacje Android i Windows pytają same (na podstawie /api/local/status).
func (a *App) desktopUpdateAsk() {
	if os.Getenv("SWARM_SHELL") != "" || isAndroid() || (runtime.GOOS != "linux" && runtime.GOOS != "darwin") {
		return
	}
	asked := map[string]time.Time{}
	for range time.Tick(time.Minute) {
		rel := a.updateOffer()
		if rel == nil || time.Since(asked[rel.Tag]) < 6*time.Hour {
			continue
		}
		asked[rel.Tag] = time.Now()
		act := askDesktop("I am THE SWARM – nowa wersja "+rel.Tag,
			"Zainstalować aktualizację na tym komputerze? Bieżące zadania zostaną najpierw dokończone, modele i usługi działają dalej (zmienisz to w panelu: Urządzenia → Aktualizacje).")
		if act != "" {
			a.answerUpdate(act)
		}
	}
}

// askDesktop – pytanie z przyciskami: install | later | skip; "" = brak odpowiedzi.
func askDesktop(title, body string) string {
	title, body = L(title), L(body)
	bInstall, bLater, bSkip := L("Zainstaluj"), L("Później"), L("Pomiń tę wersję")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()
	if runtime.GOOS == "darwin" {
		script := `display dialog "` + strings.ReplaceAll(body, `"`, "'") + `" with title "` + strings.ReplaceAll(title, `"`, "'") +
			`" buttons {"` + bSkip + `", "` + bLater + `", "` + bInstall + `"} default button "` + bInstall + `" giving up after 1800`
		out, err := exec.CommandContext(ctx, "osascript", "-e", script).Output()
		if err != nil {
			return ""
		}
		switch s := string(out); {
		case strings.Contains(s, bInstall):
			return "install"
		case strings.Contains(s, bLater):
			return "later"
		case strings.Contains(s, bSkip):
			return "skip"
		}
		return ""
	}
	bin, err := exec.LookPath("notify-send")
	if err != nil {
		return ""
	}
	out, err := exec.CommandContext(ctx, bin, "--app-name=I am THE SWARM", "--icon=iamtheswarm", "--urgency=normal",
		"--action=install="+bInstall, "--action=later="+bLater, "--action=skip="+bSkip, "--wait", title, body).Output()
	if err != nil {
		return ""
	}
	switch act := strings.TrimSpace(string(out)); act {
	case "install", "later", "skip":
		return act
	}
	return ""
}
