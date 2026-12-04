package main

// Zmiana miejsca zapisu modeli na urządzeniu – z przeniesieniem już pobranych modeli.
// Na tym samym dysku pliki są tylko przemianowywane (natychmiast), na inny dysk – kopiowane
// z postępem, a oryginał usuwany dopiero po udanym skopiowaniu.

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var modelsMoving atomic.Bool

type moveJob struct {
	State   string    `json:"state"` // przenoszenie | gotowe | błąd
	From    string    `json:"from"`
	To      string    `json:"to"`
	Total   int64     `json:"total"`
	Done    int64     `json:"done"`
	Current string    `json:"current"`
	Error   string    `json:"error,omitempty"`
	Skipped []string  `json:"skipped,omitempty"`
	Updated time.Time `json:"updated"`
}

var (
	moveMu  sync.Mutex
	moveCur *moveJob
)

func moveSet(fn func(j *moveJob)) {
	moveMu.Lock()
	defer moveMu.Unlock()
	if moveCur != nil {
		fn(moveCur)
		moveCur.Updated = time.Now()
	}
}

func moveGet() *moveJob {
	moveMu.Lock()
	defer moveMu.Unlock()
	if moveCur == nil {
		return nil
	}
	cp := *moveCur
	return &cp
}

// dirSize – łączny rozmiar plików w folderze.
func dirSize(p string) int64 {
	var n int64
	filepath.Walk(p, func(_ string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() {
			n += info.Size()
		}
		return nil
	})
	return n
}

// freeAt – wolne miejsce dla ścieżki, która może jeszcze nie istnieć (bez tworzenia folderów).
func freeAt(p string) uint64 {
	for p != "" {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return sysDiskFree(p)
		}
		parent := filepath.Dir(p)
		if parent == p {
			break
		}
		p = parent
	}
	return 0
}

type dirChoice struct {
	Path  string `json:"path"`
	Label string `json:"label"`
	Free  uint64 `json:"free"`
}

