package main

// Gdzie są przechowywane modele – przeniesienie folderu modeli na inny dysk.
// Działa tak jak „Gdzie są przechowywane modele” w YuE2 Studio (wersja Debian):
//   • w wybranym folderze powstaje własny folder aplikacji („IamTheSwarm Modele”), żeby nie mieszać plików;
//   • pliki naprawdę tam są – aplikacja zapisuje nowe miejsce w konfiguracji, bez dowiązań;
//   • na tym samym dysku folder jest tylko przemianowany, na inny – kopiowany obok (.arriving),
//     sprawdzany plik po pliku i dopiero potem publikowany; aplikacja przełącza się na niego,
//     a stara kopia znika na końcu (.leaving). Przerwane lub nieudane przenosiny zostawiają folder
//     tam, gdzie był, nadal w użyciu;
//   • na czas przenosin silnik jest zatrzymany; urządzenie nie bierze zadań;
//   • „Z powrotem do folderu aplikacji” przenosi modele do domyślnego folderu.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	modelsHome = "IamTheSwarm Modele" // własny folder aplikacji w folderze wybranym przez użytkownika
	stagedSfx  = ".arriving"
	leavingSfx = ".leaving"
)

var modelsMoving atomic.Bool

type movedFolder struct {
	Name  string `json:"name"`
	Bytes int64  `json:"bytes"`
	Error string `json:"error,omitempty"`
	Note  string `json:"note,omitempty"`
}

// modelsMove – stan przenosin (jak w studiu: running, folder, postęp, wynik).
type modelsMove struct {
	Running bool          `json:"running"`
	Folder  string        `json:"folder,omitempty"`
	Done    int64         `json:"done"`
	Total   int64         `json:"total"`
	Moved   []movedFolder `json:"moved"`
	Error   string        `json:"error,omitempty"`
}

var (
	moveMu     sync.Mutex
	moveState  modelsMove
	moveCancel atomic.Bool
)

func moveNow() modelsMove {
	moveMu.Lock()
	defer moveMu.Unlock()
	m := moveState
	m.Moved = append([]movedFolder(nil), moveState.Moved...)
	return m
}

func dirSize(p string) int64 {
	var n int64
	filepath.Walk(p, func(_ string, info os.FileInfo, err error) error {
		if err == nil && info.Mode().IsRegular() {
			n += info.Size()
		}
		return nil
	})
	return n
}

// existing – najbliższy istniejący folder ścieżki (bez tworzenia czegokolwiek).
func existing(p string) string {
	for {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
		parent := filepath.Dir(p)
		if parent == p {
			return p
		}
		p = parent
	}
}

func freeAt(p string) uint64 { return sysDiskFree(existing(p)) }

// homeIn – folder modeli w folderze wybranym przez użytkownika: własny folder aplikacji w środku.
func homeIn(picked string) string {
	if strings.EqualFold(filepath.Base(picked), modelsHome) {
		return picked
	}
	return filepath.Join(picked, modelsHome)
}

func defaultModelsDir() string { return defaultDirs().Models }

// sameDisk – czy oba miejsca są na jednym dysku (wtedy nic nie trzeba kopiować).
func sameDisk(a, b string) bool {
	ea, eb := existing(a), existing(b)
	probe := filepath.Join(ea, ".test-dysku-"+newID())
	if os.WriteFile(probe, nil, 0o644) != nil {
		return false
	}
	defer os.Remove(probe)
	moved := filepath.Join(eb, filepath.Base(probe))
	if os.Rename(probe, moved) != nil {
		return false
	}
	os.Rename(moved, probe)
	return true
}

func bytesToCopy(cur, home string) int64 {
	if sameDisk(cur, home) {
		return 0
	}
	return dirSize(cur)
}

