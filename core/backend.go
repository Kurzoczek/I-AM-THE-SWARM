package main

// Zarządzanie silnikami LLM na urządzeniu:
//  - lokalny llama-server uruchamiany przez aplikację (z limitem wątków),
//  - zewnętrzne serwery zgodne z OpenAI (Ollama, LM Studio…),
//  - rpc-server udostępniający RAM innym urządzeniom (dzielenie dużych modeli).

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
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
	MoE    bool   `json:"moe,omitempty"`    // mixture of experts: only a part is read per token
	Active int64  `json:"active,omitempty"` // MoE: bytes read per generated token (estimate)
	path   string
	mmproj string
	extURL string
	extKey string
}

type Backend struct {
	rpcBind  string
	rpcPort  int
	rpcReady bool
	rpcIssue string
	cfg      *Config

	mu        sync.Mutex
	proc      *os.Process // llama-server: uruchomiony tutaj albo przejęty po ponownym uruchomieniu aplikacji
	exited    chan struct{}
	logPath   string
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

	tune       engineTune
	tuneLvl    int       // tuning level of the running engine
	draft      string    // draft model running beside it (speculative decoding)
	engineKey  string    // engine settings the running llama-server was started with
	ctx        int       // kontekst (tokeny), z jakim działa wczytany model
	started    time.Time // start llama-server (czas wczytywania)
	ramBudget  uint64    // pamięć dostępna dla roju (ustawia agent)
	rpcProc    *os.Process
	rpcFailAt  time.Time // ostatnie nieoczekiwane zakończenie – ponowne uruchomienie po przerwie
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
	models := out[:0]
	for i := range out {
		g, err := readGGUFCached(out[i].path)
		if err == nil && g.isAdapter() {
			continue
		}
		if err == nil && g.Experts > 1 && g.ExpertsUsed > 0 {
			out[i].MoE, out[i].Active = true, moeActiveBytes(out[i].Size, g.Experts, g.ExpertsUsed)
		}
		// projektor tylko dla modeli we własnym folderze (pobrane całe repozytorium), nie w głównym folderze
		if d := filepath.Dir(out[i].path); filepath.Clean(d) != filepath.Clean(dir) {
			if mp := mmproj[d]; mp != "" {
				out[i].mmproj, out[i].Vision = mp, true
			}
		}
		models = append(models, out[i])
	}
	out = models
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
		for _, path := range cfg.LinkedModels {
			m, err := diskModelAt(path, false)
			if err != nil || m.Kind != "gguf" {
				continue
			}
			duplicate := false
			for _, cur := range local {
				if strings.EqualFold(cur.Name, m.Name) {
					duplicate = true
					break
				}
			}
			if duplicate {
				continue
			}
			model := ModelInfo{Name: m.Name, Size: m.Size, Source: "local", path: path}
			g, e := readGGUFCached(path)
			if e == nil && g.isAdapter() {
				continue
			}
			if e == nil && g.Experts > 1 && g.ExpertsUsed > 0 {
				model.MoE, model.Active = true, moeActiveBytes(m.Size, g.Experts, g.ExpertsUsed)
			}
			local = append(local, model)
		}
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
// engineExitError – llama-server stopped while loading (bad argument, unsupported setting…).
type engineExitError struct{ error }

func (e engineExitError) Unwrap() error { return e.error }

// EnsureFull – starts (or reuses) llama-server for the model. When the engine fails to start
// with the speed-up settings, it is started again with fewer of them (see engine_tune.go).
func (b *Backend) EnsureFull(ctx context.Context, model string, rpc []string, split []float64, threads int, emb bool, status func(string)) (string, string, error) {
	for {
		url, key, lvl, err := b.ensureFull(ctx, model, rpc, split, threads, emb, status)
		var exited engineExitError
		if err == nil || lvl <= tunePlain || ctx.Err() != nil || !errors.As(err, &exited) {
			return url, key, err
		}
		b.tune.lower(model, lvl)
		logf("%s: llama-server nie uruchomił się z przyspieszeniami (poziom %d) – ponawiam z mniejszą liczbą: %s", model, lvl, shorten(err.Error(), 400))
		if status != nil {
			status("silnik nie przyjął przyspieszeń – uruchamiam model jeszcze raz bez części z nich")
		}
		b.Stop()
	}
}

func (b *Backend) ensureFull(ctx context.Context, model string, rpc []string, split []float64, threads int, emb bool, status func(string)) (string, string, int, error) {
	m, ok := b.find(model)
	if !ok {
		return "", "", 0, fmt.Errorf("model %q nie jest dostępny na tym urządzeniu", model)
	}
	if m.Source != "local" {
		return m.extURL, m.extKey, 0, nil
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
	adapter := loraFor(cfg, model)
	if cfg.LoRAEnabled && cfg.LoRAExact && cfg.LoRAModel == model {
		if adapter == "" {
			return "", "", 0, fmt.Errorf("Brak pliku nakładki LoRA")
		}
		if err := checkLoRAPair(m.path, adapter); err != nil {
			return "", "", 0, err
		}
	}
	b.mu.Lock()
	// ten sam model na tych samych urządzeniach – zostaje (inna liczba wątków albo proporcje podziału
	// nie są powodem, żeby od nowa wczytywać kilkanaście GB, np. z pamięci USB albo przez Wi‑Fi)
	ek := engineSettingsKey(cfg.Llama)
	if adapter != "" {
		if st, err := os.Stat(adapter); err == nil {
			ek += fmt.Sprintf("|lora=%s:%d:%d", adapter, st.Size(), st.ModTime().UnixNano())
		}
	}
	if ek != b.engineKey && b.engineKey != "" {
		b.tune.reset() // new settings – try the speed-ups again
	}
	if b.proc != nil && b.model == model && sameRPC(b.rpcKey, rpcKey) && ((b.engineKey == "" && adapter == "") || b.engineKey == ek) {
		port, ready, exited, lvl := b.port, b.ready, b.exited, b.tuneLvl
		b.lastUse = time.Now()
		b.mu.Unlock()
		if ready {
			return fmt.Sprintf("http://127.0.0.1:%d", port), "", lvl, nil
		}
		url, key, err := b.waitReady(ctx, port, exited, status)
		return url, key, lvl, err
	}
	b.stopLocked()
	port := freePort()
	lvl := b.tune.level(model)
	_, kv := tuneArgs(&cfg, minInt(lvl, tuneCache), emb, nil)
	ctxSize, ctxNote := b.pickCtx(m, cfg, rpc, split, kvBytesFactor(kv))
	if ctxNote != "" {
		logf("%s: %s", model, ctxNote)
		if status != nil {
			status(ctxNote)
		}
	}
	args := []string{"-m", m.path, "--host", "127.0.0.1", "--port", fmt.Sprint(port),
		"-t", fmt.Sprint(maxInt(1, threads)), "-c", fmt.Sprint(ctxSize)}
	if m.mmproj != "" {
		args = append(args, "--mmproj", m.mmproj) // obrazy w czacie (model multimodalny)
	}
	if len(rpc) > 0 {
		mappedRPC, err := mapRPC(rpc)
		if err != nil {
			return "", "", 0, err
		}
		args = append(args, "--rpc", strings.Join(mappedRPC, ","), "-ngl", "999") // przez szyfrowane tunele, gdy włączone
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
	if ad := adapter; ad != "" { // a LoRA adapter fits only the model it was trained for
		args = append(args, "--lora", ad)
	}
	var draft *ModelInfo
	if lvl >= tuneDraft && !emb {
		draft = b.pickDraft(&cfg, m, len(rpc), ctxSize, kv)
	}
	tuned, _ := tuneArgs(&cfg, lvl, emb, draft)
	args = append(args, tuned...)
	used := tunePlain // the level that actually changed something – lowered on failure
	switch {
	case draft != nil:
		used = tuneDraft
	case len(tuned) > 0:
		used = tuneCache
	}
	cmd := exec.Command(b.serverPath(), args...)
	cmd.Env = withLibDir(os.Environ(), b.serverPath())
	// dziennik do pliku, nie do potoku: silnik przeżyje ponowne uruchomienie aplikacji (np. po aktualizacji)
	b.logPath = filepath.Join(cfg.Dirs.Cache, "llama-server.log")
	os.MkdirAll(cfg.Dirs.Cache, 0o755)
	logf_, _ := os.Create(b.logPath)
	if logf_ != nil {
		cmd.Stdout, cmd.Stderr = logf_, logf_
	}
	detach(cmd)
	hideWindow(cmd)
	err := cmd.Start()
	if logf_ != nil {
		logf_.Close()
	}
	if err != nil {
		b.mu.Unlock()
		return "", "", 0, fmt.Errorf("nie można uruchomić llama-server: %v", err)
	}
	exited := make(chan struct{})
	b.proc, b.exited, b.port, b.model, b.rpcKey, b.threads, b.ready, b.lastUse = cmd.Process, exited, port, model, rpcKey, threads, false, time.Now()
	b.ctx, b.started, b.tuneLvl, b.draft, b.engineKey = ctxSize, time.Now(), used, "", ek
	if draft != nil {
		b.draft = draft.Name
	}
	b.mu.Unlock()
	go func() {
		err := cmd.Wait()
		close(exited)
		b.mu.Lock()
		unexpected := b.proc == cmd.Process // nie zatrzymaliśmy go sami
		if unexpected {
			b.proc, b.ready = nil, false
		}
		b.mu.Unlock()
		if unexpected && killedBySystem(err) {
			forceKilled("silnik modeli (llama-server, " + model + ")")
		}
	}()
	if status != nil {
		status(fmt.Sprintf("Ładowanie modelu %s (%s, %d wątków)…", model, humanBytes(uint64(m.Size)), threads))
		if draft != nil {
			status(fmt.Sprintf("przyspieszanie: model pomocniczy %s podpowiada kolejne słowa", draft.Name))
		}
	}
	if draft != nil {
		logf("%s: model pomocniczy (dekodowanie spekulatywne): %s", model, draft.Name)
	}
	url, key, err := b.waitReady(ctx, port, exited, status)
	return url, key, used, err
}

func (b *Backend) waitReady(ctx context.Context, port int, exited chan struct{}, status func(string)) (string, string, error) {
	url := fmt.Sprintf("http://127.0.0.1:%d", port)
	// wolny dysk (USB, karta pamięci) albo wysyłanie części modelu przez Wi‑Fi trwa – czekamy, dopóki
	// wczytywanie posuwa się do przodu; bez postępu przez 15 minut – błąd
	deadline := time.Now().Add(20 * time.Minute)
	lastRead, lastMove := int64(0), time.Now()
	for time.Now().Before(deadline) || time.Since(lastMove) < 15*time.Minute {
		b.mu.Lock()
		pid := 0
		if b.proc != nil {
			pid = b.proc.Pid
		}
		b.mu.Unlock()
		if n := procReadBytes(pid); n > lastRead {
			lastRead, lastMove = n, time.Now()
		}
		select {
		case <-ctx.Done():
			return "", "", ctx.Err()
		case <-exited:
			b.mu.Lock()
			lp := b.logPath
			b.mu.Unlock()
			tail := fileTail(lp, 40)
			if m := reUnknownArch.FindStringSubmatch(tail); m != nil {
				return "", "", requestError{fmt.Errorf("wbudowany silnik (llama.cpp %s) nie zna architektury modelu „%s” – potrzebna nowsza wersja aplikacji albo silnika (Narzędzia → Programy → llama.cpp)", llamaTag, m[1])}
			}
			return "", "", engineExitError{fmt.Errorf("llama-server zakończył działanie:\n%s", tail)}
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
	if b.proc != nil {
		b.proc.Kill()
	}
	b.proc, b.ready, b.model = nil, false, ""
}

// Do not keep a broken RPC process and its allocations alive while the
// coordinator is waiting for enough RAM to make the next plan.
func (b *Backend) dropSplit(model string, endpoints []string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(endpoints) > 0 && b.model == model && sameRPC(b.rpcKey, strings.Join(endpoints, ",")) {
		b.stopLocked()
	}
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
	if b.proc != nil && !busy && !cfg.Llama.KeepLoaded && time.Since(b.lastUse) > interval("idle") {
		logf("Zwalniam model %s (bezczynny)", b.model)
		b.stopLocked()
	}
}

// sameRPC – te same urządzenia pomocnicze (i ten sam rodzaj: czat/embeddingi), proporcje bez znaczenia.
func sameRPC(a, b string) bool {
	cut := func(k string) string {
		if i := strings.Index(k, "|ts="); i >= 0 {
			rest := k[i+4:]
			k = k[:i]
			if j := strings.Index(rest, "|"); j >= 0 {
				k += rest[j:]
			}
		}
		return k
	}
	return cut(a) == cut(b)
}

// Loading – model, który właśnie się wczytuje (""), i jaka część pliku jest już przeczytana (0 – nie wiadomo).
func (b *Backend) Loading() (string, float64, time.Duration) {
	b.mu.Lock()
	if b.proc == nil || b.ready {
		b.mu.Unlock()
		return "", 0, 0
	}
	model, pid, started := b.model, b.proc.Pid, b.started
	b.mu.Unlock()
	frac := 0.0
	if m, ok := b.find(model); ok && m.Size > 0 {
		if n := procReadBytes(pid); n > 0 {
			frac = float64(n) / float64(m.Size)
			if frac > 0.99 {
				frac = 0.99
			}
		}
	}
	return model, frac, time.Since(started)
}

// Current – model w pamięci albo właśnie wczytywany.
func (b *Backend) Current() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.proc == nil {
		return ""
	}
	return b.model
}

// pickCtx – kontekst dla modelu: ustawiony w urządzeniu, ale nie większy niż ten, na którym model
// uczono, i taki, żeby pamięć podręczna kontekstu (KV cache) zmieściła się obok modelu w RAM.
func (b *Backend) pickCtx(m ModelInfo, cfg Config, rpc []string, split []float64, kvFactor float64) (int, string) {
	requested := cfg.Llama.CtxSize
	g, _ := readGGUFCached(m.path)
	// The forced limit can include gigabytes currently used by Android.
	// Recheck after the previous server was stopped, before allocating KV.
	budget := b.ramBudget
	if total, available := sysMemory(); total > 0 && (budget == 0 || available < budget) {
		budget = available
	}
	local := m.Size
	if len(rpc) > 0 {
		local = localModelBytes(m.Size, rpc, split, b.rpcEndpointLocked(cfg))
	}
	ctx := fitModelContext(requested, g, kvFactor, local, budget, len(rpc) > 0 && isAndroid())
	if ctx != requested {
		return ctx, fmt.Sprintf("kontekst %d tokenów (ustawiono %d, po uwzględnieniu limitu modelu i pamięci)", ctx, requested)
	}
	return ctx, ""
}

// Explicit RPC endpoints can include this machine. Counting the host a
// second time underestimates the local weights, especially with a single RPC.
func localModelBytes(size int64, rpc []string, split []float64, self string) int64 {
	if len(rpc) == 0 || len(split) != len(rpc) {
		return size
	}
	var here, total float64
	for i, ep := range rpc {
		f := split[i]
		if !(f > 0 && f <= 1) {
			return size
		}
		total += f
		if ep == self {
			here += f
		}
	}
	if total < 0.999 || total > 1.001 {
		return size
	}
	return int64(math.Ceil(float64(size) * here / total))
}

func fitModelContext(want int, g ggufInfo, kvFactor float64, local int64, budget uint64, mobileRPC bool) int {
	// llama.cpp accepts a signed 32-bit context. Never forward an invalid
	// legacy setting even when GGUF metadata is absent.
	if want <= 0 || want > math.MaxInt32 {
		want = defaultCtx()
	}
	if g.CtxTrain > 0 {
		want = min(want, g.CtxTrain)
	}
	per := int64(math.Ceil(float64(g.kvPerToken()) * kvFactor))
	if per <= 0 {
		return min(want, defaultCtx())
	}
	free := int64(budget) - local - (512 << 20)
	if mobileRPC {
		// Keep 256 MiB of the 768 MiB cluster reserve for other buffers.
		free = min(free, int64(clusterHeadReserve-(256<<20)))
	}
	// Division avoids overflowing even for a very large requested context.
	limit := max(int64(2048), free/per)
	for int64(want) > limit {
		want = max(2048, want/2)
	}
	return want
}

func (b *Backend) SetRAMBudget(v uint64) {
	b.mu.Lock()
	b.ramBudget = v
	b.mu.Unlock()
}

// UsedWithin – czy wczytany model odpowiadał w ostatnim czasie d.
func (b *Backend) UsedWithin(d time.Duration) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.proc != nil && time.Since(b.lastUse) < d
}

// Ctx – kontekst wczytanego modelu (0 – brak modelu).
func (b *Backend) Ctx() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.proc == nil {
		return 0
	}
	return b.ctx
}

// ---------- rpc-server (udostępnianie RAM) ----------

// RPCInUse – rpc-servery innych urządzeń, w których leży część wczytanego tu modelu.
func (b *Backend) RPCInUse() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.proc == nil {
		return nil
	}
	eps := strings.Split(b.rpcKey, "|")[0]
	if eps == "" {
		return nil
	}
	return strings.Split(eps, ",")
}

// RPCShares – udziały urządzeń z RPCInUse w modelu (--tensor-split); nil – podział wg pamięci urządzeń.
func (b *Backend) RPCShares() []float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.proc == nil {
		return nil
	}
	i := strings.Index(b.rpcKey, "|ts=")
	if i < 0 {
		return nil
	}
	var out []float64
	sum := 0.0
	for _, f := range strings.Split(strings.Split(b.rpcKey[i+4:], "|")[0], ",") {
		var v float64
		fmt.Sscanf(f, "%g", &v)
		out = append(out, v)
		sum += v
	}
	if sum <= 0 {
		return nil
	}
	for k := range out {
		out[k] /= sum
	}
	return out
}

