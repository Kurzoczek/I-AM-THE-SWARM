package main

// Pobieranie plików z internetu (modele, dowolne pliki) z możliwością wznowienia.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type DownloadInfo struct {
	ID      string    `json:"id"`
	URL     string    `json:"url"`
	Name    string    `json:"name"`
	Dir     string    `json:"dir"` // models | downloads
	Path    string    `json:"path"`
	Total   int64     `json:"total"`
	Done    int64     `json:"done"`
	Speed   float64   `json:"speed"`  // B/s
	Status  string    `json:"status"` // pobieranie | gotowe | błąd | anulowane
	Error   string    `json:"error,omitempty"`
	Started time.Time `json:"started"`
	// Finished – when it ended (done, failed, cancelled); finished entries are hidden after the
	// time set on the device (Config.DownloadsKeepHours).
	Finished time.Time `json:"finished,omitempty"`
	cancel   chan struct{}
}

// active – still downloading (cannot be removed from the list, only cancelled).
func (x *DownloadInfo) active() bool { return x.Status == "pobieranie" }

type Downloader struct {
	cfg     *Config
	be      *Backend
	mu      sync.Mutex
	m       map[string]*DownloadInfo
	onModel func(name, url string)
	hfToken func() string
}

func newDownloader(cfg *Config, be *Backend) *Downloader {
	d := &Downloader{cfg: cfg, be: be, m: map[string]*DownloadInfo{}}
	d.load()
	return d
}

// ---------- lista pobrań na dysku: po zaniku prądu przerwane pobieranie rusza samo ----------

func (d *Downloader) listPath() string {
	return filepath.Join(d.cfg.Snapshot().Dirs.Cache, "downloads.json")
}

func (d *Downloader) saveLocked() {
	if d.cfg.Snapshot().Dirs.Cache == "" {
		return
	}
	b, _ := json.Marshal(d.m)
	p := d.listPath()
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p+".tmp", b, 0o644)
	os.Rename(p+".tmp", p)
}

func (d *Downloader) load() {
	if d.cfg.Snapshot().Dirs.Cache == "" {
		return
	}
	b, err := os.ReadFile(d.listPath())
	if err != nil {
		return
	}
	var m map[string]*DownloadInfo
	if json.Unmarshal(b, &m) != nil {
		return
	}
	resuming := map[string]bool{}
	for id, x := range m {
		if x.Status == "pobieranie" {
			if resuming[x.Path] { // older versions could start the same file several times
				continue
			}
			resuming[x.Path] = true
			x.cancel = make(chan struct{})
			x.Speed = 0
			x.Error = "wznowione po ponownym uruchomieniu"
			d.m[id] = x
			go func(x *DownloadInfo) {
				time.Sleep(5 * time.Second) // chwila na sieć po starcie
				logf("Wznawiam pobieranie %s", x.Name)
				d.run(x)
			}(x)
		} else if time.Since(x.Started) < 7*24*time.Hour {
			d.m[id] = x
		}
	}
}

func (d *Downloader) List() []*DownloadInfo {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.pruneLocked()
	var out []*DownloadInfo
	for _, x := range d.m {
		c := *x
		out = append(out, &c)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Started.After(out[b].Started) })
	if len(out) > 10 {
		out = out[:10]
	}
	return out
}

// keepFinished – how long finished downloads stay on the list (0 – until removed by hand).
func keepFinished(c Config) time.Duration {
	switch h := c.DownloadsKeepHours; {
	case h < 0:
		return 0
	case h == 0:
		return 24 * time.Hour
	default:
		return time.Duration(h) * time.Hour
	}
}

// pruneLocked – hides completed downloads older than the set time; failed and cancelled ones
// stay until removed (they may need attention).
func (d *Downloader) pruneLocked() {
	keep := keepFinished(d.cfg.Snapshot())
	if keep <= 0 {
		return
	}
	changed := false
	for id, x := range d.m {
		if x.Status == "gotowe" && !x.Finished.IsZero() && time.Since(x.Finished) > keep {
			delete(d.m, id)
			changed = true
		}
	}
	if changed {
		d.saveLocked()
	}
}

