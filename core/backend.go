package main

// Zarządzanie silnikami LLM na urządzeniu:
//  - lokalny llama-server uruchamiany przez aplikację (z limitem wątków),
//  - zewnętrzne serwery zgodne z OpenAI (Ollama, LM Studio…),
//  - rpc-server udostępniający RAM innym urządzeniom (dzielenie dużych modeli).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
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

type ModelInfo struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Source string `json:"source"` // local | nazwa zewnętrznego serwera
	Loaded bool   `json:"loaded"`
	Vision bool   `json:"vision,omitempty"` // ma projektor obrazu (mmproj) – model multimodalny
	path   string
	mmproj string
	extURL string
	extKey string
}

type Backend struct {
	rpcBind string
	cfg     *Config

	mu        sync.Mutex
	cmd       *exec.Cmd
	exited    chan struct{}
	port      int
	model     string
	rpcKey    string
	threads   int
	ready     bool
	lastUse   time.Time
	logTail   []string
	local     []ModelInfo
	externals []ModelInfo
	scannedAt time.Time

	rpcCmd     *exec.Cmd
	rpcThreads int
	rpcDone    chan struct{}
}

func newBackend(cfg *Config) *Backend { return &Backend{cfg: cfg} }

// resolveBin – ścieżka z ustawień, a gdy jej nie ma (np. po aktualizacji APK) – wbudowana.
func resolveBin(path, env string) string {
	if path != "" && path != "@wbudowany" {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	if e := os.Getenv(env); e != "" {
		if _, err := os.Stat(e); err == nil {
			return e
		}
	}
	if path == "@wbudowany" {
		return ""
	}
	return path
}

func (b *Backend) serverPath() string {
	return resolveBin(b.cfg.Snapshot().Llama.ServerPath, "SWARM_LLAMA_SERVER")
}
func (b *Backend) rpcPath() string {
	return resolveBin(b.cfg.Snapshot().Llama.RPCPath, "SWARM_RPC_SERVER")
}

var reSplit = regexp.MustCompile(`-(\d{5})-of-(\d{5})$`)

func scanModels(dir string) []ModelInfo {
	var out []ModelInfo
	sizes := map[string]int64{}
	firsts := map[string]string{}
	mmproj := map[string]string{} // folder → projektor obrazu (modele multimodalne z Hugging Face)
	filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		n := info.Name()
		if strings.HasSuffix(strings.ToLower(n), ".gguf") && strings.Contains(strings.ToLower(n), "mmproj") {
			if cur := mmproj[filepath.Dir(p)]; cur == "" || strings.Contains(strings.ToLower(n), "f16") {
				mmproj[filepath.Dir(p)] = p
			}
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(n), ".gguf") {
			return nil
		}
		base := strings.TrimSuffix(n, filepath.Ext(n))
		if m := reSplit.FindStringSubmatch(base); m != nil {
			root := strings.TrimSuffix(base, m[0])
			sizes[root] += info.Size()
			if m[1] == "00001" {
				firsts[root] = p
			}
			return nil
		}
		out = append(out, ModelInfo{Name: base, Size: info.Size(), Source: "local", path: p})
		return nil
	})
	for root, p := range firsts {
		out = append(out, ModelInfo{Name: root, Size: sizes[root], Source: "local", path: p})
	}
	for i := range out {
		// projektor tylko dla modeli we własnym folderze (pobrane całe repozytorium), nie w głównym folderze
		if d := filepath.Dir(out[i].path); filepath.Clean(d) != filepath.Clean(dir) {
			if mp := mmproj[d]; mp != "" {
				out[i].mmproj, out[i].Vision = mp, true
			}
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Name < out[b].Name })
	return out
}

// Models – lista modeli dostępnych na tym urządzeniu.
func (b *Backend) Models() []ModelInfo {
	cfg := b.cfg.Snapshot()
	b.mu.Lock()
	if time.Since(b.scannedAt) > 20*time.Second {
		b.mu.Unlock()
		local := scanModels(cfg.Dirs.Models)
		var ext []ModelInfo
		for _, e := range cfg.Externals {
			ext = append(ext, fetchExternalModels(e)...)
		}
		b.mu.Lock()
		b.local, b.externals, b.scannedAt = local, ext, time.Now()
	}
	var out []ModelInfo
	if b.serverPath() != "" {
		for _, m := range b.local {
			m.Loaded = b.ready && b.model == m.Name
			out = append(out, m)
		}
	}
	out = append(out, b.externals...)
	b.mu.Unlock()
	return out
}

