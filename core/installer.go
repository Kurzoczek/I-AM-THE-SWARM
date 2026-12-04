package main

// Instalator programów potrzebnych narzędziom i usługom roju.
//
// Sposoby instalacji (wybierane automatycznie dla systemu urządzenia):
//   • „pobranie” – gotowe pliki z wydań na GitHubie (bez uprawnień administratora),
//     rozpakowane do folderu Narzedzia i dopisane do PATH rdzenia,
//   • „system” – Linux z paczką aplikacji: menedżer pakietów (apt/dnf/zypper/pacman)
//     uruchamiany przez usługę systemową iamtheswarm-update (tylko pakiety z listy poniżej),
//   • „winget” – Windows, „brew” – macOS (jeśli jest Homebrew).
// Android nie pozwala uruchamiać programów pobranych do danych aplikacji – tam działają
// tylko programy wbudowane w aplikację.

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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

type instPkg struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Desc  string   `json:"desc"`
	For   string   `json:"for"`  // do czego jest potrzebny (opis dla panelu)
	Bins  []string `json:"bins"` // nazwy programów (bez .exe)
	Size  string   `json:"size,omitempty"`
	Repo  string   `json:"-"` // owner/repo na GitHubie
	Exact map[string]string
	// słowa w nazwie pliku, których unikamy (wersje GPU – wymagają sterowników)
	Avoid  []string
	Winget string
	Brew   string
	Sys    map[string][]string // apt/dnf/zypper/pacman → pakiety
	Extra  []instExtra         `json:"extra,omitempty"`
}

// instExtra – plik danych (np. model głosu) pobierany razem z programem albo osobno.
type instExtra struct {
	ID   string   `json:"id"`
	Name string   `json:"name"`
	Size string   `json:"size"`
	URLs []string `json:"-"`
	Dir  string   `json:"dir"` // podfolder w folderze modeli
}

var gpuWords = []string{"cuda", "cudart", "cublas", "vulkan", "rocm", "hip", "sycl", "opencl", "kompute", "musa", "openvino", "cann", "adreno"}

