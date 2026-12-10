package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func secReq(method, host, remote string, hdr map[string]string) *http.Request {
	r := httptest.NewRequest(method, "http://"+host+"/api/users", nil)
	r.Host, r.RemoteAddr = host, remote
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	return r
}

func TestBrowserGuardBlocksCrossSite(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	h := browserGuard(ok)
	cases := []struct {
		name   string
		method string
		hdr    map[string]string
		want   int
	}{
		{"program without browser headers", "POST", nil, 200},
		{"panel, same origin", "POST", map[string]string{"Origin": "http://127.0.0.1:7700", "Sec-Fetch-Site": "same-origin"}, 200},
		{"form from another site (Origin)", "POST", map[string]string{"Origin": "http://evil.example"}, 403},
		{"form from a sandboxed frame (Origin null)", "POST", map[string]string{"Origin": "null"}, 403},
		{"no-cors fetch from another site", "POST", map[string]string{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "no-cors"}, 403},
		{"another port on the same host", "POST", map[string]string{"Sec-Fetch-Site": "same-site"}, 403},
		{"image from another site", "GET", map[string]string{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "no-cors"}, 403},
		{"link from another site", "GET", map[string]string{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "navigate"}, 200},
		{"typed address", "GET", map[string]string{"Sec-Fetch-Site": "none", "Sec-Fetch-Mode": "navigate"}, 200},
	}
	for _, c := range cases {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, secReq(c.method, "127.0.0.1:7700", "127.0.0.1:5555", c.hdr))
		if w.Code != c.want {
			t.Errorf("%s: %d, want %d", c.name, w.Code, c.want)
		}
		if w.Header().Get("X-Frame-Options") != "DENY" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: security headers missing", c.name)
		}
	}
}

func TestTrustedLocal(t *testing.T) {
	cases := []struct {
		host, remote string
		hdr          map[string]string
		want         bool
	}{
		{"127.0.0.1:7700", "127.0.0.1:4000", nil, true},
		{"localhost:7700", "127.0.0.1:4000", nil, true},
		{"[::1]:7700", "[::1]:4000", nil, true},
		{"evil.example:7700", "127.0.0.1:4000", nil, false}, // DNS rebinding
		{"192.168.1.5:7700", "192.168.1.9:4000", nil, false},
		{"127.0.0.1:7700", "127.0.0.1:4000", map[string]string{"Origin": "http://evil.example"}, false},
	}
	for _, c := range cases {
		if got := trustedLocal(secReq("POST", c.host, c.remote, c.hdr)); got != c.want {
			t.Errorf("%s from %s %v: %v, want %v", c.host, c.remote, c.hdr, got, c.want)
		}
	}
}

func TestAdminChangeReason(t *testing.T) {
	base := Config{Tools: []Tool{{Name: "a", Command: "/usr/bin/ffmpeg", Args: []string{"-i", "{in}"}, Title: "A"}}}
	base.Dirs.Models = "/m"
	same := base
	same.Tools = []Tool{{Name: "a", Command: "/usr/bin/ffmpeg", Args: []string{"-i", "{in}"}, Title: "Nowy tytuł"}}
	same.Limits.MaxThreads = 3
	if r := adminChangeReason(base, same); r != "" {
		t.Fatalf("title/limits change needs admin: %s", r)
	}
	mods := map[string]func(c *Config){
		"new tool":     func(c *Config) { c.Tools = append(c.Tools, Tool{Name: "b", Command: "/bin/sh"}) },
		"tool command": func(c *Config) { c.Tools = []Tool{{Name: "a", Command: "/bin/sh", Args: []string{"-i", "{in}"}}} },
		"tool args": func(c *Config) {
			c.Tools = []Tool{{Name: "a", Command: "/usr/bin/ffmpeg", Args: []string{"-i", "/etc/passwd"}}}
		},
		"models dir":     func(c *Config) { c.Dirs.Models = "/" },
		"llama path":     func(c *Config) { c.Llama.ServerPath = "/tmp/x" },
		"llama args":     func(c *Config) { c.Llama.ExtraArgs = "--foo" },
		"web root":       func(c *Config) { c.Web.Root = "/" },
		"external url":   func(c *Config) { c.Externals = []External{{Name: "x", URL: "http://evil"}} },
		"searx url":      func(c *Config) { c.SearXURL = "http://evil" },
		"lora adapter":   func(c *Config) { c.LoRAAdapter = "/etc/shadow" },
		"web enabled on": func(c *Config) { c.Web.Enabled = true },
	}
	for name, mod := range mods {
		c := base
		c.Tools = append([]Tool(nil), base.Tools...)
		mod(&c)
		if adminChangeReason(base, c) == "" {
			t.Errorf("%s: not reserved for admins", name)
		}
	}
}

