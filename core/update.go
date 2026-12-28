package main

// Aktualizacje aplikacji z wydań na GitHubie.
//
// Koordynator co 6 godzin (albo na żądanie) sprawdza najnowsze wydanie w wybranym kanale
// (beta albo stabilna). Każde urządzenie porównuje skrót SHA-256 swojego rdzenia ze skrótem
// rdzenia w wydaniu (GitHub podaje go przy każdym pliku) – różny i nowszy = jest aktualizacja.
// Instalacja:
//   Android – rdzeń pobiera APK, aplikacja instaluje go (PackageInstaller),
//   Windows – rdzeń pobiera ZIP, aplikacja podmienia pliki i uruchamia się ponownie,
//   Linux (.deb) – usługa systemowa (root) sama pobiera i instaluje paczkę z tego repozytorium,
//   sam plik wykonywalny – podmiana pliku i ponowne uruchomienie.
// „Aktualizuj wszystkie” robi to po kolei, urządzenie po urządzeniu (koordynator na końcu),
// żeby rój cały czas działał.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// Ustawiane przy kompilacji w GitHub Actions (-ldflags -X).
var (
	appBuild     = ""
	appBuildTime = ""
	llamaTag     = "" // wersja wbudowanego llama.cpp (ustawiana przy budowaniu)
)

// The numeric repository ID is stable across owner and repository renames.
const updateRepoID int64 = 1481436638
const updateRepoAPI = "https://api.github.com/repositories/1481436638"

var updateRepoName = regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9_.-]+package main

// Aktualizacje aplikacji z wydań na GitHubie.
//
// Koordynator co 6 godzin (albo na żądanie) sprawdza najnowsze wydanie w wybranym kanale
// (beta albo stabilna). Każde urządzenie porównuje skrót SHA-256 swojego rdzenia ze skrótem
// rdzenia w wydaniu (GitHub podaje go przy każdym pliku) – różny i nowszy = jest aktualizacja.
// Instalacja:
//   Android – rdzeń pobiera APK, aplikacja instaluje go (PackageInstaller),
//   Windows – rdzeń pobiera ZIP, aplikacja podmienia pliki i uruchamia się ponownie,
//   Linux (.deb) – usługa systemowa (root) sama pobiera i instaluje paczkę z tego repozytorium,
//   sam plik wykonywalny – podmiana pliku i ponowne uruchomienie.
// „Aktualizuj wszystkie” robi to po kolei, urządzenie po urządzeniu (koordynator na końcu),
// żeby rój cały czas działał.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// Ustawiane przy kompilacji w GitHub Actions (-ldflags -X).
var (
	appBuild     = ""
	appBuildTime = ""
	llamaTag     = "" // wersja wbudowanego llama.cpp (ustawiana przy budowaniu)
)

)

func decodeUpdateRepo(body io.Reader) (string, error) {
	var metadata struct {
		ID       int64  `json:"id"`
		FullName string `json:"full_name"`
	}
	if err := json.NewDecoder(io.LimitReader(body, 1<<20)).Decode(&metadata); err != nil {
		return "", err
	}
	if metadata.ID != updateRepoID || !updateRepoName.MatchString(metadata.FullName) {
		return "", fmt.Errorf("GitHub: invalid project identity")
	}
	parts := strings.Split(metadata.FullName, "/")
	if parts[1] == "." || parts[1] == ".." {
		return "", fmt.Errorf("GitHub: invalid project path")
	}
	return metadata.FullName, nil
}

func resolveUpdateRepo(ctx context.Context, client *http.Client) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, updateRepoAPI, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "IamTheSwarm/"+appVersion)
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub: %s", resp.Status)
	}
	return decodeUpdateRepo(resp.Body)
}

// Only allow release assets from the repository resolved by its stable ID.
func validUpdateAssetURL(raw, repo string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != "github.com" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	prefix := "/" + repo + "/releases/download/"
	if !strings.HasPrefix(u.Path, prefix) {
		return false
	}
	parts := strings.Split(strings.TrimPrefix(u.Path, prefix), "/")
	return len(parts) == 2 && reTag.MatchString(parts[0]) && parts[1] != "" && parts[1] != "." && parts[1] != ".."
}
const exitUpdate = 76 // pakiet aktualizacji gotowy – aplikacja (Android/Windows) go instaluje

type RelAsset struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Digest string `json:"digest"` // sha256:…
	Size   int64  `json:"size"`
}

type Release struct {
	Tag        string              `json:"tag"`
	ProjectURL string              `json:"projectURL,omitempty"`
	Name       string              `json:"name"`
	Prerelease bool                `json:"prerelease"`
	Published  time.Time           `json:"published"`
	Assets     map[string]RelAsset `json:"assets"`
}

type UpdateInfo struct {
	Checked time.Time `json:"checked"`
	Error   string    `json:"error,omitempty"`
	Beta    *Release  `json:"beta,omitempty"`
	Stable  *Release  `json:"stable,omitempty"`
}

type UpdateRun struct {
	Active  bool      `json:"active"`
	Tag     string    `json:"tag"`
	Queue   []string  `json:"queue"`
	Current string    `json:"current"`
	Started time.Time `json:"started"` // początek aktualizacji bieżącego urządzenia
	Done    []string  `json:"done"`
	Failed  []string  `json:"failed"`
	By      string    `json:"by"`
}

