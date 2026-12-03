package main

// Pobieranie plików z internetu (modele, dowolne pliki) z możliwością wznowienia.

import (
	"fmt"
	"io"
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
	Speed   float64   `json:"speed"` // B/s
	Status  string    `json:"status"` // pobieranie | gotowe | błąd | anulowane
	Error   string    `json:"error,omitempty"`
	Started time.Time `json:"started"`
	cancel  chan struct{}
}

type Downloader struct {
	cfg *Config
	be  *Backend
	mu  sync.Mutex
	m   map[string]*DownloadInfo
	onModel func(name, url string)
}

func newDownloader(cfg *Config, be *Backend) *Downloader {
	return &Downloader{cfg: cfg, be: be, m: map[string]*DownloadInfo{}}
}

func (d *Downloader) List() []*DownloadInfo {
	d.mu.Lock()
	defer d.mu.Unlock()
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

func (d *Downloader) Cancel(id string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if x, ok := d.m[id]; ok && x.Status == "pobieranie" {
		close(x.cancel)
	}
}

func (d *Downloader) Start(rawURL, dir, name string) (*DownloadInfo, error) {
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
	name = safeName(name)
	cfg := d.cfg.Snapshot()
	base := cfg.Dirs.Downloads
	if dir == "models" {
		base = cfg.Dirs.Models
	}
	os.MkdirAll(base, 0o755)
	info := &DownloadInfo{ID: newID(), URL: u.String(), Name: name, Dir: dir, Path: filepath.Join(base, name),
		Status: "pobieranie", Started: time.Now(), cancel: make(chan struct{})}
	d.mu.Lock()
	d.m[info.ID] = info
	d.mu.Unlock()
	go d.run(info)
	return info, nil
}

func (d *Downloader) set(info *DownloadInfo, fn func(x *DownloadInfo)) {
	d.mu.Lock()
	fn(info)
	d.mu.Unlock()
}

func (d *Downloader) run(info *DownloadInfo) {
	part := info.Path + ".part"
	for attempt := 0; attempt < 30; attempt++ {
		err := d.once(info, part)
		if err == nil {
			os.Rename(part, info.Path)
			d.set(info, func(x *DownloadInfo) { x.Status = "gotowe"; x.Speed = 0 })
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
			d.set(info, func(x *DownloadInfo) { x.Status = "anulowane" })
			return
		default:
		}
		d.set(info, func(x *DownloadInfo) { x.Error = err.Error() })
		if strings.Contains(err.Error(), "HTTP 4") {
			d.set(info, func(x *DownloadInfo) { x.Status = "błąd" })
			return
		}
		time.Sleep(time.Duration(minInt(30, 2+attempt*2)) * time.Second) // Wi‑Fi zerwane – wznawiamy
	}
	d.set(info, func(x *DownloadInfo) { x.Status = "błąd" })
}

func (d *Downloader) once(info *DownloadInfo, part string) error {
	var have int64
	if st, err := os.Stat(part); err == nil {
		have = st.Size()
	}
	req, _ := http.NewRequest("GET", info.URL, nil)
	if have > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
	}
	client := &http.Client{Timeout: 0}
	resp, err := client.Do(req)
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