func TestActiveContentIsolated(t *testing.T) {
	for _, n := range []string{"a.html", "B.SVG", "x.xhtml", "y.xml", "z.mhtml"} {
		w := httptest.NewRecorder()
		isolateFile(w, n)
		if w.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s not sandboxed", n)
		}
	}
	for _, n := range []string{"a.png", "b.pdf", "c.txt", "d.mp3", "e.gguf"} {
		w := httptest.NewRecorder()
		isolateFile(w, n)
		if w.Header().Get("Content-Security-Policy") != "" {
			t.Errorf("%s sandboxed (breaks preview)", n)
		}
	}
}

func TestNoDotFiles(t *testing.T) {
	h := noDotFiles(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) }))
	for p, want := range map[string]int{"/index.html": 200, "/css/a.css": 200, "/.git/config": 404, "/a/.env": 404} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		if w.Code != want {
			t.Errorf("%s: %d, want %d", p, w.Code, want)
		}
	}
}

// From the Claude-BugHunter pass (2026-12): the model downloader must refuse loopback and
// link-local addresses (169.254.169.254 cloud metadata, 127.x local services), while private LAN
// ranges stay allowed (hosting a model on your own LAN server is a normal use).
func TestDownloadSSRFGuard(t *testing.T) {
	refused := func(addr string) bool {
		_, err := safeDialSSRF(context.Background(), "tcp", addr)
		return err != nil && strings.Contains(err.Error(), "odmowa")
	}
	for _, a := range []string{"127.0.0.1:80", "169.254.169.254:80", "[::1]:80", "[fe80::1]:80"} {
		if !refused(a) {
			t.Errorf("%s: not refused", a)
		}
	}
	// a public IP is not refused by the guard (it fails later with a normal dial error, if at all)
	if _, err := safeDialSSRF(context.Background(), "tcp", "93.184.216.34:1"); err != nil && strings.Contains(err.Error(), "odmowa") {
		t.Error("public IP wrongly refused as local")
	}
}

// A node->node proxied panel action (handleNodeProxy) must not carry the browser's Origin/Sec-Fetch
// headers to the target node, or its browserGuard rejects every state-changing proxied call as CSRF
// (the bug: deleting a model-download entry on another device failed with "ochrona przed CSRF").
func TestProxyStripsBrowserCSRFHeaders(t *testing.T) {
	r := httptest.NewRequest("DELETE", "http://panel.local:8080/api/local/download/x/remove", nil)
	r.Header.Set("Origin", "http://panel.local:8080")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	r.Header.Set("Sec-Fetch-Mode", "cors")
	// forwarded to the target node: its Host differs, so these headers would read as cross-site
	r.Host = "device-b.local:8080"
	if !crossSite(r) {
		t.Fatal("warunek wstępny: z przekazanym Origin to wygląda na cross-site")
	}
	stripBrowserCSRFHeaders(r)
	if crossSite(r) {
		t.Fatal("po usunięciu nagłówków przeglądarki proxied call nie może być cross-site")
	}
	for _, h := range []string{"Origin", "Sec-Fetch-Site", "Sec-Fetch-Mode"} {
		if r.Header.Get(h) != "" {
			t.Fatalf("nagłówek %s powinien być usunięty", h)
		}
	}
}