// modelDirSuggestions – proponowane miejsca: inne dyski, karty pamięci, foldery domowe.
func modelDirSuggestions(cur string) []dirChoice {
	home, _ := os.UserHomeDir()
	var out []dirChoice
	add := func(p, label string) {
		p = filepath.Clean(p)
		if p == filepath.Clean(cur) {
			return
		}
		for _, x := range out {
			if x.Path == p {
				return
			}
		}
		if f := freeAt(p); f > 0 {
			out = append(out, dirChoice{Path: p, Label: label, Free: f})
		}
	}
	switch {
	case isAndroid():
		add("/storage/emulated/0/Swarm/Modele", "pamięć telefonu – folder Swarm")
		if ents, err := os.ReadDir("/storage"); err == nil {
			for _, e := range ents {
				n := e.Name()
				if n == "emulated" || n == "self" || !e.IsDir() {
					continue
				}
				// karta SD: folder aplikacji działa bez dodatkowych uprawnień
				add("/storage/"+n+"/Android/data/pl.iamtheswarm.app/files/Modele", "karta pamięci "+n+" (folder aplikacji – usuwany razem z aplikacją)")
				add("/storage/"+n+"/Swarm/Modele", "karta pamięci "+n+" – folder Swarm (wymaga dostępu do plików)")
			}
		}
	case runtime.GOOS == "windows":
		for c := 'C'; c <= 'Z'; c++ {
			root := string(c) + `:\`
			if _, err := os.Stat(root); err == nil {
				add(root+`IamTheSwarm\Modele`, "dysk "+string(c)+":")
			}
		}
		add(filepath.Join(home, "Documents", "IamTheSwarm", "Modele"), "Dokumenty")
	case runtime.GOOS == "darwin":
		add(filepath.Join(home, "IamTheSwarm", "Modele"), "folder domowy")
		if ents, err := os.ReadDir("/Volumes"); err == nil {
			for _, e := range ents {
				add(filepath.Join("/Volumes", e.Name(), "IamTheSwarm", "Modele"), "dysk "+e.Name())
			}
		}
	default:
		add(filepath.Join(home, "Modele"), "folder domowy")
		user := filepath.Base(home)
		for _, base := range []string{"/mnt", "/media/" + user, "/run/media/" + user, "/media"} {
			if ents, err := os.ReadDir(base); err == nil {
				for _, e := range ents {
					if e.IsDir() && e.Name() != user {
						add(filepath.Join(base, e.Name(), "IamTheSwarm", "Modele"), "dysk "+e.Name())
					}
				}
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Free > out[j].Free })
	return out
}

// handleModelsMove – /api/local/models/move. GET: obecny folder, rozmiar, propozycje, postęp.
// POST {dir, move}: zmiana folderu modeli; move=true przenosi pobrane modele.
func (a *App) handleModelsMove(w http.ResponseWriter, r *http.Request) {
	cfg := a.cfg.Snapshot()
	cur := filepath.Clean(cfg.Dirs.Models)
	if r.Method == "GET" {
		writeJSON(w, 200, map[string]any{"dir": cur, "size": dirSize(cur), "free": freeAt(cur),
			"suggestions": modelDirSuggestions(cur), "job": moveGet(), "os": runtime.GOOS, "android": isAndroid()})
		return
	}
	if a.identity(r).Level < lvlOperator {
		httpErr(w, 403, "Brak uprawnień (potrzebna rola: operator)")
		return
	}
	var q struct {
		Dir  string `json:"dir"`
		Move bool   `json:"move"`
	}
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	to := strings.TrimSpace(q.Dir)
	if strings.HasPrefix(to, "~") {
		home, _ := os.UserHomeDir()
		to = filepath.Join(home, strings.TrimPrefix(to, "~"))
	}
	if !filepath.IsAbs(to) {
		httpErr(w, 400, "podaj pełną ścieżkę folderu (np. /home/ja/Modele albo D:\\Modele)")
		return
	}
	to = filepath.Clean(to)
	if to == cur {
		httpErr(w, 400, "to jest obecny folder modeli")
		return
	}
	sep := string(os.PathSeparator)
	if q.Move && (strings.HasPrefix(to, cur+sep) || strings.HasPrefix(cur, to+sep)) {
		httpErr(w, 400, "nowy folder nie może leżeć wewnątrz obecnego (ani odwrotnie)")
		return
	}
	if modelsMoving.Load() {
		httpErr(w, 409, "przenoszenie modeli już trwa")
		return
	}
	if err := os.MkdirAll(to, 0o755); err != nil {
		httpErr(w, 400, "nie można utworzyć folderu: "+err.Error())
		return
	}
	test := filepath.Join(to, ".zapis-test")
	if err := os.WriteFile(test, []byte("ok"), 0o644); err != nil {
		httpErr(w, 400, "brak prawa zapisu w tym folderze"+androidHint()+": "+err.Error())
		return
	}
	os.Remove(test)
	// pobierania do starego folderu: wstrzymujemy je i wznawiamy w nowym miejscu po przenosinach
	var resume []*DownloadInfo
	for _, d := range a.ag.dl.List() {
		if d.Status == "pobieranie" && strings.HasPrefix(filepath.Clean(d.Path), cur+sep) {
			resume = append(resume, d)
		}
	}
	if !q.Move {
		a.cfg.Update(func(c *Config) { c.Dirs.Models = to })
		logf("Folder modeli zmieniony na %s (bez przenoszenia)", to)
		writeJSON(w, 200, map[string]any{"ok": true, "dir": to})
		return
	}
	size := dirSize(cur)
	if !sameDevice(cur, to) {
		if free := freeAt(to); free > 0 && uint64(size) > free {
			httpErr(w, 400, fmt.Sprintf("za mało miejsca: modele zajmują %s, a w nowym miejscu wolne jest %s", fmtBytes(size), fmtBytes(int64(free))))
			return
		}
	}
	modelsMoving.Store(true)
	moveMu.Lock()
	moveCur = &moveJob{State: "przenoszenie", From: cur, To: to, Total: size, Updated: time.Now()}
	moveMu.Unlock()
	go a.runModelsMove(cur, to, resume)
	writeJSON(w, 200, moveGet())
}

func androidHint() string {
	if isAndroid() {
		return " (na Androidzie: menu aplikacji → „Dostęp do plików” albo folder aplikacji na karcie pamięci)"
	}
	return ""
}

func (a *App) runModelsMove(from, to string, resume []*DownloadInfo) {
	defer modelsMoving.Store(false)
	a.ag.be.Stop() // model w pamięci korzysta z pliku – zwalniamy go na czas przenoszenia
	for _, d := range resume {
		a.ag.dl.Cancel(d.ID)
	}
	if len(resume) > 0 { // poczekaj, aż pobierania zwolnią pliki
		for i := 0; i < 50 && a.downloadsActiveIn(from); i++ {
			time.Sleep(100 * time.Millisecond)
		}
	}
	defer func() {
		for _, d := range resume { // dokończ pobierania w nowym folderze (wznawia od pliku .part)
			modelsMoving.Store(false)
			if _, err := a.ag.dl.Start(d.URL, "models", d.Name); err != nil {
				logf("Nie wznowiono pobierania %s: %v", d.Name, err)
			} else {
				a.ag.dl.Forget(d.ID)
			}
		}
	}()
	ents, err := os.ReadDir(from)
	if err != nil && !os.IsNotExist(err) {
		moveSet(func(j *moveJob) { j.State, j.Error = "błąd", err.Error() })
		return
	}
	var skipped []string
	for _, e := range ents {
		src, dst := filepath.Join(from, e.Name()), filepath.Join(to, e.Name())
		moveSet(func(j *moveJob) { j.Current = e.Name() })
		if _, err := os.Stat(dst); err == nil {
			// taki model już jest w nowym miejscu – zostawiamy oba, użytkownik zdecyduje
			skipped = append(skipped, e.Name())
			moveSet(func(j *moveJob) { j.Done += dirSize(src) })
			continue
		}
		if err := os.Rename(src, dst); err == nil { // ten sam dysk – natychmiast
			moveSet(func(j *moveJob) { j.Done += dirSize(dst) })
			continue
		}
		if err := copyTree(src, dst, func(n int64) { moveSet(func(j *moveJob) { j.Done += n }) }); err != nil {
			os.RemoveAll(dst) // niedokończona kopia – oryginał zostaje
			moveSet(func(j *moveJob) {
				j.State, j.Error = "błąd", "kopiowanie „"+e.Name()+"”: "+err.Error()+" – modele, których nie przeniesiono, zostały w starym folderze"
			})
			a.cfg.Update(func(c *Config) { c.Dirs.Models = from })
			return
		}
		os.RemoveAll(src)
	}
	a.cfg.Update(func(c *Config) { c.Dirs.Models = to })
	if len(skipped) == 0 {
		os.Remove(from) // usuń pusty stary folder (nie usuwa, jeśli coś w nim zostało)
	}
	moveSet(func(j *moveJob) { j.State, j.Current, j.Skipped = "gotowe", "", skipped })
	msg := fmt.Sprintf("Modele przeniesione do %s", to)
	if len(skipped) > 0 {
		msg += fmt.Sprintf(" (%d pominięto – już były w nowym miejscu; zostały też w starym folderze %s)", len(skipped), from)
	}
	logf("%s", msg)
	a.event("ok", a.cfg.Snapshot().Name+": "+msg)
}

// copyTree – kopiuje plik albo folder z postępem (bajty przekazywane do progress).
func copyTree(src, dst string, progress func(int64)) error {
	return filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		t := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(t, 0o755)
		}
		os.MkdirAll(filepath.Dir(t), 0o755)
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(t)
		if err != nil {
			return err
		}
		buf := make([]byte, 1<<20)
		for {
			n, rerr := in.Read(buf)
			if n > 0 {
				if _, werr := out.Write(buf[:n]); werr != nil {
					out.Close()
					return werr
				}
				progress(int64(n))
			}
			if rerr == io.EOF {
				break
			}
			if rerr != nil {
				out.Close()
				return rerr
			}
		}
		if err := out.Close(); err != nil {
			return err
		}
		os.Chtimes(t, info.ModTime(), info.ModTime())
		return nil
	})
}

// sameDevice – czy oba foldery są na tym samym dysku (wtedy przenosiny nie zajmują miejsca).
func sameDevice(a, b string) bool {
	ta := filepath.Join(a, ".test-dysku")
	if os.WriteFile(ta, nil, 0o644) != nil {
		return false
	}
	defer os.Remove(ta)
	tb := filepath.Join(b, ".test-dysku")
	if err := os.Rename(ta, tb); err != nil {
		return false
	}
	os.Rename(tb, ta)
	return true
}

func (a *App) downloadsActiveIn(dir string) bool {
	for _, d := range a.ag.dl.List() {
		if d.Status == "pobieranie" && strings.HasPrefix(filepath.Clean(d.Path), dir+string(os.PathSeparator)) {
			return true
		}
	}
	return false
}
