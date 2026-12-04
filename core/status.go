package main

// Krótki stan roju dla ikony w zasobniku (Windows, Linux) i powiadomienia (Android):
// podpowiedź po najechaniu kursorem, tekst powiadomienia i zdarzenia do pokazania jako dymki.

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

type trayEvent struct {
	T     time.Time `json:"t"`
	Level string    `json:"level"`
	Title string    `json:"title"`
	Text  string    `json:"text"`
}

// ważne zdarzenia, o których warto powiadomić (reszta tylko w zakładce Zdarzenia)
var notifyKeywords = []string{"prosi o zgodę", "Dostępne wydanie", "Zaktualizowano", "dołączyło", "rozłączone",
	"Koordynatorem jest teraz", "Połączono roje", "nieudana", "Przejęcie awaryjne", "Odnaleziono plik"}

func (a *App) handleLocalStatus(w http.ResponseWriter, r *http.Request) {
	since, _ := time.Parse(time.RFC3339Nano, r.URL.Query().Get("since"))
	cfg := a.cfg.Snapshot()
	info := a.cl.Info()
	reports := a.cl.Reports()
	out := map[string]any{"version": appVersion, "build": appBuild, "setup": cfg.SetupDone, "name": cfg.Name,
		"cluster": cfg.ClusterName, "gated": gate.active.Load(), "now": time.Now()}
	if !cfg.SetupDone {
		out["line"] = trText(a.deviceLang(), "I am THE SWARM – urządzenie poza rojem")
		out["lang"] = a.deviceLang()
		writeJSON(w, 200, out)
		return
	}
	alive, total, running, queued, wake := 0, 0, 0, 0, 0
	leaderName := ""
	var events []trayEvent
	var update string
	a.cl.View(func(s *State) {
		total = len(s.Nodes)
		for id := range s.Nodes {
			if rp := reports[id]; rp != nil && time.Since(rp.ReceivedAt) < 20*time.Second {
				alive++
			}
		}
		leaderName = s.nodeName(info.LeaderID)
		for _, j := range s.Jobs {
			switch j.Status {
			case "running":
				running++
			case "queued", "paused":
				queued++
			}
			// gotowe zadania zlecone z tego urządzenia
			if !since.IsZero() && j.Origin == a.self.ID && j.Updated.After(since) && (j.Status == "done" || j.Status == "failed") {
				t := "Zadanie gotowe"
				lv := "ok"
				if j.Status == "failed" {
					t, lv = "Zadanie nieudane", "error"
				}
				events = append(events, trayEvent{T: j.Updated, Level: lv, Title: t, Text: j.Title})
			}
		}
		for _, wr := range s.WakeRequests {
			if wr.Status == "pending" {
				wake++
			}
		}
		if rel := s.channelRelease(); rel != nil {
			if rp := reports[a.self.ID]; rp != nil && rp.Update.Available != "" {
				update = rel.Tag
			}
		}
		if !since.IsZero() {
			for _, e := range s.Events {
				if !e.T.After(since) {
					continue
				}
				imp := e.Level == "error"
				for _, k := range notifyKeywords {
					if strings.Contains(e.Text, k) {
						imp = true
					}
				}
				if imp {
					events = append(events, trayEvent{T: e.T, Level: e.Level, Title: "Rój „" + s.Settings.ClusterName + "”", Text: e.Text})
				}
			}
		}
	})
	role := "członek roju"
	if info.Role == "leader" {
		role = "koordynator"
	}
	me := reports[a.self.ID]
	dev := ""
	if me != nil {
		m := me.Metrics
		parts := []string{}
		if m.CPUPercent >= 0 {
			parts = append(parts, fmt.Sprintf("CPU %.0f%%", m.CPUPercent))
		}
		if m.RAMTotal > 0 {
			parts = append(parts, fmt.Sprintf("RAM %.0f%%", 100*float64(m.RAMTotal-m.RAMAvail)/float64(m.RAMTotal)))
		}
		if m.TempC > 0 {
			parts = append(parts, fmt.Sprintf("%.0f°C", m.TempC))
		}
		if m.Battery >= 0 {
			parts = append(parts, fmt.Sprintf("bateria %d%%", m.Battery))
		}
		if me.LoadedModel != "" {
			parts = append(parts, "model: "+me.LoadedModel)
		}
		if !me.Accepting && me.Reason != "" {
			parts = append(parts, "⏸ "+me.Reason)
		}
		dev = strings.Join(parts, " · ")
	}
	line := fmt.Sprintf("Rój „%s” · %s · %d/%d urządz.", cfg.ClusterName, role, alive, total)
	jobs := fmt.Sprintf("Zadania: %d w toku, %d w kolejce", running, queued)
	if gate.active.Load() {
		line = "Czeka na zgodę na dołączenie do roju „" + cfg.ClusterName + "”"
	}
	tooltip := "I am THE SWARM\n" + line + "\n" + jobs
	if dev != "" {
		tooltip += "\n" + dev
	}
	if update != "" {
		tooltip += "\n⬆ Dostępna wersja " + update
	}
	if wake > 0 {
		tooltip += fmt.Sprintf("\n📶 Prośby o dołączenie: %d", wake)
	}
	out["role"], out["leader"], out["alive"], out["total"] = role, leaderName, alive, total
	out["running"], out["queued"], out["device"], out["update"], out["wake"] = running, queued, dev, update, wake
	// język urządzenia: każda linia osobno (wzorce z katalogu tłumaczeń)
	L := a.deviceLang()
	trLines := func(s string) string {
		p := strings.Split(s, "\n")
		for i := range p {
			p[i] = trText(L, p[i])
		}
		return strings.Join(p, "\n")
	}
	for i := range events {
		events[i].Title, events[i].Text = trText(L, events[i].Title), trText(L, events[i].Text)
	}
	line, jobs, tooltip, dev = trText(L, line), trText(L, jobs), trLines(tooltip), trText(L, dev)
	out["lang"], out["device"] = L, dev
	out["line"], out["jobs"], out["tooltip"], out["events"] = line, jobs, tooltip, events
	if o := a.updateOffer(); o != nil { // „zapytaj o instalację” – aplikacja pokazuje pytanie
		out["askUpdate"] = map[string]string{"tag": o.Tag, "name": o.Name}
	}
	// koordynator chce aktualizować to urządzenie bez pytania, a Android nie ma zgody na instalowanie – jednorazowa prośba
	silentWanted := false
	a.cl.View(func(s *State) { silentWanted = s.Settings.UpdateSilent[a.self.ID] })
	if silentWanted && a.ag.upd.silentCaps() == "permission" {
		out["askInstallPermission"] = true
	}
	out["panel"] = "http://127.0.0.1:" + fmt.Sprint(cfg.HTTPPort)
	writeJSON(w, 200, out)
}