var instCatalog = []instPkg{
	{ID: "llama", Name: "llama.cpp (silnik modeli językowych)", For: "czat, modele językowe i multimodalne, dzielenie modelu (rpc-server)",
		Desc: "Silnik, którym rój uruchamia modele .gguf. Aplikacje na Androida, Windows x64, Linux x64 i macOS mają go wbudowanego – instalacja przydaje się tam, gdzie go brakuje (np. Linux ARM).",
		Bins: []string{"llama-server", "rpc-server", "ggml-rpc-server"}, Repo: "ggml-org/llama.cpp", Size: "~30–60 MB",
		Exact: map[string]string{
			"linux/amd64": `bin-ubuntu-x64\.(zip|tar\.gz)$`, "linux/arm64": `bin-ubuntu-arm64\.(zip|tar\.gz)$`,
			"windows/amd64": `bin-win-cpu-x64\.zip$`, "windows/arm64": `bin-win-cpu-arm64\.zip$`,
			"darwin/arm64": `bin-macos-arm64\.(zip|tar\.gz)$`, "darwin/amd64": `bin-macos-x64\.(zip|tar\.gz)$`},
		Avoid: gpuWords},
	{ID: "sd", Name: "stable-diffusion.cpp (obrazy)", For: "tryb „🖼 Obraz”: tworzenie i przerabianie obrazów (Stable Diffusion, SDXL, FLUX)",
		Desc: "Generuje obrazy z opisu i przerabia istniejące obrazy (img2img). Działa na samym procesorze; model (.gguf lub .safetensors) pobierzesz w zakładce Modele.",
		Bins: []string{"sd-cli", "sd"}, Repo: "leejet/stable-diffusion.cpp", Size: "~10–40 MB", Avoid: gpuWords},
	{ID: "whisper", Name: "whisper.cpp (zamiana mowy na tekst)", For: "transkrypcja nagrań, napisy (.srt)",
		Desc: "Zamienia nagrania na tekst w wielu językach, także po polsku. Gotowe pliki są tylko dla Windows – na Linuksie i macOS zainstalujesz go z menedżera pakietów albo ze źródeł (Samouczki).",
		Bins: []string{"whisper-cli", "main"}, Repo: "ggml-org/whisper.cpp", Size: "~5 MB",
		Exact: map[string]string{"windows/amd64": `^whisper-bin-x64\.zip$`, "windows/386": `^whisper-bin-Win32\.zip$`},
		Brew:  "whisper-cpp",
		Extra: []instExtra{
			{ID: "whisper-base", Name: "Model whisper „base” (szybki)", Size: "148 MB", Dir: "whisper", URLs: []string{"https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base.bin"}},
			{ID: "whisper-small", Name: "Model whisper „small” (dokładniejszy)", Size: "488 MB", Dir: "whisper", URLs: []string{"https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small.bin"}},
		}},
	{ID: "piper", Name: "Piper (czytanie tekstu na głos)", For: "synteza mowy – pliki .wav z tekstu",
		Desc: "Szybka synteza mowy działająca bez internetu, z polskimi głosami.",
		Bins: []string{"piper"}, Repo: "rhasspy/piper", Size: "~25 MB",
		Exact: map[string]string{
			"linux/amd64": `piper_linux_x86_64\.tar\.gz$`, "linux/arm64": `piper_linux_aarch64\.tar\.gz$`, "linux/arm": `piper_linux_armv7l\.tar\.gz$`,
			"windows/amd64": `piper_windows_amd64\.zip$`, "darwin/amd64": `piper_macos_x64\.tar\.gz$`, "darwin/arm64": `piper_macos_aarch64\.tar\.gz$`},
		Extra: []instExtra{
			{ID: "piper-gosia", Name: "Polski głos „Gosia”", Size: "63 MB", Dir: "piper", URLs: []string{
				"https://huggingface.co/rhasspy/piper-voices/resolve/main/pl/pl_PL/gosia/medium/pl_PL-gosia-medium.onnx",
				"https://huggingface.co/rhasspy/piper-voices/resolve/main/pl/pl_PL/gosia/medium/pl_PL-gosia-medium.onnx.json"}},
			{ID: "piper-darkman", Name: "Polski głos „Darkman”", Size: "63 MB", Dir: "piper", URLs: []string{
				"https://huggingface.co/rhasspy/piper-voices/resolve/main/pl/pl_PL/darkman/medium/pl_PL-darkman-medium.onnx",
				"https://huggingface.co/rhasspy/piper-voices/resolve/main/pl/pl_PL/darkman/medium/pl_PL-darkman-medium.onnx.json"}},
		}},
	{ID: "ffmpeg", Name: "FFmpeg (konwersja audio i wideo)", For: "narzędzie „Konwersja”, przygotowanie nagrań dla whisper, filmy z narzędzi wideo",
		Desc: "Uniwersalny konwerter plików dźwiękowych i filmów.",
		Bins: []string{"ffmpeg"}, Winget: "Gyan.FFmpeg", Brew: "ffmpeg",
		Sys: map[string][]string{"apt": {"ffmpeg"}, "dnf": {"ffmpeg-free"}, "zypper": {"ffmpeg"}, "pacman": {"ffmpeg"}}},
	{ID: "podman", Name: "Podman (kontenery, bez uprawnień administratora)", For: "usługi roju w kontenerach (Jellyfin, Syncthing, Vaultwarden…)",
		Desc: "Uruchamia usługi w kontenerach. Działa bez uprawnień administratora (zalecany zamiast Dockera). Na Windows wymaga WSL2 – po instalacji uruchom „podman machine init” i „podman machine start”.",
		Bins: []string{"podman"}, Winget: "RedHat.Podman", Brew: "podman",
		Sys: map[string][]string{"apt": {"podman"}, "dnf": {"podman"}, "zypper": {"podman"}, "pacman": {"podman"}}},
	{ID: "docker", Name: "Docker (kontenery)", For: "usługi roju w kontenerach",
		Desc: "Najpopularniejszy silnik kontenerów. Na Linuksie usługa startuje automatycznie; jeśli prosisz o instalację jako administrator komputera (grupa sudo/wheel), dostajesz też dostęp do Dockera bez sudo (po ponownym zalogowaniu).",
		Bins: []string{"docker"}, Winget: "Docker.DockerDesktop", Brew: "--cask docker",
		Sys: map[string][]string{"apt": {"docker.io"}, "dnf": {"moby-engine"}, "zypper": {"docker"}, "pacman": {"docker"}}},
	{ID: "cloudflared", Name: "cloudflared (tunel Cloudflare)", For: "usługa „Tunel Cloudflare” – dostęp do roju z internetu",
		Desc: "Wystawia wybrane usługi do internetu przez Cloudflare, bez przekierowywania portów na routerze.",
		Bins: []string{"cloudflared"}, Repo: "cloudflare/cloudflared", Size: "~40 MB",
		Exact: map[string]string{
			"linux/amd64": `^cloudflared-linux-amd64$`, "linux/arm64": `^cloudflared-linux-arm64$`, "linux/arm": `^cloudflared-linux-arm$`, "linux/386": `^cloudflared-linux-386$`,
			"windows/amd64": `^cloudflared-windows-amd64\.exe$`, "windows/386": `^cloudflared-windows-386\.exe$`,
			"darwin/amd64": `^cloudflared-darwin-amd64\.tgz$`, "darwin/arm64": `^cloudflared-darwin-arm64\.tgz$`}},
	{ID: "python", Name: "Python 3", For: "narzędzia w Pythonie (ACE-Step, własne skrypty)",
		Desc: "Język, w którym napisana jest większość narzędzi AI (muzyka, wideo). Instaluje też venv i pip.",
		Bins: []string{"python3", "python"}, Winget: "Python.Python.3.12", Brew: "python",
		Sys: map[string][]string{"apt": {"python3", "python3-venv", "python3-pip"}, "dnf": {"python3", "python3-pip"}, "zypper": {"python3", "python3-pip"}, "pacman": {"python", "python-pip"}}},
	{ID: "git", Name: "Git", For: "strona WWW z GitHuba, pobieranie narzędzi ze źródeł",
		Desc: "Pobieranie kodu z repozytoriów (np. narzędzi AI do muzyki i wideo).",
		Bins: []string{"git"}, Winget: "Git.Git", Brew: "git",
		Sys: map[string][]string{"apt": {"git"}, "dnf": {"git"}, "zypper": {"git"}, "pacman": {"git"}}},
}

