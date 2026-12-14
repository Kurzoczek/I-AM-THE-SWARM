package main

// Tylko do testów (SWARM_TEST=1): symulacja awarii sieci na jednym komputerze –
// urządzenie przestaje rozmawiać z resztą roju (ruch /internal/ w obie strony).

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
)

var testIsolated atomic.Bool

type isolatingRT struct{ base http.RoundTripper }

func (t isolatingRT) RoundTrip(r *http.Request) (*http.Response, error) {
	if toTLS(r) {
		if testIsolated.Load() && strings.HasPrefix(r.URL.Path, "/internal/") && !sameNode(r.URL.Host) {
			return nil, errors.New("test: brak sieci")
		}
		r2, err := rewriteTLS(r)
		if err != nil {
			return nil, err
		}
		tr, err := swarmTLSTransport()
		if err != nil {
			return nil, err
		}
		if os.Getenv("SWARM_TEST") == "1" {
			r2.Header.Set("X-Swarm-From", selfHTTP())
		}
		return tr.RoundTrip(r2)
	}
	if testIsolated.Load() && strings.HasPrefix(r.URL.Path, "/internal/") && !sameNode(r.URL.Host) {
		return nil, errors.New("test: brak sieci")
	}
	if os.Getenv("SWARM_TEST") == "1" {
		r.Header.Set("X-Swarm-From", selfHTTP())
	}
	return t.base.RoundTrip(r)
}

func init() {
	httpClient.Transport = isolatingRT{http.DefaultTransport}
}

func (a *App) testRoutes(mux *http.ServeMux) {
	if os.Getenv("SWARM_TEST") != "1" {
		return
	}
	mux.HandleFunc("/api/local/test-isolate", a.localOnly(func(w http.ResponseWriter, r *http.Request) {
		testIsolated.Store(r.URL.Query().Get("on") == "1")
		writeJSON(w, 200, map[string]any{"isolated": testIsolated.Load()})
	}))
}

func sameNode(host string) bool {
	me := selfHTTP()
	if host == me {
		return true
	}
	i, j := strings.LastIndex(host, ":"), strings.LastIndex(me, ":")
	h := host[:maxInt(i, 0)]
	return i > 0 && j > 0 && host[i:] == me[j:] && (h == "127.0.0.1" || h == "localhost")
}

// testBlocked – przychodzący ruch od innych urządzeń podczas symulowanej awarii.
func testBlocked(r *http.Request) bool {
	return testIsolated.Load() && strings.HasPrefix(r.URL.Path, "/internal/") && r.Header.Get("X-Swarm-From") != selfHTTP()
}

// A local integration run must not discover a production swarm or advertise
// the temporary cluster on the LAN. Scheduling and inference are unchanged.
func localLab() bool { return os.Getenv("SWARM_TEST") == "1" && os.Getenv("SWARM_LOOPBACK") == "1" }
func listenAddr(addr string) string {
	if localLab() {
		return "127.0.0.1" + addr
	}
	return addr
}