// UpdateStatus – w raporcie każdego urządzenia.
type UpdateStatus struct {
	Version   string  `json:"version"`
	Build     string  `json:"build"`
	Kind      string  `json:"kind"` // android | windows | deb | binary
	Digest    string  `json:"digest"`
	Available string  `json:"available,omitempty"` // tag nowszego wydania
	State     string  `json:"state,omitempty"`     // downloading | installing | error
	Progress  float64 `json:"progress,omitempty"`
	Error     string  `json:"error,omitempty"`
	// czy system zainstaluje aktualizację bez okna z pytaniem: silent | once (pierwszy raz trzeba potwierdzić) |
	// permission (Android: brak zgody na instalowanie) | ask (system zawsze pyta) | "" = nie dotyczy (bez pytania)
	Silent string `json:"silent,omitempty"`
}

func (s *State) channelRelease() *Release {
	if s.Settings.UpdateChannel == "stable" {
		return s.Update.Stable
	}
	return s.Update.Beta
}

// ---------- sprawdzanie wydań (koordynator) ----------

func fetchReleases(ctx context.Context) (beta, stable *Release, err error) {
	repo, err := resolveUpdateRepo(ctx, httpClient)
	if err != nil {
		return nil, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+repo+"/releases?per_page=30", nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "IamTheSwarm/"+appVersion)
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, nil, fmt.Errorf("GitHub: %s", resp.Status)
	}
	var raw []struct {
		Tag        string    `json:"tag_name"`
		Name       string    `json:"name"`
		Draft      bool      `json:"draft"`
		Prerelease bool      `json:"prerelease"`
		Published  time.Time `json:"published_at"`
		Assets     []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
			Size   int64  `json:"size"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, nil, err
	}
	sort.Slice(raw, func(i, j int) bool { return raw[i].Published.After(raw[j].Published) })
	for _, r := range raw {
		if r.Draft || len(r.Assets) == 0 {
			continue // szkic albo nieudane wydanie bez plików – nie przesłania poprzedniego
		}
		rel := &Release{Tag: r.Tag, ProjectURL: "https://github.com/" + repo, Name: r.Name, Prerelease: r.Prerelease, Published: r.Published, Assets: map[string]RelAsset{}}
		for _, a := range r.Assets {
			rel.Assets[a.Name] = RelAsset{Name: a.Name, URL: a.URL, Digest: a.Digest, Size: a.Size}
		}
		if beta == nil {
			beta = rel // kanał beta = najnowsze wydanie w ogóle
		}
		if stable == nil && !r.Prerelease {
			stable = rel
		}
		if beta != nil && stable != nil {
			break
		}
	}
	return beta, stable, nil
}

func (a *App) checkUpdates() error {
	ctx, cancel := context.WithTimeout(a.ctx, 30*time.Second)
	defer cancel()
	beta, stable, err := fetchReleases(ctx)
	_, aerr := a.cl.Apply(func(st *State) {
		st.Update.Checked = time.Now()
		if err != nil {
			st.Update.Error = err.Error()
			return
		}
		st.Update.Error = ""
		prev := st.channelRelease()
		st.Update.Beta, st.Update.Stable = beta, stable
		if cur := st.channelRelease(); cur != nil && (prev == nil || prev.Tag != cur.Tag) {
			st.addEvent("info", "Dostępne wydanie "+cur.Tag+" ("+map[bool]string{true: "beta", false: "stabilne"}[cur.Prerelease]+")")
		}
	})
	if aerr != nil {
		return aerr
	}
	return err
}

// updateLoop – koordynator: sprawdzanie co 6 h, automatyczna instalacja, kolejka „po kolei”.
func (a *App) updateLoop() {
	lastCheck := time.Time{}
	for {
		time.Sleep(10 * time.Second)
		if !a.cl.IsLeader() {
			continue
		}
		var checked time.Time
		a.cl.View(func(s *State) { checked = s.Update.Checked })
		if time.Since(checked) > 6*time.Hour && time.Since(lastCheck) > 30*time.Minute {
			lastCheck = time.Now()
			a.checkUpdates()
		}
		a.autoUpdate()
		a.stepUpdateRun()
	}
}

// outdated – urządzenia (działające), które mają starszą wersję niż wydanie w kanale.
func (a *App) outdated() (string, []string) {
	reports := a.cl.Reports()
	var tag string
	var ids []string
	a.cl.View(func(s *State) {
		rel := s.channelRelease()
		if rel == nil {
			return
		}
		tag = rel.Tag
		for id := range s.Nodes {
			r := reports[id]
			if r != nil && time.Since(r.ReceivedAt) < 20*time.Second && r.Update.Available == rel.Tag {
				ids = append(ids, id)
			}
		}
	})
	return tag, ids
}

func (a *App) autoUpdate() {
	var mode string
	var run UpdateRun
	a.cl.View(func(s *State) { mode, run = s.Settings.UpdateAuto, s.UpdateRun })
	if run.Active {
		return
	}
	tag, ids := a.outdated()
	if mode != "install" { // tylko urządzenia z „aktualizuj bez pytania”
		var silent []string
		a.cl.View(func(s *State) {
			for _, id := range ids {
				if s.Settings.UpdateSilent[id] {
					silent = append(silent, id)
				}
			}
		})
		ids = silent
	}
	if len(ids) == 0 || run.Tag == tag { // ten sam tag już przerabialiśmy
		return
	}
	a.startUpdateRun(tag, ids, map[bool]string{true: "automatycznie", false: "automatycznie – urządzenia bez pytania"}[mode == "install"])
}

func (a *App) startUpdateRun(tag string, ids []string, by string) {
	self := a.self.ID
	sort.Slice(ids, func(i, j int) bool { return ids[j] == self && ids[i] != self }) // koordynator na końcu
	a.cl.Apply(func(st *State) {
		st.UpdateRun = UpdateRun{Active: true, Tag: tag, Queue: ids, By: by}
		st.addEvent("info", fmt.Sprintf("Aktualizacja do %s: %d urządz. po kolei (%s)", tag, len(ids), by))
	})
}

func (a *App) stepUpdateRun() {
	var run UpdateRun
	a.cl.View(func(s *State) { run = s.UpdateRun })
	if !run.Active {
		return
	}
	reports := a.cl.Reports()
	if run.Current != "" {
		r := reports[run.Current]
		upToDate := r != nil && time.Since(r.ReceivedAt) < 20*time.Second && r.Update.Available == "" && r.Update.State == "" && time.Since(run.Started) > 15*time.Second
		limit := 15 * time.Minute
		a.cl.View(func(s *State) {
			if s.Settings.UpdateRestart != "now" { // urządzenie najpierw kończy zadania
				limit += time.Duration(maxInt(1, s.Settings.UpdateDrainMin)) * time.Minute
			}
		})
		failed := (r != nil && r.Update.State == "error") || time.Since(run.Started) > limit
		if !upToDate && !failed {
			return
		}
		cur := run.Current
		a.cl.Apply(func(st *State) {
			if upToDate {
				st.UpdateRun.Done = append(st.UpdateRun.Done, cur)
				st.addEvent("ok", "Zaktualizowano "+st.nodeName(cur)+" do "+st.UpdateRun.Tag)
			} else {
				st.UpdateRun.Failed = append(st.UpdateRun.Failed, cur)
				msg := "brak odpowiedzi"
				if r != nil && r.Update.Error != "" {
					msg = r.Update.Error
				}
				st.addEvent("error", "Aktualizacja "+st.nodeName(cur)+" nieudana: "+msg)
				// kanarek: nie rozsyłaj tej samej wersji na resztę roju po niepowodzeniu –
				// jeden zły build nie powinien położyć wszystkich. Resztę pomijamy, użytkownik
				// sprawdza i w razie czego uruchamia „Aktualizuj wszystkie” jeszcze raz.
				if skipped := len(st.UpdateRun.Queue); skipped > 0 {
					st.addEvent("warn", fmt.Sprintf("Aktualizacja wstrzymana po niepowodzeniu – pominięto %d pozostałych urządzeń. Sprawdź, zanim wznowisz.", skipped))
					st.UpdateRun.Queue = nil
				}
				st.UpdateRun.Active = false
			}
			st.UpdateRun.Current = ""
		})
		return
	}
	if len(run.Queue) == 0 {
		a.cl.Apply(func(st *State) {
			st.UpdateRun.Active = false
			st.addEvent("ok", fmt.Sprintf("Aktualizacja zakończona: %d gotowe, %d nieudane", len(st.UpdateRun.Done), len(st.UpdateRun.Failed)))
		})
		return
	}
	next := run.Queue[0]
	a.cl.Apply(func(st *State) {
		st.UpdateRun.Queue = st.UpdateRun.Queue[1:]
		st.UpdateRun.Current = next
		st.UpdateRun.Started = time.Now()
	})
	go func() {
		if err := a.askNodeUpdate(next); err != nil {
			logf("Aktualizacja %s: %v", next, err)
		}
	}()
}

// askNodeUpdate – polecenie „zaktualizuj się” dla urządzenia (także dla siebie).
func (a *App) askNodeUpdate(id string) error {
	body := map[string]any{"action": "install"}
	if id == a.self.ID {
		go a.ag.upd.install(a)
		return nil
	}
	var addr string
	a.cl.View(func(s *State) {
		if n := s.Nodes[id]; n != nil {
			addr = n.HTTP
		}
	})
	if addr == "" {
		return fmt.Errorf("nieznane urządzenie")
	}
	req, _ := http.NewRequest("POST", "http://"+addr+"/api/local/update", jsonBody(body))
	req.Header.Set("Authorization", "Bearer "+a.cfg.Snapshot().ClusterKey)
	req.Header.Set("X-Swarm-Node", "1")
	req.Header.Set("X-Swarm-User", "aktualizacja")
	req.Header.Set("X-Swarm-Role", "admin")
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 400))
		return fmt.Errorf("urządzenie odpowiedziało %s: %s", resp.Status, strings.TrimSpace(string(b)))
	}
	logf("Aktualizacja: polecenie instalacji wysłane do %s", addr)
	return nil
}

// /api/updates – panel: stan, „Sprawdź teraz”, „Aktualizuj wszystkie”, „Przerwij”.
func (a *App) handleUpdates(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		var q struct{ Action, Node string }
		readJSON(r, &q)
		who := r.Header.Get("X-Swarm-User")
		switch q.Action {
		case "check":
			if err := a.checkUpdates(); err != nil {
				httpErr(w, 502, "Nie udało się sprawdzić wydań: "+err.Error())
				return
			}
		case "all":
			tag, ids := a.outdated()
			if len(ids) == 0 {
				httpErr(w, 400, "Wszystkie działające urządzenia są aktualne")
				return
			}
			a.startUpdateRun(tag, ids, who)
		case "node":
			tag, ids := a.outdated()
			if !containsStr(ids, q.Node) {
				httpErr(w, 400, "To urządzenie jest aktualne albo niedostępne")
				return
			}
			var run UpdateRun
			a.cl.View(func(s *State) { run = s.UpdateRun })
			if run.Active {
				a.cl.Apply(func(st *State) { st.UpdateRun.Queue = appendUnique(st.UpdateRun.Queue, q.Node) })
			} else {
				a.startUpdateRun(tag, []string{q.Node}, who)
			}
		case "stop":
			a.cl.Apply(func(st *State) {
				st.UpdateRun.Queue = nil
				st.addEvent("info", "Kolejka aktualizacji przerwana ("+who+")")
			})
		default:
			httpErr(w, 400, "akcja: check | all | node | stop")
			return
		}
	}
	var u UpdateInfo
	var run UpdateRun
	a.cl.View(func(s *State) { u, run = s.Update, s.UpdateRun })
	writeJSON(w, 200, map[string]any{"update": u, "run": run})
}

// ---------- urządzenie ----------

type updater struct {
	mu     sync.Mutex
	digest string
	kind   string
	st     UpdateStatus
	busy   bool
}

func newUpdater() *updater {
	u := &updater{kind: installKind()}
	if exe, err := os.Executable(); err == nil {
		if f, err := os.Open(exe); err == nil {
			h := sha256.New()
			io.Copy(h, f)
			f.Close()
			u.digest = hex.EncodeToString(h.Sum(nil))
		}
	}
	return u
}

func installKind() string {
	switch os.Getenv("SWARM_SHELL") {
	case "android":
		return "android"
	case "windows":
		return "windows"
	}
	if exe, err := os.Executable(); err == nil && strings.HasPrefix(exe, "/usr/lib/iamtheswarm/") {
		return "deb"
	}
	return "binary"
}

func coreAssetName() string {
	osn := runtime.GOOS
	if isAndroid() {
		osn = "android"
	}
	n := "swarm-" + osn + "-" + runtime.GOARCH
	if osn == "windows" {
		n += ".exe"
	}
	return n
}

// pkgArch – nazwa architektury w paczkach Linuksa.
func pkgArch(kind string) string {
	deb := map[string]string{"amd64": "amd64", "arm64": "arm64", "arm": "armhf", "386": "i386", "riscv64": "riscv64"}
	rpm := map[string]string{"amd64": "x86_64", "arm64": "aarch64", "arm": "armv7hl", "386": "i686", "riscv64": "riscv64"}
	if kind == "rpm" {
		return rpm[runtime.GOARCH]
	}
	return deb[runtime.GOARCH]
}

// linuxPkgFormat – czym zainstalowano aplikację: deb albo rpm.
func linuxPkgFormat() string {
	if fileExists("/var/lib/dpkg/info/iamtheswarm.list") {
		return "deb"
	}
	if _, err := exec.LookPath("rpm"); err == nil {
		if exec.Command("rpm", "-q", "iamtheswarm").Run() == nil {
			return "rpm"
		}
	}
	return "deb"
}

// linuxPkgAsset – paczka .deb/.rpm wydania dla tego komputera.
func linuxPkgAsset(assets map[string]RelAsset) (RelAsset, bool) {
	f := linuxPkgFormat()
	for n, a := range assets {
		if f == "deb" && strings.HasPrefix(n, "iamtheswarm_") && strings.HasSuffix(n, "_"+pkgArch("deb")+".deb") {
			return a, true
		}
		if f == "rpm" && strings.HasPrefix(n, "iamtheswarm-") && strings.HasSuffix(n, "."+pkgArch("rpm")+".rpm") {
			return a, true
		}
	}
	return RelAsset{}, false
}

// androidAPK – APK dla architektury telefonu (z zapasowym uniwersalnym).
func androidAPK() []string {
	abi := map[string]string{"arm64": "arm64", "arm": "armv7", "amd64": "x86_64", "386": "x86"}[runtime.GOARCH]
	return []string{"IamTheSwarm-android-" + abi + ".apk", "IamTheSwarm-android-universal.apk"}
}

func windowsZip() string {
	return "IamTheSwarm-windows-" + map[string]string{"amd64": "x64", "arm64": "arm64", "386": "x86"}[runtime.GOARCH] + ".zip"
}

func (u *updater) packageAsset(rel *Release) (RelAsset, bool) {
	switch u.kind {
	case "android":
		for _, n := range androidAPK() {
			if a, ok := rel.Assets[n]; ok {
				return a, true
			}
		}
		return RelAsset{}, false
	case "windows":
		a, ok := rel.Assets[windowsZip()]
		return a, ok
	case "deb":
		return linuxPkgAsset(rel.Assets)
	}
	a, ok := rel.Assets[coreAssetName()]
	return a, ok
}

// newer – wydanie ma inny rdzeń niż ten i nie jest starsze od tej kompilacji.
func (u *updater) newer(rel *Release) bool {
	if rel == nil || u.digest == "" {
		return false
	}
	core, ok := rel.Assets[coreAssetName()]
	if !ok || core.Digest == "" || strings.TrimPrefix(core.Digest, "sha256:") == u.digest {
		return false
	}
	if cmpVersion(rel.Tag, appVersion, appBuild) < 0 {
		return false // starsza wersja – bez cofania
	}
	if bt, err := time.Parse(time.RFC3339, appBuildTime); err == nil && !rel.Published.After(bt) {
		return false // starsze wydanie (np. stabilne sprzed tej bety) – bez cofania wersji
	}
	_, ok = u.packageAsset(rel)
	return ok
}

func (u *updater) status(rel *Release) UpdateStatus {
	u.mu.Lock()
	defer u.mu.Unlock()
	s := u.st
	s.Version, s.Build, s.Kind = appVersion, appBuild, u.kind
	if len(u.digest) > 12 {
		s.Digest = u.digest[:12]
	}
	if u.newer(rel) {
		s.Available = rel.Tag
	}
	s.Silent = u.silentCaps()
	return s
}

// silentCaps – czy instalacja przejdzie bez pytania systemu. Linux (.deb) instaluje usługa systemowa,
// Windows podmienia pliki w folderze użytkownika, sam plik – bez pytania; Android raportuje to w caps.json.
func (u *updater) silentCaps() string {
	if u.kind != "android" {
		return "silent"
	}
	b, err := os.ReadFile(filepath.Join(os.Getenv("SWARM_UPDATE_DIR"), "caps.json"))
	if err != nil {
		return "once" // starsza aplikacja albo jeszcze nie zapisała – zakładamy jednorazowe potwierdzenie
	}
	var c struct{ Silent string }
	json.Unmarshal(b, &c)
	return c.Silent
}

func (u *updater) set(f func(s *UpdateStatus)) {
	u.mu.Lock()
	f(&u.st)
	u.mu.Unlock()
}

// install – pobranie i instalacja wydania z kanału roju.
func (u *updater) install(a *App) {
	u.mu.Lock()
	if u.busy {
		u.mu.Unlock()
		return
	}
	u.busy = true
	u.mu.Unlock()
	defer func() { u.mu.Lock(); u.busy = false; u.mu.Unlock() }()
	fail := func(err error) {
		logf("Aktualizacja nieudana: %v", err)
		u.set(func(s *UpdateStatus) { s.State, s.Error = "error", err.Error() })
	}
	var rel *Release
	a.cl.View(func(s *State) { rel = s.channelRelease() })
	if !u.newer(rel) {
		u.set(func(s *UpdateStatus) { s.State, s.Error = "", "" })
		return
	}
	logf("Aktualizacja do %s (%s)", rel.Tag, u.kind)
	u.set(func(s *UpdateStatus) { s.State, s.Error, s.Progress = "downloading", "", 0 })

	drain, drainMin, keepModels := a.updateRestartPolicy()
	defer a.ag.draining.Store(false) // gdy aktualizacja się nie uda – wracamy do pracy
	if drain && u.kind == "deb" {
		u.set(func(s *UpdateStatus) { s.State = "draining" })
		a.drainForUpdate(drainMin, nil)
	}
	if u.kind == "deb" {
		// usługa systemowa (root) sama pobiera paczkę z repozytorium i ją instaluje
		if err := os.WriteFile("/var/lib/iamtheswarm/update-request", []byte(rel.Tag+"\n"), 0o666); err != nil {
			fail(fmt.Errorf("brak usługi aktualizacji (zainstaluj ręcznie najnowszą paczkę .deb): %v", err))
			return
		}
		u.set(func(s *UpdateStatus) { s.State = "installing" })
		started := time.Now()
		deadline := time.Now().Add(12 * time.Minute)
		for time.Now().Before(deadline) {
			time.Sleep(5 * time.Second)
			if fi, err := os.Stat("/var/lib/iamtheswarm/update.status"); err != nil || fi.ModTime().Before(started) {
				continue // usługa jeszcze nie ruszyła
			}
			if b, err := os.ReadFile("/var/lib/iamtheswarm/update.status"); err == nil {
				line := strings.TrimSpace(string(b))
				if strings.HasPrefix(line, "error") {
					fail(fmt.Errorf("%s", strings.TrimSpace(strings.TrimPrefix(line, "error"))))
					return
				}
			}
			// po instalacji rdzeń wykryje nowy plik i uruchomi się ponownie (watchBinary)
		}
		fail(fmt.Errorf("instalacja trwa zbyt długo"))
		return
	}

	asset, _ := u.packageAsset(rel)
	dir := os.Getenv("SWARM_UPDATE_DIR")
	if dir == "" {
		dir = filepath.Join(a.dataDir, "update")
	}
	os.MkdirAll(dir, 0o755)
	dst := filepath.Join(dir, asset.Name)
	if err := a.downloadUpdate(asset, dst, func(p float64) { u.set(func(s *UpdateStatus) { s.Progress = p }) }); err != nil {
		fail(err)
		return
	}
	if err := a.verifyReleaseSignature(rel, asset, dst); err != nil { // autentyczność (gdy włączone podpisywanie)
		os.Remove(dst)
		fail(err)
		return
	}
	if drain {
		u.set(func(s *UpdateStatus) { s.State = "draining" })
		a.drainForUpdate(drainMin, nil)
	}
	u.set(func(s *UpdateStatus) { s.State = "installing" })
	switch u.kind {
	case "android", "windows":
		ready, _ := json.Marshal(map[string]string{"file": dst, "tag": rel.Tag})
		os.WriteFile(filepath.Join(dir, "ready.json"), ready, 0o644)
		logf("Pakiet %s gotowy – aplikacja go zainstaluje", rel.Tag)
		time.Sleep(500 * time.Millisecond)
		// cała aplikacja jest wymieniana (APK / folder Windows) – silnik nie może działać z plików, które znikną
		a.shutdownAll()
		markCleanExit()
		os.Exit(exitUpdate)
	default: // sam plik wykonywalny
		exe, err := os.Executable()
		if err == nil {
			exe, _ = filepath.EvalSymlinks(exe)
			markUpdatePending(a.dataDir, exe, rel.Tag) // kopia .prev + znacznik do ewentualnego rollbacku
			os.Chmod(dst, 0o755)
			if err = os.Rename(dst, exe); err != nil {
				err = copyFile(dst, exe+".new")
				if err == nil {
					err = os.Rename(exe+".new", exe)
				}
			}
		}
		if err != nil {
			fail(fmt.Errorf("nie mogę podmienić pliku %s: %v", exe, err))
			return
		}
		logf("Zaktualizowano plik rdzenia – ponowne uruchomienie (modele: %s)", map[bool]string{true: "działają dalej", false: "wczytywane od nowa"}[keepModels])
		os.WriteFile(skipGateMarker(a.dataDir), []byte("update"), 0o644)
		a.restartKeep(exitRestart, keepModels)
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return err
}

// downloadVerified – pobranie z GitHuba z kontrolą SHA-256 (skrót podaje GitHub przy pliku wydania).
func downloadVerified(a RelAsset, dst string, progress func(float64)) error {
	want := strings.TrimPrefix(a.Digest, "sha256:")
	if decoded, err := hex.DecodeString(want); err != nil || len(decoded) != sha256.Size || !strings.HasPrefix(a.Digest, "sha256:") {
		return fmt.Errorf("brak prawidłowego skrótu SHA-256 – przerwano")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	repo, err := resolveUpdateRepo(ctx, httpClient)
	if err != nil {
		return err
	}
	if !validUpdateAssetURL(a.URL, repo) {
		return fmt.Errorf("obcy adres pliku – przerwano")
	}
	resp, err := httpClient.Get(a.URL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("pobieranie: %s", resp.Status)
	}
	return saveVerified(resp.Body, a.Size, want, dst, progress)
}

// saveVerified – zapis pobieranego pliku z kontrolą SHA-256.
func saveVerified(body io.Reader, size int64, want, dst string, progress func(float64)) error {
	f, err := os.Create(dst + ".part")
	if err != nil {
		return err
	}
	h := sha256.New()
	var done int64
	buf := make([]byte, 256<<10)
	for {
		n, rerr := body.Read(buf)
		if n > 0 {
			f.Write(buf[:n])
			h.Write(buf[:n])
			done += int64(n)
			if size > 0 && progress != nil {
				progress(float64(done) / float64(size))
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			return rerr
		}
	}
	f.Close()
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		os.Remove(dst + ".part")
		return fmt.Errorf("plik uszkodzony (zły skrót SHA-256)")
	}
	return os.Rename(dst+".part", dst)
}

// handleLocalUpdate – /api/local/update (urządzenie): stan i „zainstaluj”.
// watchBinary – Linux: paczka .deb podmieniła plik rdzenia (aktualizacja z usługi albo apt) →
// uruchamiamy się ponownie z nową wersją (systemd wznawia usługę).
func (a *App) watchBinary() {
	if k := installKind(); k != "deb" && k != "binary" {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	st0, err := os.Stat(exe)
	if err != nil {
		return
	}
	for range time.Tick(10 * time.Second) {
		st, err := os.Stat(exe)
		if err != nil || (st.ModTime().Equal(st0.ModTime()) && st.Size() == st0.Size()) {
			continue
		}
		time.Sleep(3 * time.Second) // dpkg kończy instalację
		logf("Zainstalowano nową wersję – ponowne uruchomienie")
		os.WriteFile(skipGateMarker(a.dataDir), []byte("update"), 0o644)
		_, _, keepModels := a.updateRestartPolicy()
		a.restartKeep(exitRestart, keepModels)
	}
}

// ---------- Linux: usługa systemowa instalująca paczkę .deb (uruchamiana jako root) ----------

var reTag = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-beta\.[0-9]+)?$`)