func instFind(id string) *instPkg {
	for i := range instCatalog {
		if instCatalog[i].ID == id {
			return &instCatalog[i]
		}
	}
	return nil
}

// ---------- folder narzędzi i PATH ----------

func toolsRoot(cfg Config) string {
	return filepath.Clean(filepath.Join(cfg.Dirs.Cache, "..", "Narzedzia"))
}

var pathMu sync.Mutex

// addToolPaths – foldery z programami zainstalowanymi przez rój trafiają na początek PATH,
// a llama-server z folderu narzędzi staje się silnikiem, jeśli aplikacja nie ma wbudowanego.
func addToolPaths(cfg Config) {
	pathMu.Lock()
	defer pathMu.Unlock()
	root := toolsRoot(cfg)
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	want := map[string]bool{}
	for _, p := range instCatalog {
		for _, b := range p.Bins {
			want[b+ext] = true
		}
	}
	dirs := map[string]bool{}
	filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			if rel, _ := filepath.Rel(root, p); strings.Count(rel, string(os.PathSeparator)) > 3 {
				return filepath.SkipDir
			}
			return nil
		}
		if want[info.Name()] {
			dirs[filepath.Dir(p)] = true
			if strings.HasPrefix(info.Name(), "llama-server") && os.Getenv("SWARM_LLAMA_SERVER") == "" {
				os.Setenv("SWARM_LLAMA_SERVER", p)
			}
			if (strings.HasPrefix(info.Name(), "rpc-server") || strings.HasPrefix(info.Name(), "ggml-rpc-server")) && os.Getenv("SWARM_RPC_SERVER") == "" {
				os.Setenv("SWARM_RPC_SERVER", p)
			}
		}
		return nil
	})
	cur := filepath.SplitList(os.Getenv("PATH"))
	have := map[string]bool{}
	for _, c := range cur {
		have[c] = true
	}
	var add []string
	for d := range dirs {
		if !have[d] {
			add = append(add, d)
		}
	}
	if len(add) > 0 {
		sort.Strings(add)
		os.Setenv("PATH", strings.Join(append(add, cur...), string(os.PathListSeparator)))
	}
}

// ---------- stan instalacji ----------

type instJob struct {
	ID       string    `json:"id"`
	Status   string    `json:"status"` // trwa | gotowe | błąd
	Step     string    `json:"step"`
	Progress float64   `json:"progress"`
	Error    string    `json:"error,omitempty"`
	Method   string    `json:"method"`
	Updated  time.Time `json:"updated"`
}

type installer struct {
	mu   sync.Mutex
	jobs map[string]*instJob
}

var inst = &installer{jobs: map[string]*instJob{}}

func (in *installer) set(id string, fn func(j *instJob)) {
	in.mu.Lock()
	defer in.mu.Unlock()
	j := in.jobs[id]
	if j == nil {
		j = &instJob{ID: id}
		in.jobs[id] = j
	}
	fn(j)
	j.Updated = time.Now()
}

func (in *installer) get(id string) *instJob {
	in.mu.Lock()
	defer in.mu.Unlock()
	if j := in.jobs[id]; j != nil {
		cp := *j
		return &cp
	}
	return nil
}

// sysPkgManager – menedżer pakietów Linuksa.
func sysPkgManager() string {
	for _, m := range []string{"apt-get", "dnf", "zypper", "pacman"} {
		if _, err := exec.LookPath(m); err == nil {
			if m == "apt-get" {
				return "apt"
			}
			return m
		}
	}
	return ""
}

// rootHelper – czy na tym Linuksie działa usługa systemowa z paczki aplikacji.
func rootHelper() bool {
	if runtime.GOOS != "linux" || isAndroid() {
		return false
	}
	st, err := os.Stat("/var/lib/iamtheswarm")
	return err == nil && st.IsDir() && fileExists("/usr/lib/iamtheswarm/swarm-core")
}

func platKey() string { return runtime.GOOS + "/" + runtime.GOARCH }