// storageInfo – gdzie są modele, ile jest miejsca i ile zajmują.
func (a *App) storageInfo() map[string]any {
	cur := filepath.Clean(a.cfg.Snapshot().Dirs.Models)
	def := filepath.Clean(defaultModelsDir())
	chosen := ""
	if cur != def {
		chosen = cur
	}
	return map[string]any{"directory": cur, "chosen": chosen, "default": def,
		"free": freeAt(cur), "total": sysDiskTotal(existing(cur)), "used": dirSize(cur)}
}

// handleModelsStorage – /api/local/models/storage: GET stan; POST {directory} rozpoczyna przenosiny
// (pusta ścieżka = z powrotem do folderu aplikacji); POST {cancel:true} przerywa.
func (a *App) handleModelsStorage(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		writeJSON(w, 200, map[string]any{"storage": a.storageInfo(), "move": moveNow(), "suggestions": modelDirSuggestions(),
			"os": runtime.GOOS, "android": isAndroid(), "picker": canPickFolder() && fromThisDevice(r)})
		return
	}
	if a.identity(r).Level < lvlOperator {
		httpErr(w, 403, "Brak uprawnień (potrzebna rola: operator)")
		return
	}
	var q struct {
		Directory *string `json:"directory"`
		Cancel    bool    `json:"cancel"`
	}
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	if q.Cancel {
		moveCancel.Store(true)
		writeJSON(w, 200, map[string]any{"move": moveNow()})
		return
	}
	if !a.library.mu.TryLock() {
		httpErr(w, 409, "Trwa operacja na modelach")
		return
	}
	defer a.library.mu.Unlock()
	if moveNow().Running {
		httpErr(w, 409, "modele są już przenoszone")
		return
	}
	a.ag.mu.Lock()
	busy := len(a.ag.active)
	a.ag.mu.Unlock()
	if busy > 0 {
		httpErr(w, 409, "urządzenie liczy zadania – przenieś modele, gdy skończy")
		return
	}
	for _, d := range a.ag.dl.List() {
		if d.Status == "pobieranie" && d.Dir != "downloads" {
			httpErr(w, 409, "trwa pobieranie modelu „"+d.Name+"” – przenieś modele, gdy się skończy albo gdy je anulujesz")
			return
		}
	}
	cur := filepath.Clean(a.cfg.Snapshot().Dirs.Models)
	var target string
	if q.Directory == nil || strings.TrimSpace(*q.Directory) == "" {
		target = filepath.Clean(defaultModelsDir()) // z powrotem do folderu aplikacji
	} else {
		home, err := checkPlace(cur, strings.TrimSpace(*q.Directory))
		if err != nil {
			httpErr(w, 400, err.Error())
			return
		}
		if ents, _ := os.ReadDir(home); len(ents) > 0 {
			httpErr(w, 400, home+" już istnieje i nie jest pusty – usuń go albo wybierz inny folder")
			return
		}
		target = home
		need, free := bytesToCopy(cur, home), freeAt(home)
		if free > 0 && uint64(need) > free {
			httpErr(w, 400, fmt.Sprintf("za mało tam miejsca: do skopiowania %s, wolne %s", fmtBytes(need), fmtBytes(int64(free))))
			return
		}
	}
	if target == cur {
		httpErr(w, 400, "modele już są w tym folderze")
		return
	}
	moveMu.Lock()
	moveState = modelsMove{Running: true, Folder: "Modele"}
	moveMu.Unlock()
	moveCancel.Store(false)
	modelsMoving.Store(true)
	go a.runModelsMove(cur, target)
	writeJSON(w, 200, map[string]any{"move": moveNow()})
}

