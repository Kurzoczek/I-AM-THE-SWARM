package main

// Zdalne zarządzanie urządzeniami roju (z panelu dowolnego urządzenia, wg uprawnień):
//   restart aplikacji, wstrzymanie / wznowienie pracy, zamknięcie aplikacji, podgląd dziennika,
//   przekazanie roli koordynatora, wybudzenie (Wake-on-LAN), usunięcie z roju.

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Kody wyjścia rozumiane przez aplikacje na Androida/Windows i usługę systemd.
const (
	exitRestart = 75 // uruchom ponownie (bez pytania o zgodę)
	exitQuit    = 64 // zamknij aplikację, nie uruchamiaj ponownie
)

// ---------- dziennik w pamięci (podgląd zdalny) ----------

type logRing struct {
	mu    sync.Mutex
	lines []string
}

var ring = &logRing{}

func (l *logRing) Write(b []byte) (int, error) {
	os.Stderr.Write(b)
	appLog.write(string(b))
	l.mu.Lock()
	for _, s := range strings.Split(strings.TrimRight(string(b), "\n"), "\n") {
		l.lines = append(l.lines, s)
	}
	if len(l.lines) > 800 {
		l.lines = l.lines[len(l.lines)-800:]
	}
	l.mu.Unlock()
	return len(b), nil
}

func (l *logRing) tail(n int) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if n <= 0 || n > len(l.lines) {
		n = len(l.lines)
	}
	return append([]string(nil), l.lines[len(l.lines)-n:]...)
}

func init() { log.SetOutput(ring) }

// ---------- działania na tym urządzeniu: /api/local/manage ----------

func skipGateMarker(dataDir string) string { return filepath.Join(dataDir, "restart-no-gate") }

func (a *App) handleManage(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		n := 300
		fmt.Sscanf(r.URL.Query().Get("lines"), "%d", &n)
		writeJSON(w, 200, map[string]any{"log": ring.tail(n), "version": appVersion, "started": a.started,
			"platform": platformName(), "paused": a.cfg.Snapshot().Paused})
		return
	}
	var q struct{ Action string }
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	who := r.Header.Get("X-Swarm-User")
	switch q.Action {
	case "pause", "resume":
		a.cfg.Update(func(c *Config) { c.Paused = q.Action == "pause" })
		go a.ag.adapt()
		logf("Praca %s zdalnie (%s)", map[bool]string{true: "wstrzymana", false: "wznowiona"}[q.Action == "pause"], who)
		writeJSON(w, 200, map[string]any{"ok": true})
	case "restart", "quit":
		code := exitRestart
		if q.Action == "quit" {
			code = exitQuit
			logf("Zamykanie aplikacji na polecenie %s", who)
		} else {
			os.WriteFile(skipGateMarker(a.dataDir), []byte(time.Now().Format(time.RFC3339)), 0o644)
			logf("Ponowne uruchomienie na polecenie %s", who)
		}
		writeJSON(w, 200, map[string]any{"ok": true})
		go func() {
			time.Sleep(700 * time.Millisecond)
			if code == exitRestart {
				a.restartKeep(code, true, "keep") // model w pamięci i usługi działają dalej
			}
			a.shutdownAll()
			markCleanExit()
			os.Exit(code)
		}()
	case "restart-services":
		n := a.ag.svc.RestartAll()
		logf("Usługi uruchomione ponownie na polecenie %s (%d)", who, n)
		writeJSON(w, 200, map[string]any{"ok": true, "count": n})
	default:
		httpErr(w, 400, "akcja: pause | resume | restart | restart-services | quit")
	}
}

// skipGate – po zdalnym restarcie nie pytamy ponownie o zgodę na dołączenie.
func skipGate(dataDir string) bool {
	p := skipGateMarker(dataDir)
	st, err := os.Stat(p)
	if err != nil {
		return false
	}
	os.Remove(p)
	return time.Since(st.ModTime()) < 3*time.Minute
}

// ---------- działania koordynatora: /api/nodes/<id> ----------

func (a *App) handleNodeAction2(w http.ResponseWriter, r *http.Request) {
	id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/nodes/"), "/")
	if r.Method == "DELETE" {
		a.handleNodeAction(w, r)
		return
	}
	var q struct{ Action string }
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	switch q.Action {
	case "lead": // przekazanie roli koordynatora
		ok := false
		if id == a.self.ID {
			ok = true
		} else {
			a.cl.Apply(func(st *State) {
				if st.Nodes[id] != nil && !st.isVoter(id) {
					st.Voters = append(st.Voters, id)
				}
				st.addEvent("info", "Przekazywanie roli koordynatora: "+st.nodeName(id)+" ("+r.Header.Get("X-Swarm-User")+")")
			})
			time.Sleep(1500 * time.Millisecond)
			ok = a.cl.TransferTo(id)
		}
		if !ok {
			httpErr(w, 409, "Nie udało się przekazać roli (urządzenie niedostępne albo nie może być koordynatorem)")
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	case "wol": // wybudzenie wyłączonego komputera
		var mac, name string
		a.cl.View(func(s *State) {
			if n := s.Nodes[id]; n != nil {
				mac, name = n.MAC, n.Name
			}
		})
		if mac == "" {
			httpErr(w, 400, "Nie znam adresu sprzętowego (MAC) tego urządzenia")
			return
		}
		if err := sendWOL(mac); err != nil {
			httpErr(w, 500, err.Error())
			return
		}
		a.cl.Apply(func(st *State) { st.addEvent("info", "Wysłano sygnał wybudzenia (Wake-on-LAN) do "+name) })
		writeJSON(w, 200, map[string]any{"ok": true})
	default:
		httpErr(w, 400, "akcja: lead | wol")
	}
}

func sendWOL(mac string) error {
	hw, err := net.ParseMAC(mac)
	if err != nil {
		return err
	}
	pkt := make([]byte, 6, 102)
	for i := range pkt {
		pkt[i] = 0xff
	}
	for i := 0; i < 16; i++ {
		pkt = append(pkt, hw...)
	}
	for _, b := range broadcastAddrs() {
		for _, port := range []int{9, 7} {
			if c, err := net.Dial("udp4", fmt.Sprintf("%s:%d", b, port)); err == nil {
				c.Write(pkt)
				c.Close()
			}
		}
	}
	return nil
}

// localMAC – adres sprzętowy interfejsu, przez który urządzenie jest w sieci roju.
func localMAC() string {
	host, _, _ := net.SplitHostPort(selfHTTP())
	ifs, _ := net.Interfaces()
	for _, ifc := range ifs {
		addrs, _ := ifc.Addrs()
		for _, ad := range addrs {
			if ipn, ok := ad.(*net.IPNet); ok && ipn.IP.String() == host && len(ifc.HardwareAddr) == 6 {
				return ifc.HardwareAddr.String()
			}
		}
	}
	return ""
}
