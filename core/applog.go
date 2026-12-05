package main

// Dziennik działania aplikacji w pliku – na każdym systemie tak samo:
//   <dane aplikacji>/logi/iamtheswarm.log (+ iamtheswarm.1.log … .4.log – starsze, po 5 MB),
// każdy wiersz z datą i godziną. Oprócz tego dzienniki silnika (llama-server, rpc-server) i usług.
// Panel: Urządzenia → Zarządzaj → 📜 Dziennik (wybór dziennika, szukanie, pobranie całości).

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	logMaxSize  = 5 << 20
	logKeepOld  = 4
	appLogName  = "iamtheswarm"
	logDirName  = "logi"
	logLineTime = "2006-01-02 15:04:05"
)

type fileLog struct {
	mu   sync.Mutex
	dir  string
	f    *os.File
	size int64
}

var appLog = &fileLog{}

func (l *fileLog) path(i int) string {
	if i == 0 {
		return filepath.Join(l.dir, appLogName+".log")
	}
	return filepath.Join(l.dir, fmt.Sprintf("%s.%d.log", appLogName, i))
}

// openFileLog – zaczyna zapis dziennika do pliku (wywoływane przy starcie, gdy znany jest folder danych).
func openFileLog(dataDir string) {
	l := appLog
	l.mu.Lock()
	defer l.mu.Unlock()
	l.dir = filepath.Join(dataDir, logDirName)
	if err := os.MkdirAll(l.dir, 0o755); err != nil {
		return
	}
	f, err := os.OpenFile(l.path(0), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	st, _ := f.Stat()
	l.f, l.size = f, st.Size()
	host, _ := os.Hostname()
	l.writeLocked(fmt.Sprintf("===== start I am THE SWARM %s · %s (%s/%s) · %s · PID %d · %s =====",
		appVersion, platformName(), runtime.GOOS, runtime.GOARCH, runtime.Version(), os.Getpid(), host))
	l.writeLocked("Dane aplikacji: " + dataDir)
}

// write – jeden albo kilka wierszy z dziennika rdzenia (logf).
func (l *fileLog) write(s string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil {
		return
	}
	for _, line := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		if len(line) > 9 && line[2] == ':' && line[5] == ':' && line[8] == ' ' {
			line = line[9:] // godzina z log.Printf – w pliku jest pełna data i godzina
		}
		l.writeLocked(line)
	}
}

func (l *fileLog) writeLocked(line string) {
	n, _ := fmt.Fprintf(l.f, "%s %s\n", time.Now().Format(logLineTime), line)
	l.size += int64(n)
	if l.size < logMaxSize {
		return
	}
	// rotacja: .3 → .4, …, bieżący → .1
	l.f.Close()
	os.Remove(l.path(logKeepOld))
	for i := logKeepOld - 1; i >= 0; i-- {
		os.Rename(l.path(i), l.path(i+1))
	}
	f, err := os.OpenFile(l.path(0), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		l.f = nil
		return
	}
	l.f, l.size = f, 0
}

func (l *fileLog) files() []string {
	var out []string
	for i := logKeepOld; i >= 0; i-- { // od najstarszego
		if st, err := os.Stat(l.path(i)); err == nil && st.Size() > 0 {
			out = append(out, l.path(i))
		}
	}
	return out
}

// logSource – dziennik do podglądu: aplikacja, silnik, rpc-server, usługi.
type logSource struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Size  int64    `json:"size"`
	files []string // od najstarszego
}

func (a *App) logSources() []logSource {
	cfg := a.cfg.Snapshot()
	var out []logSource
	add := func(id, title string, files ...string) {
		var size int64
		var ok []string
		for _, f := range files {
			if st, err := os.Stat(f); err == nil && !st.IsDir() {
				size += st.Size()
				ok = append(ok, f)
			}
		}
		if len(ok) > 0 {
			out = append(out, logSource{ID: id, Title: title, Size: size, files: ok})
		}
	}
	add("app", "Aplikacja (rdzeń)", appLog.files()...)
	add("llama", "Silnik modeli (llama-server)", filepath.Join(cfg.Dirs.Cache, "llama-server.log"))
	add("rpc", "Udostępnianie pamięci (rpc-server)", filepath.Join(cfg.Dirs.Cache, "rpc-server.log"))
	if ents, err := os.ReadDir(filepath.Join(cfg.Dirs.Cache, "..", "Uslugi")); err == nil {
		names := map[string]string{}
		a.cl.View(func(st *State) {
			for _, s := range st.Settings.Services {
				names[s.ID] = s.Name
			}
		})
		sort.Slice(ents, func(i, j int) bool { return ents[i].Name() < ents[j].Name() })
		for _, e := range ents {
			title := names[e.Name()]
			if title == "" {
				title = e.Name()
			}
			add("svc:"+e.Name(), "Usługa: "+title, filepath.Join(cfg.Dirs.Cache, "..", "Uslugi", e.Name(), "usluga.log"))
		}
	}
	return out
}

// readLogTail – ostatnie n wierszy dziennika (z kilku plików), opcjonalnie tylko pasujące do q.
func readLogTail(files []string, n int, q string) []string {
	q = strings.ToLower(strings.TrimSpace(q))
	var out []string
	for i := len(files) - 1; i >= 0 && len(out) < n; i-- { // od najnowszego pliku
		lines := readLines(files[i], q)
		need := n - len(out)
		if len(lines) > need {
			lines = lines[len(lines)-need:]
		}
		out = append(lines, out...)
	}
	return out
}

func readLines(path, q string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		if line := sc.Text(); q == "" || strings.Contains(strings.ToLower(line), q) {
			out = append(out, line)
			if len(out) > 20000 { // pamięć: zostaje koniec pliku
				out = out[10000:]
			}
		}
	}
	return out
}

// handleLogs – /api/local/logs?source=app&lines=500&q=… (podgląd) albo &download=1 (cały dziennik jako plik).
func (a *App) handleLogs(w http.ResponseWriter, r *http.Request) {
	src := r.URL.Query().Get("source")
	if src == "" {
		src = "app"
	}
	sources := a.logSources()
	var cur *logSource
	for i := range sources {
		if sources[i].ID == src {
			cur = &sources[i]
		}
	}
	if r.URL.Query().Get("download") == "1" {
		if cur == nil {
			httpErr(w, 404, "brak takiego dziennika")
			return
		}
		name := fmt.Sprintf("%s-%s-%s.log", safeName(a.cfg.Snapshot().Name), strings.ReplaceAll(cur.ID, ":", "-"), time.Now().Format("2006-01-02_15-04"))
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
		for _, p := range cur.files {
			if f, err := os.Open(p); err == nil {
				io.Copy(w, f)
				f.Close()
			}
		}
		return
	}
	n := 500
	fmt.Sscanf(r.URL.Query().Get("lines"), "%d", &n)
	if n <= 0 || n > 20000 {
		n = 500
	}
	var lines []string
	if cur != nil {
		lines = readLogTail(cur.files, n, r.URL.Query().Get("q"))
	} else if src == "app" { // zapis do pliku jeszcze nie działa – dziennik z pamięci
		lines = ring.tail(n)
	}
	writeJSON(w, 200, map[string]any{"sources": sources, "source": src, "lines": lines, "dir": appLog.dir,
		"version": appVersion, "started": a.started, "platform": platformName()})
}