// checkPlace – wybrany folder: pełna ścieżka, poza obecnym folderem modeli, z prawem zapisu.
func checkPlace(cur, picked string) (string, error) {
	if strings.HasPrefix(picked, "~") {
		h, _ := os.UserHomeDir()
		picked = filepath.Join(h, strings.TrimPrefix(picked, "~"))
	}
	if !filepath.IsAbs(picked) {
		return "", fmt.Errorf("podaj pełną ścieżkę folderu (np. /mnt/dysk albo D:\\)")
	}
	home := filepath.Clean(homeIn(filepath.Clean(picked)))
	if strings.HasPrefix(home, cur+string(os.PathSeparator)) {
		return "", fmt.Errorf("ten folder leży wewnątrz obecnego folderu modeli")
	}
	if err := os.MkdirAll(home, 0o755); err != nil {
		return "", fmt.Errorf("nie można utworzyć %s: %v%s", home, err, androidHint())
	}
	probe := filepath.Join(home, ".zapis-test")
	if err := os.WriteFile(probe, []byte("ok"), 0o644); err != nil {
		return "", fmt.Errorf("nie można zapisywać w %s: %v%s", home, err, androidHint())
	}
	os.Remove(probe)
	return home, nil
}

func androidHint() string {
	if isAndroid() {
		return " (na Androidzie: menu aplikacji → „Dostęp do plików” albo folder aplikacji na karcie pamięci)"
	}
	return ""
}

func (a *App) runModelsMove(cur, target string) {
	defer modelsMoving.Store(false)
	a.ag.be.Stop() // silnik trzyma pliki modeli – zatrzymany na czas przenosin, wczyta model przy następnym zapytaniu
	bytes := dirSize(cur)
	moveMu.Lock()
	moveState.Total = bytes
	moveMu.Unlock()
	err := a.moveModelsTo(cur, target)
	res := movedFolder{Name: "Modele", Bytes: bytes}
	if err == nil && bytes == 0 {
		res.Note = "w poprzednim folderze nie było modeli – nowe będą zapisywane tutaj"
	}
	if err != nil {
		res.Error = err.Error()
	}
	moveMu.Lock()
	moveState = modelsMove{Moved: []movedFolder{res}}
	moveMu.Unlock()
	if err == nil {
		logf("Modele przeniesione do %s", target)
		a.event("ok", a.cfg.Snapshot().Name+": modele przeniesione do "+target)
	} else {
		logf("Modele zostały na miejscu: %v", err)
	}
}

// Dziennik przenosin (przenosiny.json w danych aplikacji): ścieżki kopii w toku (.arriving) i starej
// kopii do usunięcia (.leaving). Po przerwaniu (restart, aktualizacja, wyłączenie) porządek przy starcie
// robi się według niego – folder modeli w konfiguracji może już wskazywać inne miejsce.
type moveJournal struct {
	Staged  string `json:"staged,omitempty"`
	Leaving string `json:"leaving,omitempty"`
}

func journalPath(dataDir string) string { return filepath.Join(dataDir, "przenosiny.json") }

func (a *App) journal(j moveJournal) {
	p := journalPath(a.dataDir)
	if j.Staged == "" && j.Leaving == "" {
		os.Remove(p)
		return
	}
	b, _ := json.Marshal(j)
	if os.WriteFile(p+".tmp", b, 0o644) == nil {
		os.Rename(p+".tmp", p)
	}
}

