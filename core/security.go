package main

// Browser-facing protections of the panel and API (found in the security review, 2026-12):
//   - CSRF: a web page opened in any browser on the device could send POST requests to
//     http://127.0.0.1:<port> – the device trusts itself (admin without a key), so the page could
//     create accounts, change tools and run programs. Requests that come from another site are
//     now refused before they reach a handler.
//   - DNS rebinding: a page could point its own domain at 127.0.0.1 and then read the panel as
//     "the same site". Trust "this device" only when the panel is opened as localhost/127.0.0.1.
//   - Clickjacking and Referer leaks: the panel cannot be framed, links do not send the address
//     (which may hold ?key=) to other sites.
//   - Files opened "inline" (/view) that can run scripts (HTML, SVG…) are isolated from the panel.

import (
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
)

// browserGuard – security headers and refusal of cross-site requests.
func browserGuard(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hd := w.Header()
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("X-Frame-Options", "DENY")
		hd.Set("Referrer-Policy", "no-referrer")
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/v1/") || strings.HasPrefix(r.URL.Path, "/internal/") {
			if crossSite(r) {
				httpErr(w, 403, "Żądanie z innej strony internetowej zostało zablokowane (ochrona przed CSRF)")
				return
			}
		}
		h.ServeHTTP(w, r)
	})
}

// crossSite – the request was made by a page of another origin: a form, fetch or image from a
// web site. Programs (curl, other devices, the apps) send no Origin/Sec-Fetch headers and pass.
// Opening a link to the panel from elsewhere (top-level navigation, GET) is allowed.
func crossSite(r *http.Request) bool {
	safe := r.Method == "GET" || r.Method == "HEAD" || r.Method == "OPTIONS"
	if o := r.Header.Get("Origin"); o != "" && !safe {
		u, err := url.Parse(o)
		if err != nil || u.Host == "" || !strings.EqualFold(u.Host, r.Host) {
			return true
		}
	}
	switch r.Header.Get("Sec-Fetch-Site") {
	case "", "same-origin", "none":
		return false
	}
	// same-site (another port on the same host) or cross-site
	return !safe || r.Header.Get("Sec-Fetch-Mode") != "navigate"
}

// stripBrowserCSRFHeaders – a node→node proxied call (handleNodeProxy / proxyToLeader) is authenticated
// by the cluster key and, when action signing is on, carries the user's signature — it is not a browser
// form/fetch. The original browser's Origin/Referer/Sec-Fetch-* headers must NOT travel to the target,
// or its browserGuard reads them as cross-site (the target's Host differs) and rejects every
// state-changing proxied action as CSRF.
func stripBrowserCSRFHeaders(req *http.Request) {
	req.Header.Del("Origin")
	req.Header.Del("Referer")
	req.Header.Del("Sec-Fetch-Site")
	req.Header.Del("Sec-Fetch-Mode")
	req.Header.Del("Sec-Fetch-Dest")
	req.Header.Del("Sec-Fetch-User")
}

// localHost – the panel was opened by a loopback name. A DNS-rebinding page reaches 127.0.0.1
// too, but under its own domain name in the Host header.
func localHost(r *http.Request) bool {
	h := r.Host
	if hh, _, err := net.SplitHostPort(h); err == nil {
		h = hh
	}
	h = strings.Trim(strings.ToLower(h), "[]")
	if h == "localhost" || strings.HasSuffix(h, ".localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// trustedLocal – a request from this device that may use "this device" rights (no key).
func trustedLocal(r *http.Request) bool {
	return isLocalRequest(r) && localHost(r) && !crossSite(r)
}

// activeContent – file types a browser runs as a page (scripts could read the panel's key).
func activeContent(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".html", ".htm", ".xhtml", ".xht", ".shtml", ".svg", ".svgz", ".xml", ".xsl", ".xslt",
		".mht", ".mhtml", ".js", ".mjs", ".hta", ".swf", ".rdf", ".vtt":
		return true
	}
	return false
}

// isolateFile – headers for a file shown in the browser: active content runs in a sandbox
// (its own empty origin, no access to the panel).
func isolateFile(w http.ResponseWriter, name string) {
	if activeContent(name) {
		w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; img-src data:; style-src 'unsafe-inline'")
	}
}

// callerLevel – role of the caller of a /api/local request (need() put it in the headers);
// before the device joins a swarm only this device can call (the setup wizard) – full rights.
func (a *App) callerLevel(r *http.Request) int {
	if !a.cfg.Snapshot().SetupDone {
		return lvlAdmin
	}
	return roleLevel[r.Header.Get("X-Swarm-Role")]
}

// adminChangeReason – settings that let the caller run any program, read any folder or send
// conversations elsewhere are for administrators only ("" – nothing like that changed).
// An operator manages devices and models; changing a tool's command was a way to run code.
func adminChangeReason(before, after Config) string {
	if r := toolsChangeReason(before.Tools, after.Tools); r != "" {
		return r
	}
	if before.Dirs != after.Dirs {
		return "foldery urządzenia"
	}
	bl, al := before.Llama, after.Llama
	if bl.ServerPath != al.ServerPath || bl.RPCPath != al.RPCPath || bl.ExtraArgs != al.ExtraArgs || bl.RPCArgs != al.RPCArgs {
		return "programy i argumenty silnika llama.cpp"
	}
	if before.LoRAAdapter != after.LoRAAdapter {
		return "plik adaptera LoRA"
	}
	bw, aw := before.Web, after.Web
	if bw.Root != aw.Root || bw.Repo != aw.Repo || bw.Subdir != aw.Subdir || bw.Branch != aw.Branch || (!bw.Enabled && aw.Enabled) {
		return "strona internetowa (udostępniany folder)"
	}
	if before.SearXURL != after.SearXURL {
		return "adres wyszukiwarki SearXNG"
	}
	if len(before.Externals) != len(after.Externals) {
		return "zewnętrzne serwery modeli"
	}
	for i := range before.Externals {
		if before.Externals[i].URL != after.Externals[i].URL || before.Externals[i].Key != after.Externals[i].Key {
			return "zewnętrzne serwery modeli"
		}
	}
	return ""
}

// toolsChangeReason – a new tool or a changed program, arguments, folder or input of a tool.
func toolsChangeReason(before, after []Tool) string {
	old := map[string]Tool{}
	for _, t := range before {
		old[t.Name] = t
	}
	for _, t := range after {
		o, ok := old[t.Name]
		if !ok || o.Command != t.Command || strings.Join(o.Args, "\x00") != strings.Join(t.Args, "\x00") ||
			o.WorkDir != t.WorkDir || o.Stdin != t.Stdin || o.Needs != t.Needs || o.OutputGlob != t.OutputGlob {
			return "program narzędzia „" + t.Name + "”"
		}
	}
	return ""
}