// Get – a copy of one entry.
func (d *Downloader) Get(id string) (DownloadInfo, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	x, ok := d.m[id]
	if !ok {
		return DownloadInfo{}, false
	}
	return *x, true
}

// Forget – removes entries from the list (files stay); ids empty – every finished entry.
// Returns the removed entries. Active downloads are never removed (cancel them first).
func (d *Downloader) Forget(ids ...string) []DownloadInfo {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []DownloadInfo
	for id, x := range d.m {
		if x.active() || (len(ids) > 0 && !containsStr(ids, id)) {
			continue
		}
		out = append(out, *x)
		delete(d.m, id)
	}
	if len(out) > 0 {
		d.saveLocked()
	}
	return out
}

func (d *Downloader) Cancel(id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if x, ok := d.m[id]; ok && x.Status == "pobieranie" {
		close(x.cancel)
	}
}

func (d *Downloader) Start(rawURL, dir, name string) (*DownloadInfo, error) {
	if dir != "downloads" && modelsMoving.Load() {
		return nil, fmt.Errorf("na tym urządzeniu trwa przenoszenie modeli do nowego folderu – spróbuj za chwilę")
	}
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, fmt.Errorf("nieprawidłowy adres")
	}
	// strona modelu na Hugging Face → bezpośredni link do pliku
	if u.Host == "huggingface.co" && strings.Contains(u.Path, "/blob/") {
		u.Path = strings.Replace(u.Path, "/blob/", "/resolve/", 1)
	}
	if name == "" {
		name = path.Base(u.Path)
	}
	// nazwa może zawierać podfoldery (całe repozytorium modelu): każdy człon osobno oczyszczony
	parts := strings.Split(strings.ReplaceAll(name, "\\", "/"), "/")
	for i, p := range parts {
		parts[i] = safeName(p)
	}
	name = filepath.Join(parts...)
	cfg := d.cfg.Snapshot()
	base := cfg.Dirs.Downloads
	if dir == "models" {
		base = cfg.Dirs.Models
	}
	os.MkdirAll(filepath.Dir(filepath.Join(base, name)), 0o755)
	d.mu.Lock()
	for _, x := range d.m { // the same file is already downloading – one download, not several racing ones
		if x.active() && x.Path == filepath.Join(base, name) {
			c := *x
			d.mu.Unlock()
			return &c, nil
		}
	}
	info := &DownloadInfo{ID: newID(), URL: u.String(), Name: name, Dir: dir, Path: filepath.Join(base, name),
		Status: "pobieranie", Started: time.Now(), cancel: make(chan struct{})}
	d.m[info.ID] = info
	d.saveLocked()
	d.mu.Unlock()
	go d.run(info)
	return info, nil
}

func (d *Downloader) set(info *DownloadInfo, fn func(x *DownloadInfo)) {
	d.mu.Lock()
	fn(info)
	d.saveLocked()
	d.mu.Unlock()
}

// safeDialSSRF – refuses to connect to loopback or link-local addresses when downloading a URL.
// Link-local covers the cloud metadata endpoint (169.254.169.254 / fd00:ec2::254); loopback covers
// other local-only services. Private LAN ranges stay allowed on purpose – hosting a model on your
// own LAN server is a normal use of the swarm. The check runs per connection, so it also covers
// HTTP redirects and DNS rebinding (the resolved IP is what gets checked).
func safeDialSSRF(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	var d net.Dialer
	var firstErr error
	for _, ip := range ips {
		if ip.IP.IsLoopback() || ip.IP.IsLinkLocalUnicast() || ip.IP.IsLinkLocalMulticast() {
			firstErr = fmt.Errorf("odmowa połączenia z adresem lokalnym urządzenia (%s) – pobieraj modele z internetu lub serwera w sieci LAN", ip.IP)
			continue
		}
		conn, err := d.DialContext(ctx, network, net.JoinHostPort(ip.IP.String(), port))
		if err == nil {
			return conn, nil
		}
		firstErr = err
	}
	if firstErr == nil {
		firstErr = fmt.Errorf("brak adresu dla %s", host)
	}
	return nil, firstErr
}