// moveModelsTo – najpierw cały folder w nowym miejscu, potem przełączenie, na końcu usunięcie starego.
func (a *App) moveModelsTo(cur, target string) error {
	if st, err := os.Stat(target); err == nil && st.IsDir() {
		if ents, _ := os.ReadDir(target); len(ents) > 0 {
			return fmt.Errorf("%s już istnieje i nie jest pusty (zostawiły go przerwane przenosiny albo inna instalacja) – usuń go albo wybierz inny folder", target)
		}
		os.Remove(target)
	}
	os.MkdirAll(filepath.Dir(target), 0o755)
	if _, err := os.Stat(cur); os.IsNotExist(err) { // nie ma jeszcze żadnych modeli – samo przełączenie
		if err := os.MkdirAll(target, 0o755); err != nil {
			return err
		}
		a.cfg.Update(func(c *Config) { c.Dirs.Models = target })
		return nil
	}
	if os.Rename(cur, target) == nil { // ten sam dysk
		a.cfg.Update(func(c *Config) { c.Dirs.Models = target })
		return nil
	}
	staged := target + stagedSfx
	os.RemoveAll(staged)
	a.journal(moveJournal{Staged: staged})
	var done int64
	if err := copyVerified(cur, staged, &done); err != nil {
		os.RemoveAll(staged)
		a.journal(moveJournal{})
		if moveCancel.Load() {
			return fmt.Errorf("przerwano na twoje życzenie")
		}
		return err
	}
	if err := os.Rename(staged, target); err != nil {
		os.RemoveAll(staged)
		a.journal(moveJournal{})
		return fmt.Errorf("nie można opublikować %s: %v", target, err)
	}
	aside := cur + leavingSfx
	a.journal(moveJournal{Leaving: aside})
	a.cfg.Update(func(c *Config) { c.Dirs.Models = target })
	if err := os.Rename(cur, aside); err != nil {
		a.journal(moveJournal{})
		return fmt.Errorf("modele przeniesione, ale starej kopii w %s nie udało się usunąć – usuń ją sam", cur)
	}
	err := os.RemoveAll(aside)
	a.journal(moveJournal{})
	if err != nil {
		return fmt.Errorf("modele przeniesione, ale starej kopii w %s nie udało się usunąć – usuń ją sam", aside)
	}
	return nil
}

// copyVerified – kopia drzewa plik po pliku z postępem; każdy plik sprawdzany co do rozmiaru.
// Dowiązanie w środku zatrzymuje kopiowanie (taki folder nie jest przenoszony).
func copyVerified(src, dst string, done *int64) error {
	return filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if moveCancel.Load() {
			return fmt.Errorf("przerwano")
		}
		rel, _ := filepath.Rel(src, p)
		t := filepath.Join(dst, rel)
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%s jest dowiązaniem do innego miejsca – folder z dowiązaniem nie jest przenoszony", p)
		}
		if info.IsDir() {
			return os.MkdirAll(t, 0o755)
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(t)
		if err != nil {
			return err
		}
		buf := make([]byte, 4<<20)
		for {
			if moveCancel.Load() {
				out.Close()
				return fmt.Errorf("przerwano")
			}
			n, rerr := in.Read(buf)
			if n > 0 {
				if _, werr := out.Write(buf[:n]); werr != nil {
					out.Close()
					return fmt.Errorf("zapis %s: %v", t, werr)
				}
				*done += int64(n)
				moveMu.Lock()
				moveState.Done = *done
				moveMu.Unlock()
			}
			if rerr == io.EOF {
				break
			}
			if rerr != nil {
				out.Close()
				return fmt.Errorf("odczyt %s: %v", p, rerr)
			}
		}
		out.Sync()
		if err := out.Close(); err != nil {
			return err
		}
		if st, err := os.Stat(t); err != nil || st.Size() != info.Size() {
			return fmt.Errorf("%s skopiował się niepełny", t)
		}
		os.Chtimes(t, info.ModTime(), info.ModTime())
		return nil
	})
}

// sweepModelsMove – przy starcie: porządek po przerwanych przenosinach według dziennika
// (.leaving – stara kopia folderu, który już się przeniósł; .arriving – niedokończona kopia,
// nigdy nieużywana). Usuwa tylko ścieżki z tymi końcówkami i nigdy obecnego folderu modeli.
func sweepModelsMove(cfg Config, dataDir string) {
	cur := filepath.Clean(cfg.Dirs.Models)
	paths := []string{cur + leavingSfx, cur + stagedSfx, filepath.Clean(defaultModelsDir()) + leavingSfx}
	if b, err := os.ReadFile(journalPath(dataDir)); err == nil {
		var j moveJournal
		if json.Unmarshal(b, &j) == nil {
			paths = append(paths, j.Staged, j.Leaving)
		}
	}
	for _, p := range paths {
		p = filepath.Clean(p)
		if p != cur && (strings.HasSuffix(p, stagedSfx) || strings.HasSuffix(p, leavingSfx)) {
			if _, err := os.Stat(p); err == nil {
				logf("Usuwam pozostałość przerwanych przenosin modeli: %s", p)
				os.RemoveAll(p)
			}
		}
	}
	os.Remove(journalPath(dataDir))
}

