package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

const appVersion = "0.7.1"

func newID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func newKey() string {
	b := make([]byte, 18)
	rand.Read(b)
	return "swarm-" + hex.EncodeToString(b)
}

func clusterTag(key string) string {
	h := sha256.Sum256([]byte("iamtheswarm:" + key))
	return hex.EncodeToString(h[:8])
}

var androidCache *bool

func isAndroid() bool {
	if androidCache != nil {
		return *androidCache
	}
	v := runtime.GOOS == "android"
	if !v && runtime.GOOS == "linux" {
		if _, err := os.Stat("/system/build.prop"); err == nil {
			v = true
		} else if strings.Contains(os.Getenv("PREFIX"), "com.termux") {
			v = true
		}
	}
	androidCache = &v
	return v
}

func platformName() string {
	if isAndroid() {
		return "android"
	}
	return runtime.GOOS
}

// localIP – adres IP w sieci domowej (interfejs z trasą domyślną).
func localIP() string {
	for _, target := range []string{"192.168.1.1:80", "10.0.0.1:80", "8.8.8.8:80"} {
		conn, err := net.Dial("udp", target)
		if err == nil {
			ip := conn.LocalAddr().(*net.UDPAddr).IP.String()
			conn.Close()
			if ip != "" && !strings.HasPrefix(ip, "127.") {
				return ip
			}
		}
	}
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil && !ipn.IP.IsLoopback() {
			return ipn.IP.String()
		}
	}
	return "127.0.0.1"
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func httpErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": map[string]any{"message": msg}})
}

func readJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(io.LimitReader(r.Body, 64<<20)).Decode(v)
}

func keyFromRequest(r *http.Request) string {
	if a := r.Header.Get("Authorization"); strings.HasPrefix(a, "Bearer ") {
		return strings.TrimPrefix(a, "Bearer ")
	}
	if k := r.Header.Get("X-Swarm-Key"); k != "" {
		return k
	}
	return r.URL.Query().Get("key")
}

func keyOK(r *http.Request, key string) bool {
	if key == "" {
		return false
	}
	k := keyFromRequest(r)
	return subtle.ConstantTimeCompare([]byte(k), []byte(key)) == 1
}

func isLocalRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

var httpClient = &http.Client{Timeout: 0}

// callJSON – zapytanie między węzłami (z kluczem klastra).
func callJSON(ctx context.Context, method, url, key string, in, out any, timeout time.Duration) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return &httpStatusError{Code: resp.StatusCode, Body: string(b)}
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	io.Copy(io.Discard, resp.Body)
	return nil
}

type httpStatusError struct {
	Code int
	Body string
}

func (e *httpStatusError) Error() string { return fmt.Sprintf("HTTP %d: %s", e.Code, e.Body) }

// logf – log line in the device language (texts are looked up in the translation catalogue).
func logf(format string, a ...any) { log.Print(trFormat(logLang, format, a...)) }

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func humanBytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func safeName(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == ':' || r == '*' || r == '?' || r == '"' || r == '<' || r == '>' || r == '|' || r < 32 {
			return '_'
		}
		return r
	}, s)
	s = strings.TrimSpace(s)
	if s == "" || s == "." || s == ".." {
		s = "plik"
	}
	if len(s) > 120 {
		s = s[:120]
	}
	return s
}

// ---------- kod dołączenia (QR / tekst) ----------
// iamtheswarm://join?n=<nazwa roju>&a=<ip:port,ip:port>&k=<klucz>

func makeJoinCode(name string, addrs []string, key string) string {
	v := url.Values{}
	v.Set("n", name)
	v.Set("a", strings.Join(addrs, ","))
	v.Set("k", key)
	return "iamtheswarm://join?" + v.Encode()
}

func parseJoinCode(code string) (name string, addrs []string, key string, ok bool) {
	code = strings.TrimSpace(code)
	i := strings.Index(code, "?")
	if !strings.HasPrefix(strings.ToLower(code), "iamtheswarm://") || i < 0 {
		return
	}
	v, err := url.ParseQuery(code[i+1:])
	if err != nil {
		return
	}
	key = v.Get("k")
	name = v.Get("n")
	for _, a := range strings.Split(v.Get("a"), ",") {
		if a = strings.TrimSpace(a); a != "" {
			addrs = append(addrs, a)
		}
	}
	ok = key != "" && len(addrs) > 0
	return
}

// adres tego urządzenia (może się zmienić w trakcie działania – np. nowa sieć Wi‑Fi)
var selfAddr atomic.Value

func selfHTTP() string {
	if v, ok := selfAddr.Load().(string); ok {
		return v
	}
	return ""
}

func setSelfHTTP(a string) { selfAddr.Store(a) }

// fileTail – ostatnie n wierszy pliku tekstowego (dziennik silnika, usługi).
func fileTail(path string, n int) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	if st, err := f.Stat(); err == nil && st.Size() > 64<<10 {
		f.Seek(st.Size()-64<<10, 0)
	}
	b, _ := io.ReadAll(f)
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// setupResolver – Android (i systemy bez /etc/resolv.conf): rdzeń Go pytał localhost:53 i nie
// rozwiązywał nazw (aktualizacje, Hugging Face). Używamy serwerów DNS sieci podanych przez
// aplikację (SWARM_DNS, bez adresów lokalnych), a w zapasie publicznych.
func setupResolver() {
	_, err := os.Stat("/etc/resolv.conf")
	if err == nil && !isAndroid() && os.Getenv("SWARM_DNS") == "" {
		return
	}
	var servers []string
	for _, s := range strings.Split(os.Getenv("SWARM_DNS"), ",") {
		s = strings.TrimSpace(s)
		ip := net.ParseIP(strings.Split(s, "%")[0])
		if ip == nil || ip.IsLoopback() || ip.IsUnspecified() {
			continue // [::1]:53 i 127.0.0.1:53 na telefonie nie odpowiadają
		}
		servers = append(servers, net.JoinHostPort(s, "53"))
	}
	servers = append(servers, "1.1.1.1:53", "8.8.8.8:53", "9.9.9.9:53", "[2606:4700:4700::1111]:53")
	net.DefaultResolver = dnsResolver(servers)
}

// dnsResolver – pytania DNS po TCP do kolejnych serwerów: przy UDP „połączenie” udaje się zawsze
// i odmowa wychodzi dopiero przy odczycie, więc nie dałoby się przejść do następnego serwera.
func dnsResolver(servers []string) *net.Resolver {
	return &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		d := net.Dialer{Timeout: 3 * time.Second}
		var last error
		for _, s := range servers {
			c, err := d.DialContext(ctx, "tcp", s)
			if err == nil {
				return c, nil
			}
			last = err
		}
		return nil, last
	}}
}