func (b *Backend) Rescan() {
	b.mu.Lock()
	b.scannedAt = time.Time{}
	b.mu.Unlock()
}

func fetchExternalModels(e External) []ModelInfo {
	var r struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	u := strings.TrimRight(e.URL, "/")
	if err := callJSON(context.Background(), "GET", u+"/v1/models", e.Key, nil, &r, 3*time.Second); err != nil {
		return nil
	}
	var out []ModelInfo
	for _, d := range r.Data {
		out = append(out, ModelInfo{Name: d.ID, Source: e.Name, Loaded: true, extURL: u, extKey: e.Key})
	}
	return out
}

func (b *Backend) find(model string) (ModelInfo, bool) {
	for _, m := range b.Models() {
		if m.Name == model {
			return m, true
		}
	}
	return ModelInfo{}, false
}

func freePort() int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 18080
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// Ensure – przygotowuje silnik dla modelu; zwraca bazowy URL API OpenAI.
func (b *Backend) Ensure(ctx context.Context, model string, rpc []string, threads int, status func(string)) (string, string, error) {
	return b.EnsureFull(ctx, model, rpc, nil, threads, false, status)
}

func (b *Backend) EnsureMode(ctx context.Context, model string, rpc []string, threads int, emb bool, status func(string)) (string, string, error) {
	return b.EnsureFull(ctx, model, rpc, nil, threads, emb, status)
}

// EnsureFull – emb=true: tryb embeddingów; split: podział modelu na urządzenia puli (--tensor-split).
func (b *Backend) EnsureFull(ctx context.Context, model string, rpc []string, split []float64, threads int, emb bool, status func(string)) (string, string, error) {
	m, ok := b.find(model)
	if !ok {
		return "", "", fmt.Errorf("model %q nie jest dostępny na tym urządzeniu", model)
	}
	if m.Source != "local" {
		return m.extURL, m.extKey, nil
	}
	cfg := b.cfg.Snapshot()
	rpcKey := strings.Join(rpc, ",")
	if emb {
		rpcKey += "|emb"
	}
	var ts []string
	for _, f := range split {
		ts = append(ts, fmt.Sprintf("%.3f", f))
	}
	if len(ts) > 0 && len(ts) == len(rpc) {
		rpcKey += "|ts=" + strings.Join(ts, ",")
	}
	b.mu.Lock()
	if b.cmd != nil && b.model == model && b.rpcKey == rpcKey && b.threads == threads {
		port, ready, exited := b.port, b.ready, b.exited
		b.lastUse = time.Now()
		b.mu.Unlock()
		if ready {
			return fmt.Sprintf("http://127.0.0.1:%d", port), "", nil
		}
		return b.waitReady(ctx, port, exited, status)
	}
	b.stopLocked()
	port := freePort()
	args := []string{"-m", m.path, "--host", "127.0.0.1", "--port", fmt.Sprint(port),
		"-t", fmt.Sprint(maxInt(1, threads)), "-c", fmt.Sprint(cfg.Llama.CtxSize)}
	if m.mmproj != "" {
		args = append(args, "--mmproj", m.mmproj) // obrazy w czacie (model multimodalny)
	}
	if len(rpc) > 0 {
		args = append(args, "--rpc", strings.Join(mapRPC(rpc), ","), "-ngl", "999") // przez szyfrowane tunele, gdy włączone
	}
	if emb {
		args = append(args, "--embeddings")
	}
	if len(ts) > 0 && len(ts) == len(rpc) {
		args = append(args, "--tensor-split", strings.Join(ts, ","))
	}
	if cfg.Llama.ExtraArgs != "" {
		args = append(args, strings.Fields(cfg.Llama.ExtraArgs)...)
	}
	cmd := exec.Command(b.serverPath(), args...)
	cmd.Env = withLibDir(os.Environ(), b.serverPath())
	pr, pw := io.Pipe()
	cmd.Stdout, cmd.Stderr = pw, pw
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		b.mu.Unlock()
		return "", "", fmt.Errorf("nie można uruchomić llama-server: %v", err)
	}
	exited := make(chan struct{})
	b.cmd, b.exited, b.port, b.model, b.rpcKey, b.threads, b.ready, b.lastUse = cmd, exited, port, model, rpcKey, threads, false, time.Now()
	b.logTail = nil
	b.mu.Unlock()
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := pr.Read(buf)
			if n > 0 {
				b.mu.Lock()
				for _, l := range strings.Split(string(buf[:n]), "\n") {
					if strings.TrimSpace(l) != "" {
						b.logTail = append(b.logTail, l)
					}
				}
				if len(b.logTail) > 40 {
					b.logTail = b.logTail[len(b.logTail)-40:]
				}
				b.mu.Unlock()
			}
			if err != nil {
				return
			}
		}
	}()
	go func() {
		cmd.Wait()
		pw.Close()
		close(exited)
		b.mu.Lock()
		if b.cmd == cmd {
			b.cmd, b.ready = nil, false
		}
		b.mu.Unlock()
	}()
	if status != nil {
		status(fmt.Sprintf("Ładowanie modelu %s (%s, %d wątków)…", model, humanBytes(uint64(m.Size)), threads))
	}
	return b.waitReady(ctx, port, exited, status)
}