// ensureDirs – przy starcie: foldery modeli, wyników i pobranych są zawsze na miejscu (dotąd powstawały
// tylko przy pierwszej konfiguracji i pierwszym pobraniu). Folder na odłączonym dysku nie jest tworzony
// na pustym punkcie montowania – foldery domyślne zawsze, inne tylko gdy istnieje folder nadrzędny.
func ensureDirs(cfg Config) {
	def := defaultDirs()
	for _, d := range []string{cfg.Dirs.Models, cfg.Dirs.Outputs, cfg.Dirs.Downloads, cfg.Dirs.Cache} {
		if d == "" {
			continue
		}
		if d == def.Models || d == def.Outputs || d == def.Downloads || d == def.Cache {
			os.MkdirAll(d, 0o755)
		} else if st, err := os.Stat(filepath.Dir(d)); err == nil && st.IsDir() {
			os.MkdirAll(d, 0o755)
		}
	}
}

// ---------- wybór folderu ----------

type dirChoice struct {
	Path  string `json:"path"`
	Label string `json:"label"`
	Free  uint64 `json:"free"`
}

// modelDirSuggestions – inne dyski i karty pamięci (dla urządzeń bez okna wyboru folderu).
func modelDirSuggestions() []dirChoice {
	home, _ := os.UserHomeDir()
	var out []dirChoice
	add := func(p, label string) {
		for _, x := range out {
			if x.Path == p {
				return
			}
		}
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			out = append(out, dirChoice{Path: p, Label: label, Free: sysDiskFree(p)})
		}
	}
	switch {
	case isAndroid():
		add("/storage/emulated/0", "pamięć telefonu")
		if ents, err := os.ReadDir("/storage"); err == nil {
			for _, e := range ents {
				if n := e.Name(); e.IsDir() && n != "emulated" && n != "self" {
					add("/storage/"+n+"/Android/data/pl.iamtheswarm.app/files", "karta pamięci "+n+" – folder aplikacji (bez dodatkowych uprawnień)")
					add("/storage/"+n, "karta pamięci "+n+" (wymaga dostępu do plików)")
				}
			}
		}
	case runtime.GOOS == "windows":
		for c := 'C'; c <= 'Z'; c++ {
			add(string(c)+`:\`, "dysk "+string(c)+":")
		}
	case runtime.GOOS == "darwin":
		add(home, "folder domowy")
		if ents, err := os.ReadDir("/Volumes"); err == nil {
			for _, e := range ents {
				add(filepath.Join("/Volumes", e.Name()), "dysk "+e.Name())
			}
		}
	default:
		add(home, "folder domowy")
		user := filepath.Base(home)
		for _, base := range []string{"/mnt", "/media/" + user, "/run/media/" + user} {
			if ents, err := os.ReadDir(base); err == nil {
				for _, e := range ents {
					add(filepath.Join(base, e.Name()), "dysk "+e.Name())
				}
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Free > out[j].Free })
	return out
}

// canPickFolder – czy na tym urządzeniu da się otworzyć systemowe okno wyboru folderu.
func canPickFolder() bool {
	switch {
	case isAndroid():
		return false
	case runtime.GOOS == "windows", runtime.GOOS == "darwin":
		return true
	}
	return lookOK("kdialog") || lookOK("zenity") || lookOK("yad")
}

func lookOK(b string) bool { _, err := exec.LookPath(b); return err == nil }

var pickMu sync.Mutex

// pickFolder – systemowe okno wyboru folderu na ekranie tego urządzenia ("" = anulowano).
func pickFolder(title, start string) (string, error) {
	title = L(title)
	if !pickMu.TryLock() {
		return "", fmt.Errorf("okno wyboru folderu jest już otwarte")
	}
	defer pickMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	var cmd *exec.Cmd
	switch {
	case runtime.GOOS == "windows":
		// texts go in environment variables, never inside the script (PowerShell also treats the
		// typographic quotes ‘ ’ as quotes – a folder name could end the string and add commands)
		ps := `Add-Type -AssemblyName System.Windows.Forms; $d=New-Object System.Windows.Forms.FolderBrowserDialog; ` +
			`$d.Description=$env:SWARM_PICK_TITLE; $d.ShowNewFolderButton=$true; $d.SelectedPath=$env:SWARM_PICK_START; ` +
			`$f=New-Object System.Windows.Forms.Form; $f.TopMost=$true; if($d.ShowDialog($f) -eq 'OK'){[Console]::Out.Write($d.SelectedPath)}`
		cmd = exec.CommandContext(ctx, "powershell", "-NoProfile", "-STA", "-Command", ps)
		cmd.Env = append(os.Environ(), "SWARM_PICK_TITLE="+title, "SWARM_PICK_START="+start)
		hideWindow(cmd)
	case runtime.GOOS == "darwin":
		cmd = exec.CommandContext(ctx, "osascript", "-e", `POSIX path of (choose folder with prompt "`+strings.ReplaceAll(title, `"`, "'")+`")`)
	case lookOK("kdialog"):
		cmd = exec.CommandContext(ctx, "kdialog", "--title", title, "--getexistingdirectory", start)
	case lookOK("zenity"):
		cmd = exec.CommandContext(ctx, "zenity", "--file-selection", "--directory", "--title="+title, "--filename="+start+"/")
	default:
		cmd = exec.CommandContext(ctx, "yad", "--file", "--directory", "--title="+title, "--filename="+start+"/")
	}
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 {
			return "", nil // anulowano
		}
		return "", fmt.Errorf("okno wyboru folderu się nie otworzyło: %v", err)
	}
	p := strings.TrimSpace(string(out))
	if len(p) > 3 {
		p = strings.TrimRight(p, `/\`)
	}
	return p, nil
}

// handleModelsPick – /api/local/models/pick {path?}: folder wybrany w oknie (albo podany) –
// gdzie trafią modele, ile miejsca jest tam i ile trzeba skopiować. Nic się nie przenosi.
func (a *App) handleModelsPick(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Path string `json:"path"`
	}
	readJSON(r, &q)
	cur := filepath.Clean(a.cfg.Snapshot().Dirs.Models)
	picked := strings.TrimSpace(q.Path)
	if picked == "" {
		if !canPickFolder() || !fromThisDevice(r) {
			httpErr(w, 400, "okno wyboru folderu działa tylko na samym urządzeniu – wpisz ścieżkę")
			return
		}
		p, err := pickFolder("Folder na modele roju", filepath.Dir(cur))
		if err != nil {
			httpErr(w, 500, err.Error())
			return
		}
		if p == "" {
			writeJSON(w, 200, map[string]any{"picked": false})
			return
		}
		picked = p
	}
	if strings.HasPrefix(picked, "~") {
		h, _ := os.UserHomeDir()
		picked = filepath.Join(h, strings.TrimPrefix(picked, "~"))
	}
	if !filepath.IsAbs(picked) {
		httpErr(w, 400, "podaj pełną ścieżkę folderu")
		return
	}
	home := homeIn(filepath.Clean(picked))
	if home == cur {
		httpErr(w, 400, "modele już są w tym folderze")
		return
	}
	writeJSON(w, 200, map[string]any{"picked": true, "path": picked, "directory": home,
		"free": freeAt(home), "total": sysDiskTotal(existing(home)), "copy": bytesToCopy(cur, home)})
}