// methods – którymi sposobami da się zainstalować pakiet na tym urządzeniu (w kolejności).
func (p *instPkg) methods() []string {
	if isAndroid() {
		return nil
	}
	var out []string
	if p.Repo != "" && (p.Exact == nil || p.Exact[platKey()] != "") {
		out = append(out, "pobranie")
	}
	switch runtime.GOOS {
	case "linux":
		if pm := sysPkgManager(); pm != "" && len(p.Sys[pm]) > 0 && rootHelper() {
			out = append(out, "system")
		}
	case "windows":
		if p.Winget != "" {
			if _, err := exec.LookPath("winget"); err == nil {
				out = append(out, "winget")
			}
		}
	case "darwin":
		if p.Brew != "" {
			if _, err := exec.LookPath("brew"); err == nil {
				out = append(out, "brew")
			}
		}
	}
	return out
}

// manualHint – co wpisać ręcznie, gdy rój nie może zainstalować sam.
func (p *instPkg) manualHint() string {
	switch {
	case isAndroid():
		return "Android nie pozwala uruchamiać pobranych programów – użyj tego narzędzia na komputerze w roju."
	case runtime.GOOS == "linux":
		pm := sysPkgManager()
		if pk := p.Sys[pm]; len(pk) > 0 {
			cmd := map[string]string{"apt": "sudo apt install ", "dnf": "sudo dnf install ", "zypper": "sudo zypper install ", "pacman": "sudo pacman -S "}[pm]
			return cmd + strings.Join(pk, " ")
		}
	case runtime.GOOS == "windows" && p.Winget != "":
		return "winget install -e --id " + p.Winget
	case runtime.GOOS == "darwin" && p.Brew != "":
		return "brew install " + p.Brew
	}
	if p.Repo != "" {
		return "Pobierz ręcznie: https://github.com/" + p.Repo + "/releases"
	}
	return ""
}

// toolCommand – program narzędzia: polecenie z definicji, a gdy go nie ma – ten sam program pod inną
// nazwą z katalogu instalatora (np. stable-diffusion.cpp: „sd-cli” w nowszych wydaniach, „sd” w starszych).
// Polecenia z {zmiennymi} albo pełną ścieżką do skryptu sprawdza dopiero uruchomienie.
func toolCommand(t Tool) (string, bool) {
	c := strings.TrimSpace(t.Command)
	if c == "" || strings.Contains(c, "{") {
		return c, true
	}
	if p, err := exec.LookPath(c); err == nil {
		return p, true
	}
	if filepath.IsAbs(c) {
		return c, false
	}
	for _, p := range instCatalog {
		if p.ID != t.Needs && !containsStr(p.Bins, c) {
			continue
		}
		if b := findBin(p.Bins); b != "" {
			return b, true
		}
	}
	return c, false
}

// missingName – co zainstalować, gdy brakuje programu narzędzia.
func missingName(t Tool) string {
	for _, p := range instCatalog {
		if p.ID == t.Needs || containsStr(p.Bins, t.Command) {
			return "„" + p.Name + "”"
		}
	}
	return "program „" + t.Command + "”"
}