func (b *Backend) waitReady(ctx context.Context, port int, exited chan struct{}, status func(string)) (string, string, error) {
	url := fmt.Sprintf("http://127.0.0.1:%d", port)
	deadline := time.Now().Add(20 * time.Minute)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return "", "", ctx.Err()
		case <-exited:
			b.mu.Lock()
			tail := strings.Join(b.logTail, "\n")
			b.mu.Unlock()
			return "", "", fmt.Errorf("llama-server zakończył działanie:\n%s", tail)
		case <-time.After(500 * time.Millisecond):
		}
		resp, err := http.Get(url + "/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				b.mu.Lock()
				b.ready = true
				b.mu.Unlock()
				return url, "", nil
			}
		}
	}
	return "", "", errors.New("przekroczono czas ładowania modelu")
}

func (b *Backend) stopLocked() {
	if b.cmd != nil && b.cmd.Process != nil {
		b.cmd.Process.Kill()
	}
	b.cmd, b.ready, b.model = nil, false, ""
}

func (b *Backend) Stop() {
	b.mu.Lock()
	b.stopLocked()
	b.mu.Unlock()
}

func (b *Backend) Loaded() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.ready {
		return b.model
	}
	return ""
}

// IdleCheck – zwalnia RAM, gdy model nieużywany (chyba że „trzymaj załadowany”).
func (b *Backend) IdleCheck(busy bool) {
	cfg := b.cfg.Snapshot()
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.cmd != nil && !busy && !cfg.Llama.KeepLoaded && time.Since(b.lastUse) > 10*time.Minute {
		logf("Zwalniam model %s (bezczynny)", b.model)
		b.stopLocked()
	}
}

// ---------- rpc-server (udostępnianie RAM) ----------

func (b *Backend) RPCRunning() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.rpcCmd != nil
}

func (b *Backend) EnsureRPC(enabled bool) {
	cfg := b.cfg.Snapshot()
	b.mu.Lock()
	defer b.mu.Unlock()
	rp := b.rpcPath()
	want := enabled && cfg.Llama.ShareRAM && rp != ""
	// szyfrowanie: rpc-server słucha tylko lokalnie, z sieci wchodzi się tunelem TLS (port RPC + 1)
	bind := "0.0.0.0"
	if encRPC.Load() {
		bind = "127.0.0.1"
	}
	if b.rpcCmd != nil && (!want || b.rpcBind != bind) {
		if b.rpcCmd.Process != nil {
			b.rpcCmd.Process.Kill()
		}
		b.rpcCmd = nil
	}
	ensureRPCTunnelServer(want && bind == "127.0.0.1", cfg.Llama.RPCPort)
	if !want || b.rpcCmd != nil {
		return
	}
	b.rpcBind = bind
	args := []string{"-H", bind, "-p", fmt.Sprint(cfg.Llama.RPCPort), "-c"}
	if b.rpcThreads > 0 {
		args = append(args, "-t", fmt.Sprint(b.rpcThreads))
	}
	if cfg.Llama.RPCArgs != "" {
		args = append(args, strings.Fields(cfg.Llama.RPCArgs)...)
	}
	cmd := exec.Command(rp, args...)
	cacheDir := filepath.Join(cfg.Dirs.Cache, "rpc")
	os.MkdirAll(cacheDir, 0o755)
	cmd.Env = append(withLibDir(os.Environ(), rp), "LLAMA_CACHE="+cacheDir)
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		logf("rpc-server: %v", err)
		return
	}
	b.rpcCmd = cmd
	go func() {
		cmd.Wait()
		b.mu.Lock()
		if b.rpcCmd == cmd {
			b.rpcCmd = nil
		}
		b.mu.Unlock()
	}()
	logf("rpc-server uruchomiony na porcie %d (udostępnianie RAM)", cfg.Llama.RPCPort)
}