func runSystemUpdate() int {
	status := func(s string) {
		os.WriteFile("/var/lib/iamtheswarm/update.status", []byte(s+"\n"), 0o644)
		fmt.Println(s)
	}
	b, err := os.ReadFile("/var/lib/iamtheswarm/update-request")
	if err != nil {
		return 0
	}
	tag := strings.TrimSpace(string(b))
	os.Remove("/var/lib/iamtheswarm/update-request")
	if !reTag.MatchString(tag) {
		status("error nieprawidłowe wydanie")
		return 1
	}
	status("installing " + tag)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	repo, err := resolveUpdateRepo(ctx, httpClient)
	if err != nil {
		status("error " + err.Error())
		return 1
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+repo+"/releases/tags/"+tag, nil)
	if err != nil {
		status("error " + err.Error())
		return 1
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "IamTheSwarm-updater")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		status("error " + err.Error())
		return 1
	}
	var rel struct {
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
			Size   int64  `json:"size"`
		} `json:"assets"`
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		status("error GitHub: " + resp.Status)
		return 1
	}
	err = json.NewDecoder(resp.Body).Decode(&rel)
	resp.Body.Close()
	if err != nil {
		status("error " + err.Error())
		return 1
	}
	all := map[string]RelAsset{}
	for _, x := range rel.Assets {
		all[x.Name] = RelAsset{Name: x.Name, URL: x.URL, Digest: x.Digest, Size: x.Size}
	}
	asset, ok := linuxPkgAsset(all)
	if !ok {
		status("error w wydaniu " + tag + " nie ma paczki " + linuxPkgFormat() + " dla " + runtime.GOARCH)
		return 1
	}
	dst := filepath.Join("/var/lib/iamtheswarm", filepath.Base(asset.Name))
	if err := downloadVerified(asset, dst, nil); err != nil {
		status("error " + err.Error())
		return 1
	}
	inst := exec.Command("dpkg", "-i", dst)
	if strings.HasSuffix(dst, ".rpm") {
		inst = exec.Command("rpm", "-U", "--replacepkgs", "--oldpackage", dst)
	}
	out, err := inst.CombinedOutput()
	os.Remove(dst)
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if len(msg) > 300 {
			msg = msg[len(msg)-300:]
		}
		status("error instalacja paczki: " + msg)
		return 1
	}
	status("ok " + tag)
	return 0
}

