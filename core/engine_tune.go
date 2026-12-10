package main

// Engine tuning – settings that make llama-server faster on the same hardware:
//   - the context cache (KV) kept in 8 bits: half the memory and half the bytes read per token,
//     so longer conversations generate faster and bigger contexts fit;
//   - flash attention (llama.cpp turns it on by itself – a quantized V cache requires it);
//   - prompt cache reuse: the next question in a conversation does not re-read the whole history;
//   - speculative decoding: a small model of the same family proposes a few tokens, the big one
//     checks them in one pass (1.5–2.5× faster answers for big models when the guesses hit).
// Every step can fail on an unusual model or device – the engine is then restarted with less
// tuning and the model is remembered as needing that (until the app restarts).

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Tuning levels tried in order; a failed start lowers the level for that model.
const (
	tunePlain   = 0 // only the settings from the panel
	tuneCache   = 1 // + 8-bit context cache, prompt cache reuse
	tuneDraft   = 2 // + speculative decoding with a draft model
	tuneDefault = tuneDraft
)

// Speculative decoding limits.
const (
	draftMinTarget = 3 << 30 // smaller models gain too little to be worth a second model
	draftMaxRatio  = 6       // the draft is at most 1/6 of the target (otherwise it is too slow)
	draftMinSize   = 80 << 20
	draftNMax      = "8"   // tokens proposed at once
	draftPMin      = "0.6" // stop proposing below this probability
)

// kvCacheType – cache type from the panel: "" (auto) = q8_0, "f16" = no quantization.
func kvCacheType(c *Config) string {
	switch t := strings.ToLower(strings.TrimSpace(c.Llama.KVCache)); t {
	case "", "auto":
		return "q8_0"
	case "f16", "off", "none":
		return ""
	default:
		return t
	}
}

// kvBytesFactor – size of a context cache entry relative to f16.
func kvBytesFactor(t string) float64 {
	switch t {
	case "q8_0":
		return 34.0 / 64 // 32 values in 34 bytes vs 64
	case "q5_0", "q5_1":
		return 24.0 / 64
	case "q4_0", "q4_1", "iq4_nl":
		return 18.0 / 64
	case "f32":
		return 2
	}
	return 1
}

// hasFlag – the user already set this flag in "extra arguments" (their choice wins).
func hasFlag(extra string, names ...string) bool {
	for _, f := range strings.Fields(extra) {
		f, _, _ = strings.Cut(f, "=")
		for _, n := range names {
			if f == n {
				return true
			}
		}
	}
	return false
}

// tuneArgs – llama-server arguments for the tuning level; kv – the cache type actually used.
func tuneArgs(c *Config, level int, emb bool, draft *ModelInfo) (args []string, kv string) {
	extra := c.Llama.ExtraArgs
	if level >= tuneCache && !emb {
		if t := kvCacheType(c); t != "" && !hasFlag(extra, "-ctk", "--cache-type-k", "-ctv", "--cache-type-v", "-fa", "--flash-attn") {
			args = append(args, "-fa", "auto", "-ctk", t, "-ctv", t)
			kv = t
		}
		if !hasFlag(extra, "--cache-reuse") {
			args = append(args, "--cache-reuse", "256")
		}
	}
	if level >= tuneDraft && draft != nil && !emb {
		args = append(args, "-md", draft.path, "--spec-draft-n-max", draftNMax, "--spec-draft-p-min", draftPMin)
		if kv != "" {
			args = append(args, "-ctkd", kv, "-ctvd", kv)
		}
	}
	return args, kv
}

// pickDraft – a small local model with the same tokenizer as m, worth running beside it.
// Not for: split models (the draft would run on one device only), vision models, MoE models
// (checking several tokens at once wakes up more experts – little or no gain), small models.
// The caller holds b.mu (b.local was refreshed by find just before).
func (b *Backend) pickDraft(c *Config, m ModelInfo, rpcParts, ctxSize int, kv string) *ModelInfo {
	if c.Llama.NoDraft || rpcParts > 0 || m.mmproj != "" || m.Size < draftMinTarget ||
		hasFlag(c.Llama.ExtraArgs, "-md", "--model-draft", "--spec-draft-model", "--spec-type") {
		return nil
	}
	tg, err := readGGUFCached(m.path)
	if err != nil || tg.Experts > 0 || tg.TokModel == "" {
		return nil
	}
	var cands []ModelInfo
	for _, d := range b.local {
		if d.Source != "local" || d.path == m.path || d.Size < draftMinSize || d.Size*draftMaxRatio > m.Size || looksAuxiliary(d.Name) {
			continue
		}
		cands = append(cands, d)
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].Size > cands[j].Size }) // the biggest that fits – guesses best
	for _, d := range cands {
		dg, err := readGGUFCached(d.path)
		if err != nil || dg.Embedding || !draftCompatible(tg, dg) {
			continue
		}
		// both models and both caches must fit, with room to spare
		need := float64(m.Size+d.Size)*1.1 + float64(tg.kvPerToken()+dg.kvPerToken())*float64(ctxSize)*kvBytesFactor(kv) + 768<<20
		if b.ramBudget > 0 && need > float64(b.ramBudget) {
			continue
		}
		d := d
		return &d
	}
	return nil
}