func findBin(names []string) string {
	for _, n := range names {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	return ""
}

// ---------- API: /api/local/install ----------

func (a *App) handleInstall(w http.ResponseWriter, r *http.Request) {
	cfg := a.cfg.Snapshot()
	if r.Method == "GET" {
		addToolPaths(cfg)
		type item struct {
			instPkg
			Installed string      `json:"installed"`
			Methods   []string    `json:"methods"`
			Manual    string      `json:"manual"`
			Job       *instJob    `json:"job,omitempty"`
			Extras    []extraStat `json:"extras,omitempty"`
		}
		var out []item
		for _, p := range instCatalog {
			it := item{instPkg: p, Installed: findBin(p.Bins), Methods: p.methods(), Manual: p.manualHint(), Job: inst.get(p.ID)}
			for _, e := range p.Extra {
				it.Extras = append(it.Extras, extraStat{instExtra: e, Have: extraPresent(cfg, e), Job: inst.get(e.ID)})
			}
			out = append(out, it)
		}
		writeJSON(w, 200, map[string]any{"os": runtime.GOOS, "arch": runtime.GOARCH, "android": isAndroid(),
			"pkgManager": sysPkgManager(), "rootHelper": rootHelper(), "dir": toolsRoot(cfg), "packages": out})
		return
	}
	if r.Method != "POST" {
		httpErr(w, 405, "GET/POST")
		return
	}
	var q struct{ ID, Method string }
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	// pliki danych (modele głosu, modele whisper)
	for _, p := range instCatalog {
		for _, e := range p.Extra {
			if e.ID == q.ID {
				if j := inst.get(e.ID); j != nil && j.Status == "trwa" {
					writeJSON(w, 200, j)
					return
				}
				inst.set(e.ID, func(j *instJob) { *j = instJob{ID: e.ID, Status: "trwa", Step: "pobieranie", Method: "pobranie"} })
				go a.installExtra(e)
				writeJSON(w, 200, inst.get(e.ID))
				return
			}
		}
	}
	p := instFind(q.ID)
	if p == nil {
		httpErr(w, 404, "nie ma takiego programu w katalogu")
		return
	}
	ms := p.methods()
	method := q.Method
	if method == "" && len(ms) > 0 {
		method = ms[0]
	}
	if !containsStr(ms, method) {
		httpErr(w, 400, "Na tym urządzeniu rój nie zainstaluje tego programu sam. "+p.manualHint())
		return
	}
	if j := inst.get(p.ID); j != nil && j.Status == "trwa" {
		writeJSON(w, 200, j)
		return
	}
	inst.set(p.ID, func(j *instJob) { *j = instJob{ID: p.ID, Status: "trwa", Step: "przygotowanie", Method: method} })
	go a.runInstall(*p, method)
	writeJSON(w, 200, inst.get(p.ID))
}

type extraStat struct {
	instExtra
	Have bool     `json:"have"`
	Job  *instJob `json:"job,omitempty"`
}

func extraPath(cfg Config, e instExtra, u string) string {
	return filepath.Join(cfg.Dirs.Models, e.Dir, filepath.Base(u))
}

func extraPresent(cfg Config, e instExtra) bool {
	for _, u := range e.URLs {
		if !fileExists(extraPath(cfg, e, u)) {
			return false
		}
	}
	return len(e.URLs) > 0
}

func (a *App) installExtra(e instExtra) {
	cfg := a.cfg.Snapshot()
	fail := func(err error) {
		inst.set(e.ID, func(j *instJob) { j.Status, j.Error = "błąd", err.Error() })
		a.event("warn", "Nie udało się pobrać: "+e.Name+" – "+err.Error())
	}
	for i, u := range e.URLs {
		dst := extraPath(cfg, e, u)
		if fileExists(dst) {
			continue
		}
		os.MkdirAll(filepath.Dir(dst), 0o755)
		n := len(e.URLs)
		err := httpDownload(u, dst, func(f float64) {
			inst.set(e.ID, func(j *instJob) {
				j.Progress = (float64(i) + f) / float64(n) * 100
				j.Step = "pobieranie " + filepath.Base(u)
			})
		})
		if err != nil {
			fail(err)
			return
		}
	}
	inst.set(e.ID, func(j *instJob) { j.Status, j.Progress, j.Step = "gotowe", 100, "zapisano w folderze modeli: "+e.Dir })
	a.event("ok", "Pobrano: "+e.Name+" → "+cfg.Name)
}

func (a *App) runInstall(p instPkg, method string) {
	cfg := a.cfg.Snapshot()
	step := func(s string, pr float64) {
		inst.set(p.ID, func(j *instJob) { j.Step, j.Progress = s, pr })
	}
	var err error
	switch method {
	case "pobranie":
		err = installFromGitHub(cfg, p, step)
	case "system":
		err = installViaRoot(p, step)
	case "winget":
		step("winget instaluje (może pojawić się pytanie systemu Windows o zgodę)", 10)
		err = runInstallCmd(20*time.Minute, "winget", "install", "-e", "--id", p.Winget, "--accept-package-agreements", "--accept-source-agreements", "--disable-interactivity")
	case "brew":
		step("Homebrew instaluje", 10)
		args := append([]string{"install"}, strings.Fields(p.Brew)...)
		err = runInstallCmd(30*time.Minute, "brew", args...)
	}
	addToolPaths(cfg)
	if err == nil && findBin(p.Bins) == "" && method != "winget" {
		err = fmt.Errorf("instalacja zakończona, ale nie znaleziono programu %s", strings.Join(p.Bins, "/"))
	}
	if err != nil {
		inst.set(p.ID, func(j *instJob) { j.Status, j.Error = "błąd", err.Error() })
		a.event("warn", "Instalacja nie powiodła się: "+p.Name+" na "+cfg.Name+" – "+err.Error())
		return
	}
	inst.set(p.ID, func(j *instJob) { j.Status, j.Progress, j.Step = "gotowe", 100, "zainstalowano" })
	a.event("ok", "Zainstalowano: "+p.Name+" na "+cfg.Name)
	a.ag.svc.mu.Lock()
	a.ag.svc.capsAt = time.Time{} // odśwież możliwości urządzenia (usługi, kontenery)
	a.ag.svc.mu.Unlock()
}

func runInstallCmd(timeout time.Duration, name string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if len(msg) > 300 {
			msg = "…" + msg[len(msg)-300:]
		}
		return fmt.Errorf("%s: %v %s", name, err, msg)
	}
	return nil
}