// downloadClient – HTTP client for model downloads, with the SSRF guard above.
var downloadClient = &http.Client{Transport: &http.Transport{
	DialContext:           safeDialSSRF,
	ForceAttemptHTTP2:     true,
	MaxIdleConns:          10,
	IdleConnTimeout:       90 * time.Second,
	TLSHandshakeTimeout:   15 * time.Second,
	ExpectContinueTimeout: time.Second,
}}

func (d *Downloader) run(info *DownloadInfo) {
	part := info.Path + ".part"
	for attempt := 0; attempt < 30; attempt++ {
		err := d.once(info, part)
		if err == nil {
			os.Rename(part, info.Path)
			d.set(info, func(x *DownloadInfo) { x.Status, x.Speed, x.Finished = "gotowe", 0, time.Now() })
			if info.Dir == "models" {
				d.be.Rescan()
				if d.onModel != nil {
					name := info.Name
					if strings.HasSuffix(strings.ToLower(name), ".gguf") {
						name = strings.TrimSuffix(name, filepath.Ext(name))
						if m := reSplit.FindStringSubmatch(name); m != nil {
							name = strings.TrimSuffix(name, m[0])
						}
					}
					go d.onModel(name, info.URL)
				}
			}
			return
		}
		select {
		case <-info.cancel:
			d.set(info, func(x *DownloadInfo) { x.Status, x.Finished = "anulowane", time.Now() })
			return
		default:
		}
		d.set(info, func(x *DownloadInfo) { x.Error = err.Error() })
		if strings.Contains(err.Error(), "HTTP 4") {
			d.set(info, func(x *DownloadInfo) { x.Status, x.Finished = "błąd", time.Now() })
			return
		}
		time.Sleep(time.Duration(minInt(30, 2+attempt*2)) * time.Second) // Wi‑Fi zerwane – wznawiamy
	}
	d.set(info, func(x *DownloadInfo) { x.Status, x.Finished = "błąd", time.Now() })
}

func (d *Downloader) once(info *DownloadInfo, part string) error {
	var have int64
	if st, err := os.Stat(part); err == nil {
		have = st.Size()
	}
	req, _ := http.NewRequest("GET", info.URL, nil)
	if d.hfToken != nil && strings.HasSuffix(req.URL.Host, "huggingface.co") {
		if t := d.hfToken(); t != "" {
			req.Header.Set("Authorization", "Bearer "+t) // modele wymagające akceptacji licencji
		}
	}
	if have > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
	}
	resp, err := downloadClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 416 {
		return nil // już całość
	}
	if resp.StatusCode != 200 && resp.StatusCode != 206 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	flags := os.O_CREATE | os.O_WRONLY
	if resp.StatusCode == 206 {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
		have = 0
	}
	f, err := os.OpenFile(part, flags, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	total := have + resp.ContentLength
	if resp.ContentLength < 0 {
		total = 0
	}
	d.set(info, func(x *DownloadInfo) { x.Total = total; x.Done = have; x.Error = "" })
	buf := make([]byte, 256*1024)
	lastT, lastB := time.Now(), have
	for {
		select {
		case <-info.cancel:
			return fmt.Errorf("anulowano")
		default:
		}
		n, err := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return werr
			}
			have += int64(n)
			if time.Since(lastT) > time.Second {
				sp := float64(have-lastB) / time.Since(lastT).Seconds()
				lastT, lastB = time.Now(), have
				d.set(info, func(x *DownloadInfo) { x.Done = have; x.Speed = sp })
			}
		}
		if err == io.EOF {
			d.set(info, func(x *DownloadInfo) { x.Done = have })
			return nil
		}
		if err != nil {
			return err
		}
	}
}