// ---------- strumieniowanie czatu ----------

type chatChunk struct {
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
}

// streamChat – wysyła zapytanie do silnika i przekazuje kolejne fragmenty tekstu.
func streamChat(ctx context.Context, baseURL, key string, body map[string]any, onText func(string)) (string, error) {
	body["stream"] = true
	b, _ := json.Marshal(body)
	req, _ := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(baseURL, "/")+"/v1/chat/completions", strings.NewReader(string(b)))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		e, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", engineError(resp.StatusCode, string(e))
	}
	finish := "stop"
	buf := make([]byte, 0, 64*1024)
	rd := make([]byte, 16*1024)
	for {
		n, err := resp.Body.Read(rd)
		buf = append(buf, rd[:n]...)
		for {
			i := strings.Index(string(buf), "\n")
			if i < 0 {
				break
			}
			line := strings.TrimSpace(string(buf[:i]))
			buf = buf[i+1:]
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if data == "[DONE]" {
				return finish, nil
			}
			var ch chatChunk
			if json.Unmarshal([]byte(data), &ch) == nil && len(ch.Choices) > 0 {
				if ch.Choices[0].Delta.Content != "" {
					onText(ch.Choices[0].Delta.Content)
				}
				if ch.Choices[0].FinishReason != nil && *ch.Choices[0].FinishReason != "" {
					finish = *ch.Choices[0].FinishReason
				}
			}
		}
		if err == io.EOF {
			return finish, nil
		}
		if err != nil {
			return finish, err
		}
	}
}

// withLibDir – wbudowany llama.cpp (paczka .deb) ma biblioteki .so obok programu.
func withLibDir(env []string, bin string) []string {
	dir := filepath.Dir(bin)
	if m, _ := filepath.Glob(filepath.Join(dir, "lib*.so*")); len(m) == 0 {
		return env
	}
	for i, e := range env {
		if strings.HasPrefix(e, "LD_LIBRARY_PATH=") {
			env[i] = e + ":" + dir
			return env
		}
	}
	return append(env, "LD_LIBRARY_PATH="+dir)
}

// useBundledLlama – silnik dołączony do aplikacji (folder „llama” obok rdzenia): aplikacja sama
// jest serwerem modeli, bez osobnej instalacji llama.cpp.
func useBundledLlama() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	exe, _ = filepath.EvalSymlinks(exe)
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	for _, d := range []string{filepath.Join(filepath.Dir(exe), "llama"), filepath.Join(filepath.Dir(exe), "..", "llama")} {
		if os.Getenv("SWARM_LLAMA_SERVER") == "" {
			if p := filepath.Join(d, "llama-server"+ext); fileExists(p) {
				os.Setenv("SWARM_LLAMA_SERVER", p)
			}
		}
		if os.Getenv("SWARM_RPC_SERVER") == "" {
			for _, n := range []string{"rpc-server", "llama-rpc-server"} {
				if p := filepath.Join(d, n+ext); fileExists(p) {
					os.Setenv("SWARM_RPC_SERVER", p)
				}
			}
		}
	}
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// engineError – czytelny komunikat zamiast surowej odpowiedzi llama-server.
func engineError(code int, body string) error {
	low := strings.ToLower(body)
	switch {
	case strings.Contains(low, "image input is not supported") || strings.Contains(low, "mmproj"):
		return fmt.Errorf("ten model nie rozumie obrazów (brak pliku mmproj). Wybierz w czacie „🧠 rój dobiera model(e)” albo pobierz model multimodalny razem z plikiem mmproj: Modele → Modele multimodalne")
	case strings.Contains(low, "exceeds the available context") || strings.Contains(low, "context size"):
		return fmt.Errorf("rozmowa jest za długa dla tego modelu (kontekst). Wyczyść rozmowę albo zwiększ „Kontekst (tokeny)” w ustawieniach urządzenia")
	case strings.Contains(low, "audio input is not supported"):
		return fmt.Errorf("ten model nie rozumie dźwięku – wybierz model audio z plikiem mmproj (Modele → Modele multimodalne → audio)")
	}
	if len(body) > 400 {
		body = body[:400] + "…"
	}
	return fmt.Errorf("silnik zwrócił %d: %s", code, body)
}