// ---------- pobranie z wydań GitHub ----------

type ghAsset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}

func ghLatestAssets(repo string) (string, []ghAsset, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/repos/"+repo+"/releases/latest", nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "IamTheSwarm")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", nil, fmt.Errorf("GitHub %s: %s", repo, resp.Status)
	}
	var rel struct {
		Tag    string    `json:"tag_name"`
		Assets []ghAsset `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return "", nil, err
	}
	return rel.Tag, rel.Assets, nil
}

var (
	osWords = map[string][]string{
		"windows": {"win", "windows"},
		"linux":   {"linux", "ubuntu"},
		"darwin":  {"darwin", "macos", "mac", "osx"},
	}
	archWords = map[string][]string{
		"amd64": {"x64", "x86_64", "amd64"},
		"arm64": {"arm64", "aarch64"},
		"arm":   {"armv7", "armhf", "armv7l"},
		"386":   {"x86", "i386", "386", "win32"},
	}
	reWord = regexp.MustCompile(`[a-z0-9]+`)
)

// pickAsset – wybór pliku dla tego systemu: wzorzec dokładny albo ocena po słowach w nazwie.
func pickAsset(p instPkg, assets []ghAsset) (ghAsset, bool) {
	return pickAssetFor(p, assets, runtime.GOOS, runtime.GOARCH)
}

func pickAssetFor(p instPkg, assets []ghAsset, goos, goarch string) (ghAsset, bool) {
	if re := p.Exact[goos+"/"+goarch]; re != "" {
		rx := regexp.MustCompile(re)
		for _, a := range assets {
			if rx.MatchString(a.Name) {
				return a, true
			}
		}
		return ghAsset{}, false
	}
	best, bs := ghAsset{}, 0
	for _, a := range assets {
		n := strings.ToLower(a.Name)
		if !(strings.HasSuffix(n, ".zip") || strings.HasSuffix(n, ".tar.gz") || strings.HasSuffix(n, ".tgz")) {
			continue
		}
		words := map[string]bool{}
		toks := reWord.FindAllString(strings.NewReplacer("-", " ", "_", " ", ".", " ").Replace(n), -1)
		for i, w := range toks {
			words[w] = true
			if i+1 < len(toks) && w == "x86" && toks[i+1] == "64" {
				words["x86_64"], words["x86"] = true, false // x86_64 to amd64, nie 386
			}
		}
		has := func(ws []string) bool {
			for _, w := range ws {
				if words[w] {
					return true
				}
			}
			return false
		}
		if !has(osWords[goos]) || !has(archWords[goarch]) {
			continue
		}
		bad := false
		for _, g := range p.Avoid {
			if strings.Contains(n, g) {
				bad = true
			}
		}
		for o, ws := range osWords {
			if o != goos && has(ws) {
				bad = true
			}
		}
		if bad {
			continue
		}
		s := 10
		if goarch == "amd64" && words["avx2"] {
			s += 5 // prawie każdy procesor x64 z ostatnich 10 lat
		}
		if words["avx512"] || words["noavx"] {
			s -= 3
		}
		if words["cpu"] {
			s += 2
		}
		if s > bs {
			best, bs = a, s
		}
	}
	return best, bs > 0
}

func installFromGitHub(cfg Config, p instPkg, step func(string, float64)) error {
	step("szukam najnowszego wydania "+p.Repo, 2)
	tag, assets, err := ghLatestAssets(p.Repo)
	if err != nil {
		return err
	}
	a, ok := pickAsset(p, assets)
	if !ok {
		return fmt.Errorf("w wydaniu %s nie ma gotowej wersji dla %s. %s", tag, platKey(), p.manualHint())
	}
	root := toolsRoot(cfg)
	tmp := filepath.Join(cfg.Dirs.Cache, "instalacja-"+p.ID+"-"+a.Name)
	os.MkdirAll(filepath.Dir(tmp), 0o755)
	defer os.Remove(tmp)
	if err := httpDownload(a.URL, tmp, func(f float64) { step("pobieranie "+a.Name+" ("+tag+")", 5+f*80) }); err != nil {
		return err
	}
	if want := strings.TrimPrefix(a.Digest, "sha256:"); want != "" {
		step("sprawdzanie sumy SHA-256", 86)
		if got, err := fileSHA256(tmp); err != nil || got != want {
			return fmt.Errorf("suma kontrolna pliku się nie zgadza – przerwano")
		}
	}
	dst := filepath.Join(root, p.ID)
	old := dst + ".stare"
	os.RemoveAll(old)
	if fileExists(dst) || dirExists(dst) {
		os.Rename(dst, old)
	}
	os.MkdirAll(dst, 0o755)
	step("rozpakowywanie", 90)
	n := strings.ToLower(a.Name)
	switch {
	case strings.HasSuffix(n, ".zip"):
		err = unzipTo(tmp, dst)
	case strings.HasSuffix(n, ".tar.gz") || strings.HasSuffix(n, ".tgz"):
		err = untarGzTo(tmp, dst)
	default: // sam program
		name := p.Bins[0]
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		err = copyFile(tmp, filepath.Join(dst, name))
		os.Chmod(filepath.Join(dst, name), 0o755)
	}
	if err != nil {
		os.RemoveAll(dst)
		os.Rename(old, dst)
		return err
	}
	os.RemoveAll(old)
	os.WriteFile(filepath.Join(dst, "WERSJA.txt"), []byte(p.Repo+" "+tag+"\n"+a.Name+"\n"), 0o644)
	return nil
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func fileSHA256(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// httpDownload – pobranie pliku z postępem (0..1).
func httpDownload(u, dst string, progress func(float64)) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
	req.Header.Set("User-Agent", "IamTheSwarm")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("%s: %s", filepath.Base(u), resp.Status)
	}
	part := dst + ".part"
	f, err := os.Create(part)
	if err != nil {
		return err
	}
	var done int64
	buf := make([]byte, 256<<10)
	last := time.Time{}
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				return werr
			}
			done += int64(n)
			if progress != nil && resp.ContentLength > 0 && time.Since(last) > 300*time.Millisecond {
				progress(float64(done) / float64(resp.ContentLength))
				last = time.Now()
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
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(part, dst)
}

// bezpieczne rozpakowanie: żadna ścieżka nie może wyjść poza folder docelowy
func safeJoin(root, name string) (string, error) {
	p := filepath.Join(root, filepath.FromSlash(name))
	if p != filepath.Clean(root) && !strings.HasPrefix(p, filepath.Clean(root)+string(os.PathSeparator)) {
		return "", fmt.Errorf("niebezpieczna ścieżka w archiwum: %s", name)
	}
	return p, nil
}

func unzipTo(src, dst string) error {
	zr, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer zr.Close()
	for _, f := range zr.File {
		p, err := safeJoin(dst, f.Name)
		if err != nil {
			return err
		}
		if f.FileInfo().IsDir() {
			os.MkdirAll(p, 0o755)
			continue
		}
		os.MkdirAll(filepath.Dir(p), 0o755)
		rc, err := f.Open()
		if err != nil {
			return err
		}
		mode := f.Mode().Perm() | 0o600
		if runtime.GOOS != "windows" {
			mode |= 0o755 // programy z archiwów zip często tracą bit wykonywania
		}
		out, err := os.OpenFile(p, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
		if err != nil {
			rc.Close()
			return err
		}
		_, err = io.Copy(out, rc)
		rc.Close()
		out.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func untarGzTo(src, dst string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		p, err := safeJoin(dst, h.Name)
		if err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeDir:
			os.MkdirAll(p, 0o755)
		case tar.TypeReg:
			os.MkdirAll(filepath.Dir(p), 0o755)
			out, err := os.OpenFile(p, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, os.FileMode(h.Mode).Perm()|0o600)
			if err != nil {
				return err
			}
			_, err = io.Copy(out, tr)
			out.Close()
			if err != nil {
				return err
			}
		case tar.TypeSymlink:
			// tylko dowiązania wewnątrz folderu (biblioteki .so.1 → .so)
			if strings.Contains(h.Linkname, "..") || filepath.IsAbs(h.Linkname) {
				continue
			}
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.Remove(p)
			os.Symlink(h.Linkname, p)
		}
	}
}

// ---------- instalacja przez usługę systemową (Linux, root) ----------

const instReqFile = "/var/lib/iamtheswarm/install-request"
const instStatusFile = "/var/lib/iamtheswarm/install.status"

func installViaRoot(p instPkg, step func(string, float64)) error {
	os.Remove(instStatusFile)
	if err := os.WriteFile(instReqFile, []byte(p.ID+"\n"), 0o666); err != nil {
		return fmt.Errorf("nie mogę zlecić instalacji: %v", err)
	}
	step("menedżer pakietów systemu instaluje "+strings.Join(p.Sys[sysPkgManager()], ", "), 15)
	deadline := time.Now().Add(30 * time.Minute)
	for time.Now().Before(deadline) {
		time.Sleep(2 * time.Second)
		b, err := os.ReadFile(instStatusFile)
		if err != nil {
			continue
		}
		s := strings.TrimSpace(string(b))
		switch {
		case strings.HasPrefix(s, "ok"):
			return nil
		case strings.HasPrefix(s, "error"):
			return fmt.Errorf("%s", strings.TrimSpace(strings.TrimPrefix(s, "error")))
		default:
			step(s, 40)
		}
	}
	return fmt.Errorf("instalacja trwa zbyt długo – sprawdź: journalctl -u iamtheswarm-update")
}

// runSystemInstall – część usługi systemowej (root): instaluje pakiety z listy katalogu.
func runSystemInstall() int {
	b, err := os.ReadFile(instReqFile)
	if err != nil {
		return 0
	}
	owner := fileOwner(instReqFile)
	os.Remove(instReqFile)
	status := func(s string) {
		os.WriteFile(instStatusFile, []byte(s+"\n"), 0o644)
		fmt.Println(s)
	}
	p := instFind(strings.TrimSpace(string(b)))
	pm := sysPkgManager()
	if p == nil || pm == "" || len(p.Sys[pm]) == 0 {
		status("error tego programu nie można zainstalować z menedżera pakietów")
		return 1
	}
	pk := p.Sys[pm]
	status("instalowanie " + strings.Join(pk, " "))
	var cmd *exec.Cmd
	switch pm {
	case "apt":
		exec.Command("apt-get", "update").Run()
		cmd = exec.Command("apt-get", append([]string{"install", "-y", "--no-install-recommends"}, pk...)...)
		cmd.Env = append(os.Environ(), "DEBIAN_FRONTEND=noninteractive")
	case "dnf":
		cmd = exec.Command("dnf", append([]string{"install", "-y"}, pk...)...)
	case "zypper":
		cmd = exec.Command("zypper", append([]string{"--non-interactive", "install"}, pk...)...)
	case "pacman":
		cmd = exec.Command("pacman", append([]string{"-S", "--noconfirm", "--needed"}, pk...)...)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		msg := strings.TrimSpace(string(out))
		if len(msg) > 300 {
			msg = "…" + msg[len(msg)-300:]
		}
		status("error " + pm + ": " + msg)
		return 1
	}
	if p.ID == "docker" {
		exec.Command("systemctl", "enable", "--now", "docker").Run()
		// dostęp do Dockera = uprawnienia administratora, więc tylko dla administratorów komputera
		if owner != "" && userIsAdmin(owner) {
			exec.Command("usermod", "-aG", "docker", owner).Run()
		}
	}
	status("ok " + p.ID)
	return 0
}

// ---------- zdarzenia z dowolnego urządzenia ----------

// event – wpis w dzienniku zdarzeń roju (przez koordynatora).
func (a *App) event(level, text string) {
	if _, self := a.cl.LeaderHTTP(0); !self {
		logf("[zdarzenie → koordynator] %s", text) // na koordynatorze zapisze je addEvent
	}
	go a.cl.forwardJSON("/internal/event", map[string]string{"level": level, "text": text}, nil)
}

func (a *App) handleInternalEvent(w http.ResponseWriter, r *http.Request) {
	var q struct{ Level, Text string }
	if err := readJSON(r, &q); err != nil || q.Text == "" {
		httpErr(w, 400, "brak treści")
		return
	}
	if len(q.Text) > 500 {
		q.Text = q.Text[:500]
	}
	a.cl.Apply(func(st *State) { st.addEvent(q.Level, q.Text) })
	writeJSON(w, 200, map[string]any{"ok": true})
}

// ---------- narzędzia urządzenia: /api/local/toolset ----------

func (a *App) handleToolset(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "GET":
		cfg := a.cfg.Snapshot()
		addToolPaths(cfg)
		type tstat struct {
			Tool
			Found string `json:"found"` // pełna ścieżka programu albo ""
		}
		out := []tstat{}
		for _, t := range cfg.Tools {
			found := ""
			if p, ok := toolCommand(t); ok && t.Command != "" {
				found = p
			}
			out = append(out, tstat{Tool: t, Found: found})
		}
		writeJSON(w, 200, map[string]any{"tools": out, "os": runtime.GOOS, "arch": runtime.GOARCH, "android": isAndroid(),
			"models": cfg.Dirs.Models, "outputs": cfg.Dirs.Outputs})
	case "PUT", "POST":
		if a.identity(r).Level < lvlOperator {
			httpErr(w, 403, "Brak uprawnień (potrzebna rola: operator)")
			return
		}
		var q struct {
			Tools []Tool `json:"tools"`
		}
		if err := readJSON(r, &q); err != nil {
			httpErr(w, 400, err.Error())
			return
		}
		seen := map[string]bool{}
		for i, t := range q.Tools {
			t.Name = strings.TrimSpace(t.Name)
			if t.Name == "" || seen[t.Name] {
				httpErr(w, 400, fmt.Sprintf("narzędzie nr %d: nazwa jest pusta albo się powtarza", i+1))
				return
			}
			seen[t.Name] = true
			if strings.TrimSpace(t.Command) == "" {
				httpErr(w, 400, "narzędzie „"+t.Name+"”: brak polecenia")
				return
			}
			q.Tools[i] = t
		}
		a.cfg.Update(func(c *Config) { c.Tools = q.Tools })
		writeJSON(w, 200, map[string]any{"ok": true, "count": len(q.Tools)})
	default:
		httpErr(w, 405, "GET/PUT")
	}
}