func (b *Backend) RPCRunning() bool {
	port, _ := b.rpcStatus()
	return port != 0
}

func (b *Backend) EnsureRPC(enabled bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	cfg := b.cfg.Snapshot()
	if !enabled || !cfg.Llama.ShareRAM {
		b.stopRPCLocked()
		b.rpcFailAt = time.Time{}
		b.rpcIssue = ""
		if cfg.Llama.ShareRAM {
			b.rpcIssue = "paused"
		}
		return
	}
	encrypted := encRPC.Load()
	bind := "0.0.0.0"
	if encrypted || localLab() {
		bind = "127.0.0.1"
	}
	if b.rpcProc != nil && b.rpcBind != bind {
		b.stopRPCLocked()
	}
	if b.rpcProc != nil {
		if err := ensureRPCTunnelServer(encrypted, b.rpcPort); err != nil {
			b.rpcFailureLocked("tls", err)
		}
		return
	}
	delay := interval("retry")
	if b.rpcIssue == "path" || b.rpcIssue == "missing" {
		delay = interval("missing")
	}
	if time.Since(b.rpcFailAt) < delay {
		return
	}
	rp, err := rpcExecutable(cfg.Llama.RPCPath)
	if err != nil {
		reason := "path"
		if cfg.Llama.RPCPath == "" || cfg.Llama.RPCPath == "@wbudowany" {
			reason = "missing"
		}
		b.rpcFailureLocked(reason, err)
		return
	}
	port, reason, err := selectRPCPort(cfg.Llama.RPCPort, bind, encrypted, isAndroid())
	if err != nil {
		b.rpcFailureLocked(reason, err)
		return
	}
	if port != cfg.Llama.RPCPort {
		logf("RPC: port %d lub port TLS zajęty, wybrano %d", cfg.Llama.RPCPort, port)
	}
	b.rpcPort = port
	b.rpcBind = bind
	args := []string{"-H", bind, "-p", fmt.Sprint(port), "-c"}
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
	logPath := filepath.Join(cfg.Dirs.Cache, "rpc-server.log")
	if lf, err := os.Create(logPath); err == nil {
		cmd.Stdout, cmd.Stderr = lf, lf
		defer lf.Close() // proces ma własną kopię uchwytu
	}
	detach(cmd)
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		b.rpcFailureLocked("start", err)
		return
	}
	b.rpcProc = cmd.Process
	b.rpcReady = false
	b.rpcFailAt = time.Time{}
	b.rpcIssue = "starting"
	go b.watchRPCStart(cmd.Process, port)
	go func() {
		err := cmd.Wait()
		b.mu.Lock()
		unexpected := b.rpcProc == cmd.Process // nie zatrzymaliśmy go sami
		if unexpected {
			b.rpcProc = nil
			b.stopRPCLocked()
			b.rpcIssue = "exit"
			b.rpcFailAt = time.Now()
		}
		b.mu.Unlock()
		if unexpected {
			logf("rpc-server zakończył się nieoczekiwanie (%v): %s", err, strings.ReplaceAll(fileTail(logPath, 3), "\n", " | "))
			if killedBySystem(err) {
				forceKilled("rpc-server (udostępnianie pamięci)")
			}
		}
	}()
	logf("Uruchamianie RPC na porcie %d", port)
}