// looksAuxiliary – embedding, reranking and speech models are never drafts.
func looksAuxiliary(name string) bool {
	n := strings.ToLower(name)
	for _, w := range []string{"embed", "rerank", "whisper", "mmproj", "bge-", "e5-", "minilm", "eagle", "mtp-", "dflash"} {
		if strings.Contains(n, w) {
			return true
		}
	}
	return false
}

// moeActiveBytes – how much of a MoE model is read for one token: the shared part (attention,
// embeddings, ~8 %) plus the active share of the experts. Qwen3-30B-A3B: ~14 % of the file.
func moeActiveBytes(size int64, experts, used int) int64 {
	if experts <= 0 || used <= 0 || used >= experts {
		return size
	}
	return int64(float64(size) * (0.08 + 0.92*float64(used)/float64(experts)))
}

// estTokS – expected generation speed of a model on a device from its memory bandwidth
// (every token reads the active weights once); 0 – unknown.
func estTokS(b *BenchResult, m ModelInfo) float64 {
	if b == nil || b.MemGBs <= 0 || m.Size <= 0 || m.Source != "local" {
		return 0
	}
	read := m.Size
	if m.Active > 0 {
		read = m.Active
	}
	return b.MemGBs * 0.6 * 1e9 / float64(read)
}

// engineTune – the highest tuning level known to start for each model.
type engineTune struct {
	mu  sync.Mutex
	cap map[string]int
}

func (t *engineTune) level(model string) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if l, ok := t.cap[model]; ok {
		return l
	}
	return tuneDefault
}

func (t *engineTune) reset() {
	t.mu.Lock()
	t.cap = nil
	t.mu.Unlock()
}

// engineSettingsKey – panel settings that need a restart of llama-server to take effect
// (the next question restarts it; thread count and split proportions do not).
func engineSettingsKey(l LlamaConfig) string {
	return fmt.Sprint(l.CtxSize, "|", l.KVCache, "|", l.NoDraft, "|", l.ExtraArgs)
}

func (t *engineTune) lower(model string, failed int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.cap == nil {
		t.cap = map[string]int{}
	}
	t.cap[model] = failed - 1
}

// perfCores – the number of fast cores (big/performance cores on phones and hybrid Intel CPUs),
// from the maximum frequency of every core; 0 when unknown or when all cores are equal.
// Generating tokens waits for the slowest thread, so slow cores in the mix slow everything down.
var perfCores = sync.OnceValue(func() int {
	return fastCores(cpuMaxFreqs("/sys/devices/system/cpu"))
})

// fastCores – cores within 20 % of the fastest one's max frequency; 0 – all equal or unknown.
func fastCores(freqs []int) int {
	if len(freqs) < 2 {
		return 0
	}
	top := 0
	for _, f := range freqs {
		top = maxInt(top, f)
	}
	fast := 0
	for _, f := range freqs {
		if f*100 >= top*80 { // within 20 % of the fastest
			fast++
		}
	}
	if fast == len(freqs) {
		return 0
	}
	return fast
}

func cpuMaxFreqs(root string) []int {
	paths, _ := filepath.Glob(filepath.Join(root, "cpu[0-9]*", "cpufreq", "cpuinfo_max_freq"))
	var out []int
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if v, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil && v > 0 {
			out = append(out, v)
		}
	}
	return out
}

// autoThreads – default thread count for generation: the fast cores when the CPU mixes core
// types, otherwise all cores but one (phones: half – usually the fast ones).
func autoThreads(cores int) int {
	if p := perfCores(); p > 0 && p < cores {
		return maxInt(1, p)
	}
	if isAndroid() {
		return maxInt(1, cores/2)
	}
	return maxInt(1, cores-1)
}