func jsonBody(v any) io.Reader {
	b, _ := json.Marshal(v)
	return strings.NewReader(string(b))
}

var reVer = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)(?:-beta\.(\d+))?$`)

// cmpVersion – porównanie wydania z tą kompilacją: -1 starsze, 0 to samo / nie wiadomo, 1 nowsze.
func cmpVersion(tag, curVer, curBuild string) int {
	m := reVer.FindStringSubmatch(tag)
	cur := reVer.FindStringSubmatch(curVer)
	if m == nil || cur == nil {
		return 0
	}
	for i := 1; i <= 3; i++ {
		var a, b int
		fmt.Sscan(m[i], &a)
		fmt.Sscan(cur[i], &b)
		if a != b {
			if a > b {
				return 1
			}
			return -1
		}
	}
	var rb, mb int
	fmt.Sscan(curBuild, &mb)
	if m[4] != "" && mb > 0 {
		fmt.Sscan(m[4], &rb)
		switch {
		case rb > mb:
			return 1
		case rb < mb:
			return -1
		}
	}
	return 0
}

// ---------- pliki aktualizacji przez koordynatora (sieć lokalna, bez DNS) ----------
// Telefon albo komputer pobiera paczkę najpierw od koordynatora (po adresie IP w sieci lokalnej –
// nie potrzebuje DNS ani dostępu do GitHuba), a dopiero gdy się nie uda – z GitHuba.
// Skrót SHA-256 pochodzi z opisu wydania GitHub, więc plik jest sprawdzany tak samo.

var mirrorMu sync.Mutex

// handleUpdateAsset – /api/update/asset/<nazwa>: koordynator oddaje plik wydania z pamięci podręcznej
// (przy pierwszym zapytaniu pobiera go z GitHuba i sprawdza skrót).
func (a *App) handleUpdateAsset(w http.ResponseWriter, r *http.Request) {
	name := filepath.Base(strings.TrimPrefix(r.URL.Path, "/api/update/asset/"))
	var rel *Release
	a.cl.View(func(s *State) { rel = s.channelRelease() })
	if rel == nil {
		httpErr(w, 404, "brak wydania")
		return
	}
	var asset RelAsset
	for _, x := range rel.Assets {
		if x.Name == name {
			asset = x
		}
	}
	if asset.Name == "" {
		httpErr(w, 404, "brak pliku "+name+" w wydaniu "+rel.Tag)
		return
	}
	dir := filepath.Join(a.dataDir, "update-cache", rel.Tag)
	dst := filepath.Join(dir, asset.Name)
	mirrorMu.Lock()
	if _, err := os.Stat(dst); err != nil {
		os.RemoveAll(filepath.Join(a.dataDir, "update-cache")) // starsze wydania
		os.MkdirAll(dir, 0o755)
		logf("Aktualizacja: pobieram %s dla urządzeń roju", asset.Name)
		if err := downloadVerified(asset, dst, nil); err != nil {
			mirrorMu.Unlock()
			httpErr(w, 502, "koordynator nie pobrał pliku: "+err.Error())
			return
		}
	}
	mirrorMu.Unlock()
	logf("Aktualizacja: wysyłam %s do %s", asset.Name, r.RemoteAddr)
	w.Header().Set("Content-Type", "application/octet-stream")
	http.ServeFile(w, r, dst)
}

// downloadUpdate – najpierw od koordynatora (sieć lokalna), potem z GitHuba.
func (a *App) downloadUpdate(asset RelAsset, dst string, progress func(float64)) error {
	if addr, self := a.cl.LeaderHTTP(0); addr != "" && !self {
		err := downloadFromMirror(asset, "http://"+addr+"/api/update/asset/"+asset.Name, a.cfg.Snapshot().ClusterKey, dst, progress)
		if err == nil {
			logf("Aktualizacja pobrana od koordynatora (%s)", addr)
			return nil
		}
		logf("Aktualizacja od koordynatora nieudana (%v) – pobieram z GitHuba", err)
	}
	return downloadVerified(asset, dst, progress)
}

func downloadFromMirror(a RelAsset, url, key, dst string, progress func(float64)) error {
	want := strings.TrimPrefix(a.Digest, "sha256:")
	if want == "" {
		return fmt.Errorf("brak skrótu SHA-256")
	}
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("X-Swarm-Node", "1")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 400))
		return fmt.Errorf("%s %s", resp.Status, strings.TrimSpace(string(b)))
	}
	return saveVerified(resp.Body, a.Size, want, dst, progress)
}

// watchInstallResult – Android: wynik instalacji zapisany przez aplikację (update/result.json) –
// brak zgody na instalowanie, potrzebne potwierdzenie na telefonie, inny podpis, błąd instalatora.
// Trafia do dziennika, zdarzeń i stanu aktualizacji urządzenia (widać go w panelu koordynatora).
func (a *App) watchInstallResult() {
	dir := os.Getenv("SWARM_UPDATE_DIR")
	if dir == "" {
		return
	}
	p := filepath.Join(dir, "result.json")
	for {
		if b, err := os.ReadFile(p); err == nil {
			os.Remove(p)
			var q struct {
				Tag, Status, Message string
				Notifications        *bool
			}
			if json.Unmarshal(b, &q) == nil && q.Message != "" {
				msg := q.Message
				if q.Notifications != nil && !*q.Notifications && (q.Status == "confirm" || q.Status == "permission") {
					msg += " (powiadomienia aplikacji są wyłączone – włącz je albo otwórz aplikację na telefonie)"
				}
				name := a.cfg.Snapshot().Name
				logf("Aktualizacja %s: %s", q.Tag, msg)
				a.event(map[bool]string{true: "warn", false: "err"}[q.Status == "confirm"], name+": aktualizacja "+q.Tag+" – "+msg)
				state := "error"
				if q.Status == "confirm" {
					state = "confirm"
				}
				a.ag.upd.set(func(s *UpdateStatus) { s.State, s.Error = state, msg })
			}
		}
		time.Sleep(5 * time.Second)
	}
}

// ---------- powrót do poprzedniej wersji (rollback) po nieudanej samo-aktualizacji ----------
//
// Dotyczy tylko wymiany samego pliku wykonywalnego (Windows/Android mają własny instalator, .deb –
// usługę systemową). Przed podmianą zapisujemy poprzedni plik jako "<exe>.prev" i znacznik
// "update-pending". Jeśli nowa wersja wpada w pętlę restartów (nie wstała zdrowo 3 razy z rzędu),
// przywracamy poprzedni plik. Działa tam, gdzie usługa/opakowanie restartuje proces po wyjściu
// (kod exitRestart); gdzie nie restartuje, znacznik i .prev są nieszkodliwe i znikają przy
// następnym zdrowym starcie.

type updatePending struct {
	Prev     string `json:"prev"`
	Tag      string `json:"tag"`
	Attempts int    `json:"attempts"`
}

func updatePendingPath(dataDir string) string { return filepath.Join(dataDir, "update-pending.json") }

// markUpdatePending – zapisuje kopię poprzedniej wersji i znacznik (przed podmianą pliku).
func markUpdatePending(dataDir, exe, tag string) {
	prev := exe + ".prev"
	if err := copyFile(exe, prev); err != nil {
		logf("Rollback: nie udało się zapisać kopii poprzedniej wersji: %v", err)
		return
	}
	os.Chmod(prev, 0o755)
	b, _ := json.Marshal(updatePending{Prev: prev, Tag: tag})
	os.WriteFile(updatePendingPath(dataDir), b, 0o644)
}

// rollbackIfCrashLooping – wołane na starcie, zanim aplikacja zacznie działać. Zwiększa licznik
// prób; po trzeciej nieudanej przywraca poprzedni plik i wychodzi z kodem restartu.
func rollbackIfCrashLooping(dataDir string) {
	p := updatePendingPath(dataDir)
	b, err := os.ReadFile(p)
	if err != nil {
		return
	}
	var up updatePending
	if json.Unmarshal(b, &up) != nil || up.Prev == "" {
		os.Remove(p)
		return
	}
	up.Attempts++
	if up.Attempts >= 3 {
		exe, _ := os.Executable()
		exe, _ = filepath.EvalSymlinks(exe)
		if _, e := os.Stat(up.Prev); e == nil && exe != "" {
			if err := os.Rename(up.Prev, exe); err != nil {
				_ = copyFile(up.Prev, exe)
				os.Remove(up.Prev)
			}
			os.Chmod(exe, 0o755)
			os.Remove(p)
			logf("Aktualizacja %s nie wstała (3 próby) – przywrócono poprzednią wersję i restart", up.Tag)
			markCleanExit()
			os.Exit(exitRestart)
		}
		os.Remove(p) // brak kopii – nie zapętlaj
		return
	}
	nb, _ := json.Marshal(up)
	os.WriteFile(p, nb, 0o644)
}

// confirmUpdateHealthy – po tym czasie zdrowego działania uznajemy nową wersję za dobrą: kasujemy
// znacznik i kopię poprzedniej wersji.
func confirmUpdateHealthy(dataDir string) {
	p := updatePendingPath(dataDir)
	b, err := os.ReadFile(p)
	if err != nil {
		return
	}
	time.Sleep(90 * time.Second)
	var up updatePending
	if json.Unmarshal(b, &up) == nil && up.Prev != "" {
		os.Remove(up.Prev)
	}
	os.Remove(p)
	logf("Nowa wersja działa stabilnie – potwierdzono aktualizację")
}