// ---------- strumieniowanie czatu ----------

type chatChunk struct {
	Choices []struct {
		Delta struct {
			Content   string `json:"content"`
			Reasoning string `json:"reasoning_content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
	Timings *struct {
		PromptN       int     `json:"prompt_n"`
		CacheN        int     `json:"cache_n"`
		PredictedN    int     `json:"predicted_n"`
		PromptPerSec  float64 `json:"prompt_per_second"`
		PredictedPerS float64 `json:"predicted_per_second"`
		DraftN        int     `json:"draft_n"`
		DraftAccepted int     `json:"draft_n_accepted"`
	} `json:"timings"`
}

// chatUsage – ile tokenów zajęła rozmowa (zapytanie + odpowiedź) – panel kompresuje rozmowę,
// zanim przestanie się mieścić w kontekście. Speed – how fast the answer was generated.
type chatUsage struct {
	Prompt, Completion int
	Speed              genSpeed
}

// genSpeed – generation speed of one answer. llama-server reports it in "timings"; for other
// engines it is estimated from the token count and the time since the first streamed text.
type genSpeed struct {
	TokS       float64 `json:"tokS"`                 // generated tokens per second
	PromptTokS float64 `json:"promptTokS,omitempty"` // prompt tokens processed per second
	Tokens     int     `json:"tokens,omitempty"`     // generated tokens
	Cached     int     `json:"cached,omitempty"`     // prompt tokens reused from the cache
	Draft      int     `json:"draft,omitempty"`      // speculative decoding: proposed tokens
	Accepted   int     `json:"accepted,omitempty"`   // speculative decoding: accepted tokens
	Estimated  bool    `json:"estimated,omitempty"`  // computed here, not reported by the engine
}

// valid – a measurement worth showing (very short answers give noise).
func (s genSpeed) valid() bool { return s.TokS > 0 && s.Tokens >= 2 }

func roundTo(v float64, digits int) float64 {
	p := math.Pow(10, float64(digits))
	return math.Round(v*p) / p
}

// maxStreamLine – the longest single line accepted from an engine's event stream.
const maxStreamLine = 16 << 20

// streamChat – wysyła zapytanie do silnika i przekazuje kolejne fragmenty tekstu.
// onThink dostaje „myślenie” modelu (reasoning_content z llama-server) – może być nil.
func streamChat(ctx context.Context, baseURL, key string, body map[string]any, onText, onThink func(string), usage *chatUsage) (string, error) {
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
	finishSeen, validChunks := false, 0
	// ended – the stream is over: an answer cut off (engine crashed, connection lost) or one with
	// no valid data at all is an error, not a finished answer (the job is then retried and resumes)
	ended := func() (string, error) {
		if validChunks == 0 {
			return finish, fmt.Errorf("silnik nie zwrócił poprawnej odpowiedzi")
		}
		return finish, nil
	}
	var firstText time.Time
	countText := func(s string) {
		if firstText.IsZero() {
			firstText = time.Now()
		}
		onText(s)
	}
	defer func() {
		if usage == nil {
			return
		}
		sp := &usage.Speed
		// no timings from the engine – estimate from the reported (or counted) tokens
		if sp.TokS == 0 && !firstText.IsZero() && usage.Completion > 1 {
			if el := time.Since(firstText).Seconds(); el > 0.2 {
				sp.TokS, sp.Tokens, sp.Estimated = float64(usage.Completion-1)/el, usage.Completion, true
			}
		}
		sp.TokS, sp.PromptTokS = roundTo(sp.TokS, 1), roundTo(sp.PromptTokS, 1)
	}()
	buf := make([]byte, 0, 64*1024)
	rd := make([]byte, 16*1024)
	for {
		n, err := resp.Body.Read(rd)
		buf = append(buf, rd[:n]...)
		if len(buf) > maxStreamLine { // a broken or hostile server sending one endless line
			return finish, fmt.Errorf("silnik przysłał zbyt długi wiersz odpowiedzi (ponad %d MB)", maxStreamLine>>20)
		}
		for {
			i := bytes.IndexByte(buf, '\n')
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
				return ended()
			}
			var ch chatChunk
			if json.Unmarshal([]byte(data), &ch) == nil {
				validChunks++
			}
			if json.Unmarshal([]byte(data), &ch) == nil && len(ch.Choices) > 0 {
				if ch.Choices[0].Delta.Content != "" {
					countText(ch.Choices[0].Delta.Content)
				}
				if ch.Choices[0].Delta.Reasoning != "" && onThink != nil {
					onThink(ch.Choices[0].Delta.Reasoning)
				}
				if ch.Choices[0].FinishReason != nil && *ch.Choices[0].FinishReason != "" {
					finish, finishSeen = *ch.Choices[0].FinishReason, true
				}
			}
			if usage != nil && json.Unmarshal([]byte(data), &ch) == nil {
				if ch.Usage != nil && ch.Usage.PromptTokens > 0 {
					usage.Prompt, usage.Completion = ch.Usage.PromptTokens, ch.Usage.CompletionTokens
				} else if ch.Timings != nil && ch.Timings.PromptN+ch.Timings.CacheN > 0 {
					usage.Prompt, usage.Completion = ch.Timings.PromptN+ch.Timings.CacheN, ch.Timings.PredictedN
				}
				if t := ch.Timings; t != nil && t.PredictedPerS > 0 {
					usage.Speed = genSpeed{TokS: t.PredictedPerS, PromptTokS: t.PromptPerSec, Tokens: t.PredictedN,
						Cached: t.CacheN, Draft: t.DraftN, Accepted: t.DraftAccepted}
				}
			}
		}
		if err == io.EOF {
			if !finishSeen {
				return finish, fmt.Errorf("silnik przerwał odpowiedź w połowie (połączenie zamknięte bez zakończenia)")
			}
			return ended()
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
	dirs := []string{filepath.Join(filepath.Dir(exe), "llama"), filepath.Join(filepath.Dir(exe), "..", "llama")}
	if runtime.GOOS == "windows" {
		if root := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(root) {
			dirs = append(dirs, filepath.Join(root, "Programs", "IamTheSwarm", "llama"))
		}
		// A standalone launcher can redirect LOCALAPPDATA to a private per-process directory.
		if home, err := os.UserHomeDir(); err == nil && filepath.IsAbs(home) {
			dirs = append(dirs, filepath.Join(home, "AppData", "Local", "Programs", "IamTheSwarm", "llama"))
		}
		for _, key := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
			if root := os.Getenv(key); filepath.IsAbs(root) {
				dirs = append(dirs, filepath.Join(root, "IamTheSwarm", "llama"))
			}
		}
	}
	detectEngineDirs(dirs)
}

func detectEngineDirs(dirs []string) {
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	for _, d := range dirs {
		if os.Getenv("SWARM_LLAMA_SERVER") == "" {
			if p := filepath.Join(d, "llama-server"+ext); engineExecutable(p) {
				os.Setenv("SWARM_LLAMA_SERVER", p)
			}
		}
		if os.Getenv("SWARM_RPC_SERVER") == "" {
			for _, n := range []string{"rpc-server", "ggml-rpc-server", "llama-rpc-server"} {
				if p := filepath.Join(d, n+ext); engineExecutable(p) {
					os.Setenv("SWARM_RPC_SERVER", p)
					break
				}
			}
		}
	}
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

var reUnknownArch = regexp.MustCompile(`unknown model architecture: '([^']+)'`)

// requestError – silnik odrzucił samo zapytanie (np. za długa rozmowa, obraz dla modelu bez mmproj):
// ponowienie na tym samym modelu nic nie da, więc zadanie kończy się od razu z czytelnym błędem.
type requestError struct{ error }

func (e requestError) Unwrap() error { return e.error }

// engineError – czytelny komunikat zamiast surowej odpowiedzi llama-server.
func engineError(code int, body string) error {
	err := engineErrorText(code, body)
	if code >= 400 && code < 500 {
		return requestError{err}
	}
	return err
}

func engineErrorText(code int, body string) error {
	low := strings.ToLower(body)
	switch {
	case strings.Contains(low, "image input is not supported") || strings.Contains(low, "mmproj"):
		return fmt.Errorf("ten model nie rozumie obrazów (brak pliku mmproj). Wybierz w czacie „🧠 rój dobiera model(e)” albo pobierz model multimodalny razem z plikiem mmproj: Modele → Modele multimodalne")
	case strings.Contains(low, "exceeds the available context") || strings.Contains(low, "context size"):
		var e struct {
			Error struct {
				NCtx int `json:"n_ctx"`
			} `json:"error"`
		}
		json.Unmarshal([]byte(body), &e)
		if e.Error.NCtx > 0 {
			return fmt.Errorf("rozmowa jest za długa dla tego modelu (kontekst: %d tokenów). Panel skompresuje starszą część rozmowy; możesz też zwiększyć „Kontekst (tokeny)” w ustawieniach urządzenia", e.Error.NCtx)
		}
		return fmt.Errorf("rozmowa jest za długa dla tego modelu (kontekst). Panel skompresuje starszą część rozmowy; możesz też zwiększyć „Kontekst (tokeny)” w ustawieniach urządzenia")
	case strings.Contains(low, "audio input is not supported"):
		return fmt.Errorf("ten model nie rozumie dźwięku – wybierz model audio z plikiem mmproj (Modele → Modele multimodalne → audio)")
	}
	if len(body) > 400 {
		body = body[:400] + "…"
	}
	return fmt.Errorf("silnik zwrócił %d: %s", code, body)
}
