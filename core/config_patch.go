package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

// Revision covers out-of-band edits too. Only the digest leaves the device.
func revision(v any) string            { b, _ := json.Marshal(v); return tokenHash(string(b)) }
func settingsVersion(st *State) string { return revision([]any{st.SettingsAt, st.Settings}) }

type configPatch struct {
	Version string                     `json:"version"`
	Changes map[string]json.RawMessage `json:"changes"`
}

func parsePatch(w http.ResponseWriter, r *http.Request) (configPatch, bool) {
	var p configPatch
	if r.Method != "PATCH" {
		httpErr(w, 405, "Użyj PATCH z wersją konfiguracji")
		return p, false
	}
	if readJSON(r, &p) != nil || p.Version == "" || len(p.Changes) == 0 {
		httpErr(w, 400, "Brak wersji lub zmian")
		return p, false
	}
	return p, true
}
func conflict(w http.ResponseWriter) {
	httpErr(w, 409, "Konfiguracja została zmieniona. Odśwież formularz i ponów zmianę.")
}
func mergeFields[T any](base T, p configPatch) (T, error) {
	var out T
	b, _ := json.Marshal(base)
	if err := json.Unmarshal(b, &out); err != nil {
		return out, err
	}
	// Maps are complete values at a changed field; do not resurrect deleted entries.
	for k, v := range p.Changes {
		if k == "" || k[0] < 'a' || k[0] > 'z' {
			return out, fmt.Errorf("Nieznane pole")
		}
		if string(v) == "null" {
			return out, fmt.Errorf("Puste pole %s", k)
		}
		if k == "compute" {
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(v, &fields); err != nil {
				return out, err
			}
			if _, exists := fields["percent"]; exists {
				if st, ok := any(&out).(*Settings); ok {
					st.Compute.Percent = nil
				}
			}
		}
		data, _ := json.Marshal(map[string]json.RawMessage{k: v})
		if k == "fallbacks" || k == "modelReplicas" || k == "modelSources" || k == "modelPurposes" || k == "updateSilent" {
			clear, _ := json.Marshal(map[string]any{k: nil})
			json.Unmarshal(clear, &out)

		}
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&out); err != nil {
			return out, err
		}
	}
	return out, nil
}
func changeSummary(before, after any) string {
	flat := func(v any) map[string]string {
		b, _ := json.Marshal(v)
		var m map[string]any
		json.Unmarshal(b, &m)
		out := map[string]string{}
		for k, x := range m {
			if k == "timings" || k == "llama" || k == "limits" || k == "compute" || k == "modelCluster" || k == "dirs" || k == "web" {
				if sub, ok := x.(map[string]any); ok {
					for n, y := range sub {
						b, _ := json.Marshal(y)
						out[k+"."+n] = string(b)
					}
					continue
				}
			}
			b, _ := json.Marshal(x)
			out[k] = string(b)
		}
		return out
	}
	a, b := flat(before), flat(after)
	keys := map[string]bool{}
	for k := range a {
		keys[k] = true
	}
	for k := range b {
		keys[k] = true
	}
	var lines []string
	for k := range keys {
		if a[k] == b[k] {
			continue
		}
		switch k {
		case "clusterKey", "nodeId", "linkedModels", "bench":
			continue
		case "clusterName", "name", "lang", "logLevel", "autoJoin", "defaultModel", "modelCluster.model", "modelCluster.enabled", "modelCluster.force", "modelCluster.head", "compute.mode", "compute.percent", "transport", "transportRpc", "updateChannel", "signActions", "localAccess", "outputPolicy", "limits.mode", "limits.role", "llama.kvCache", "web.enabled":
		default:
			scalar := func(x string) bool {
				return x == "" || x == "true" || x == "false" || strings.Trim(x, "0123456789.-") == ""
			}
			if !scalar(a[k]) || !scalar(b[k]) {
				lines = append(lines, k+" (wartości ukryte)")
				continue
			}
		}
		lines = append(lines, fmt.Sprintf("%s: %s → %s", k, firstNonEmpty(a[k], "—"), firstNonEmpty(b[k], "—")))
	}
	sort.Strings(lines)
	return strings.Join(lines, ", ")
}
func coordinatorPanel(a *App, r *http.Request) bool {
	return a.cl.IsLeader() && fromThisDevice(r) && r.Header.Get("X-Swarm-Node") == ""
}
func denyConfig(w http.ResponseWriter, r *http.Request) {
	if r.Body != nil && r.ContentLength > 0 && r.ContentLength <= 65536 {
		_, _ = io.Copy(io.Discard, r.Body)
	}
	httpErr(w, 403, "Ustawienia zmienisz tylko na urządzeniu koordynatora")
}

// A forwarded write must match a pending request on the current coordinator.
// Neither the shared cluster key nor an asserted node header alone grants it.
func configTicket(id string, r *http.Request, b []byte) string {
	return revision([]string{id, r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:], r.Header.Get("X-Swarm-User"), r.Header.Get("X-Swarm-Role"), string(b)})
}
func (a *App) confirmConfig(w http.ResponseWriter, r *http.Request) {
	var ticket string
	if !a.cl.IsLeader() || readJSON(r, &ticket) != nil {
		denyConfig(w, r)
		return
	}
	_, ok := a.pendingConfig.LoadAndDelete(ticket)
	writeJSON(w, 200, ok)
}
func patchBody(r *http.Request) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r.Body, (8<<20)+1))
	r.Body.Close()
	if len(b) > 8<<20 {
		return nil, fmt.Errorf("Zbyt duża konfiguracja")
	}
	r.Body = io.NopCloser(bytes.NewReader(b))
	return b, err
}
func (a *App) allowDeviceConfig(r *http.Request) bool {
	if coordinatorPanel(a, r) {
		return true
	}
	addr, self := a.cl.LeaderHTTP(0)
	if self || addr == "" || r.Header.Get("X-Swarm-Node") != "1" || !keyOK(r, a.cfg.Snapshot().ClusterKey) {
		return false
	}
	b, e := patchBody(r)
	if e != nil {
		return false
	}
	var ok bool
	e = callJSON(r.Context(), "POST", "http://"+addr+"/internal/config-confirm", a.cfg.Snapshot().ClusterKey, configTicket(a.self.ID, r, b), &ok, 3*time.Second)
	current, local := a.cl.LeaderHTTP(0)
	return e == nil && ok && !local && current == addr
}
