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

// statusAliveWindow – a device counts as alive in the tray status if it reported this recently.
const statusAliveWindow = 20 * time.Second

// swarmCounts – numbers shown in the tray status, collected in one pass over the state.
type swarmCounts struct {
	alive, total, running, queued, wake int
	leaderName, update                  string
	events                              []trayEvent
	silentWanted                        bool // coordinator wants to update this device without asking
}

// handleLocalStatus – a short status for the tray icon / phone notification (this device only).
func (a *App) handleLocalStatus(w http.ResponseWriter, r *http.Request) {
	since, _ := time.Parse(time.RFC3339Nano, r.URL.Query().Get("since"))
	cfg := a.cfg.Snapshot()
	info := a.cl.Info()
	reports := a.cl.Reports()
	out := map[string]any{"version": appVersion, "build": appBuild, "setup": cfg.SetupDone, "name": cfg.Name,
		"cluster": cfg.ClusterName, "gated": gate.active.Load(), "now": time.Now()}
	L := a.deviceLang()
	if !cfg.SetupDone {
		out["line"] = trText(L, "I am THE SWARM – urządzenie poza rojem")
		out["lang"] = L
		writeJSON(w, 200, out)
		return
	}
	c := a.swarmCounts(reports, info.LeaderID, since)
	role := "członek roju"
	if info.Role == "leader" {
		role = "koordynator"
	}
	dev := deviceSummary(reports[a.self.ID])
	line := fmt.Sprintf("Rój „%s” · %s · %d/%d urządz.", cfg.ClusterName, role, c.alive, c.total)
	jobs := fmt.Sprintf("Zadania: %d w toku, %d w kolejce", c.running, c.queued)
	if gate.active.Load() {
		line = "Czeka na zgodę na dołączenie do roju „" + cfg.ClusterName + "”"
	}
	tooltip := statusTooltip(line, jobs, dev, c.update, c.wake)
	out["role"], out["leader"], out["alive"], out["total"] = role, c.leaderName, c.alive, c.total
	out["running"], out["queued"], out["update"], out["wake"] = c.running, c.queued, c.update, c.wake
	// język urządzenia: każda linia osobno (wzorce z katalogu tłumaczeń)
	for i := range c.events {
		c.events[i].Title, c.events[i].Text = trText(L, c.events[i].Title), trText(L, c.events[i].Text)
	}
	out["lang"], out["device"] = L, trText(L, dev)
	out["line"], out["jobs"], out["tooltip"], out["events"] = trText(L, line), trText(L, jobs), trLines(L, tooltip), c.events
	if o := a.updateOffer(); o != nil { // „zapytaj o instalację” – aplikacja pokazuje pytanie
		out["askUpdate"] = map[string]string{"tag": o.Tag, "name": o.Name}
	}
	// koordynator chce aktualizować to urządzenie bez pytania, a Android nie ma zgody na instalowanie – jednorazowa prośba
	if c.silentWanted && a.ag.upd.silentCaps() == "permission" {
		out["askInstallPermission"] = true
	}
	out["panel"] = "http://127.0.0.1:" + fmt.Sprint(cfg.HTTPPort)
	writeJSON(w, 200, out)
}

// swarmCounts – devices, jobs, join requests, available update and notifications since `since`
// (jobs ordered from this device that ended, errors and important events).
func (a *App) swarmCounts(reports map[string]*Report, leaderID string, since time.Time) swarmCounts {
	var c swarmCounts
	a.cl.View(func(s *State) {
		c.total = len(s.Nodes)
		for id := range s.Nodes {
			if rp := reports[id]; rp != nil && time.Since(rp.ReceivedAt) < statusAliveWindow {
				c.alive++
			}
		}
		c.leaderName = s.nodeName(leaderID)
		for _, j := range s.Jobs {
			switch j.Status {
			case "running":
				c.running++
			case "queued", "paused":
				c.queued++
			}
			// gotowe zadania zlecone z tego urządzenia
			if !since.IsZero() && j.Origin == a.self.ID && j.Updated.After(since) && (j.Status == "done" || j.Status == "failed") {
				t, lv := "Zadanie gotowe", "ok"
				if j.Status == "failed" {
					t, lv = "Zadanie nieudane", "error"
				}
				c.events = append(c.events, trayEvent{T: j.Updated, Level: lv, Title: t, Text: j.Title})
			}
		}
		for _, wr := range s.WakeRequests {
			if wr.Status == "pending" {
				c.wake++
			}
		}
		if rel := s.channelRelease(); rel != nil {
			if rp := reports[a.self.ID]; rp != nil && rp.Update.Available != "" {
				c.update = rel.Tag
			}
		}
		if !since.IsZero() {
			for _, e := range s.Events {
				if e.T.After(since) && importantEvent(e) {
					c.events = append(c.events, trayEvent{T: e.T, Level: e.Level, Title: "Rój „" + s.Settings.ClusterName + "”", Text: e.Text})
				}
			}
		}
		c.silentWanted = s.Settings.UpdateSilent[a.self.ID]
	})
	return c
}

// importantEvent – errors and events with a notification keyword are shown as notifications.
func importantEvent(e Event) bool {
	if e.Level == "error" {
		return true
	}
	for _, k := range notifyKeywords {
		if strings.Contains(e.Text, k) {
			return true
		}
	}
	return false
}

// deviceSummary – „CPU 12% · RAM 40% · 45°C · bateria 80% · model: …” for this device.
func deviceSummary(me *Report) string {
	if me == nil {
		return ""
	}
	m := me.Metrics
	parts := []string{}
	if m.CPUPercent >= 0 {
		label := "CPU"
		if m.CPUScope == "swarm" {
			label = "CPU SWARM"
		} else if m.CPUScope == "core" {
			label = "CPU SWARM Core"
		}
		parts = append(parts, fmt.Sprintf("%s %.0f%%", label, m.CPUPercent))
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
	return strings.Join(parts, " · ")
}

func statusTooltip(line, jobs, dev, update string, wake int) string {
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
	return tooltip
}

// trLines – translates each line of a multi-line text separately.
func trLines(lang, s string) string {
	p := strings.Split(s, "\n")
	for i := range p {
		p[i] = trText(lang, p[i])
	}
	return strings.Join(p, "\n")
}
