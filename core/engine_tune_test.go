package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---------- fake llama-server: the test binary started again with FAKE_LLAMA=1 ----------

func TestMain(m *testing.M) {
	if os.Getenv("FAKE_LLAMA") == "1" {
		fakeLlamaServer(os.Args[1:])
		return
	}
	os.Exit(m.Run())
}

// fakeLlamaServer – answers /health and streams a two-word answer with llama.cpp "timings".
// FAKE_LLAMA_REJECT – exit at once when this argument is given (an unsupported setting).
func fakeLlamaServer(args []string) {
	if f := os.Getenv("FAKE_LLAMA_LOG"); f != "" {
		lf, _ := os.OpenFile(f, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		fmt.Fprintln(lf, strings.Join(args, " "))
		lf.Close()
	}
	for _, a := range args {
		if r := os.Getenv("FAKE_LLAMA_REJECT"); r != "" && a == r {
			fmt.Fprintf(os.Stderr, "error: unsupported argument %s\n", a)
			os.Exit(1)
		}
	}
	port := ""
	for i, a := range args {
		if a == "--port" && i+1 < len(args) {
			port = args[i+1]
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{"status":"ok"}`)) })
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Ala \"},\"finish_reason\":null}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"ma kota\"},\"finish_reason\":null}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":12,\"completion_tokens\":40},"+
			"\"timings\":{\"cache_n\":8,\"prompt_n\":4,\"prompt_per_second\":321.04,\"predicted_n\":40,\"predicted_per_second\":17.456,\"draft_n\":30,\"draft_n_accepted\":21}}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	})
	http.ListenAndServe("127.0.0.1:"+port, mux)
}

// ---------- synthetic GGUF files ----------

type ggufKV struct {
	key string
	val any // string, uint32, int32, bool, []string
}

func writeGGUF(t *testing.T, path string, kvs []ggufKV, size int64) {
	t.Helper()
	var b bytes.Buffer
	le := binary.LittleEndian
	str := func(s string) { binary.Write(&b, le, uint64(len(s))); b.WriteString(s) }
	b.WriteString("GGUF")
	binary.Write(&b, le, uint32(3))
	binary.Write(&b, le, uint64(0))
	binary.Write(&b, le, uint64(len(kvs)))
	for _, kv := range kvs {
		str(kv.key)
		switch v := kv.val.(type) {
		case string:
			binary.Write(&b, le, uint32(8))
			str(v)
		case uint32:
			binary.Write(&b, le, uint32(4))
			binary.Write(&b, le, v)
		case int32:
			binary.Write(&b, le, uint32(5))
			binary.Write(&b, le, v)
		case bool:
			binary.Write(&b, le, uint32(7))
			if v {
				b.WriteByte(1)
			} else {
				b.WriteByte(0)
			}
		case []string:
			binary.Write(&b, le, uint32(9))
			binary.Write(&b, le, uint32(8))
			binary.Write(&b, le, uint64(len(v)))
			for _, s := range v {
				str(s)
			}
		default:
			t.Fatalf("unsupported %T", v)
		}
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	if size > int64(b.Len()) {
		if err := os.Truncate(path, size); err != nil { // sparse – no disk space used
			t.Fatal(err)
		}
	}
}

func vocab(n int, tag string) []string {
	v := make([]string, n)
	for i := range v {
		v[i] = fmt.Sprintf("t%d", i)
	}
	if tag != "" {
		v[n-1] = tag
	}
	return v
}

func llmKVs(arch string, toks []string, extra ...ggufKV) []ggufKV {
	kvs := []ggufKV{
		{"general.architecture", arch},
		{arch + ".block_count", uint32(28)},
		{arch + ".attention.head_count", uint32(16)},
		{arch + ".attention.head_count_kv", uint32(8)},
		{arch + ".embedding_length", uint32(2048)},
		{arch + ".context_length", uint32(32768)},
		{"tokenizer.ggml.model", "gpt2"},
		{"tokenizer.ggml.tokens", toks},
		{"tokenizer.ggml.bos_token_id", uint32(1)},
		{"tokenizer.ggml.eos_token_id", uint32(2)},
		{"tokenizer.ggml.add_bos_token", false},
	}
	return append(kvs, extra...)
}

func TestReadGGUFTokenizerAndExperts(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "moe.gguf")
	writeGGUF(t, p, llmKVs("qwen3moe", vocab(300, ""), ggufKV{"qwen3moe.expert_count", uint32(128)}, ggufKV{"qwen3moe.expert_used_count", uint32(8)}), 0)
	g, err := readGGUF(p)
	if err != nil {
		t.Fatal(err)
	}
	if g.Arch != "qwen3moe" || g.Layers != 28 || g.Experts != 128 || g.ExpertsUsed != 8 || g.TokModel != "gpt2" ||
		len(g.tokenHash) != 300 || g.BOS != 1 || g.EOS != 2 || g.AddBOS != 0 || g.AddEOS != -1 || g.Embedding {
		t.Fatalf("parsed %+v", g)
	}
}

func TestDraftCompatible(t *testing.T) {
	dir := t.TempDir()
	read := func(name string, kvs []ggufKV) ggufInfo {
		p := filepath.Join(dir, name)
		writeGGUF(t, p, kvs, 0)
		g, err := readGGUF(p)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	target := read("t.gguf", llmKVs("qwen2", vocab(400, "")))
	cases := []struct {
		name string
		kvs  []ggufKV
		want bool
	}{
		{"same", llmKVs("qwen2", vocab(400, "")), true},
		{"smaller vocab within 128", llmKVs("qwen2", vocab(300, "")), true},
		{"vocab too different", llmKVs("qwen2", vocab(200, "")), false},
		{"different token text", llmKVs("qwen2", vocab(400, "<think>")), false},
		{"different token before id 5 is ignored", llmKVs("qwen2", append([]string{"x"}, vocab(400, "")[1:]...)), true},
		{"other tokenizer", append(llmKVs("qwen2", vocab(400, ""))[:6], ggufKV{"tokenizer.ggml.model", "llama"}, ggufKV{"tokenizer.ggml.tokens", vocab(400, "")}), false},
		{"bos added only in draft", append(llmKVs("qwen2", vocab(400, ""))[:10], ggufKV{"tokenizer.ggml.add_bos_token", true}), false},
	}
	for _, c := range cases {
		if got := draftCompatible(target, read(strings.ReplaceAll(c.name, " ", "_")+".gguf", c.kvs)); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestTuneArgs(t *testing.T) {
	c := &Config{}
	d := &ModelInfo{Name: "small", path: "/m/small.gguf"}
	args, kv := tuneArgs(c, tuneDraft, false, d)
	got := strings.Join(args, " ")
	want := "-fa auto -ctk q8_0 -ctv q8_0 --cache-reuse 256 -md /m/small.gguf --spec-draft-n-max 8 --spec-draft-p-min 0.6 -ctkd q8_0 -ctvd q8_0"
	if got != want || kv != "q8_0" {
		t.Fatalf("level 2:\n got %q\nwant %q (kv %q)", got, want, kv)
	}
	if args, _ := tuneArgs(c, tuneCache, false, d); strings.Contains(strings.Join(args, " "), "-md") {
		t.Fatal("level 1 must not add a draft model")
	}
	if args, kv := tuneArgs(c, tunePlain, false, d); len(args) != 0 || kv != "" {
		t.Fatalf("level 0: %v", args)
	}
	if args, _ := tuneArgs(c, tuneDraft, true, d); len(args) != 0 {
		t.Fatalf("embeddings: %v", args)
	}
	c.Llama.KVCache = "f16"
	if args, kv := tuneArgs(c, tuneCache, false, nil); strings.Join(args, " ") != "--cache-reuse 256" || kv != "" {
		t.Fatalf("f16: %v %q", args, kv)
	}
	c.Llama.KVCache, c.Llama.ExtraArgs = "", "-ctk=f16 --cache-reuse 64"
	if args, kv := tuneArgs(c, tuneCache, false, nil); len(args) != 0 || kv != "" {
		t.Fatalf("user flags must win: %v", args)
	}
	if kvBytesFactor("q8_0") >= 0.6 || kvBytesFactor("") != 1 {
		t.Fatal("kv factor")
	}
}

func TestPerfCoresAndThreads(t *testing.T) {
	root := t.TempDir()
	for i, f := range []int{3000000, 3000000, 2000000, 2000000, 2000000, 2000000, 3050000, 1000000} {
		d := filepath.Join(root, fmt.Sprintf("cpu%d", i), "cpufreq")
		os.MkdirAll(d, 0o755)
		os.WriteFile(filepath.Join(d, "cpuinfo_max_freq"), []byte(fmt.Sprintf("%d\n", f)), 0o644)
	}
	freqs := cpuMaxFreqs(root)
	if len(freqs) != 8 {
		t.Fatalf("freqs %v", freqs)
	}
	if n := fastCores(freqs); n != 3 {
		t.Fatalf("fast cores %d, want 3", n)
	}
	if n := fastCores([]int{2000, 2000, 2000}); n != 0 {
		t.Fatalf("equal cores: %d", n)
	}
}

func TestMoEActiveAndSpeed(t *testing.T) {
	size := int64(18 << 30)
	a := moeActiveBytes(size, 128, 8)
	if r := float64(a) / float64(size); r < 0.12 || r > 0.16 {
		t.Fatalf("active share %.3f", r)
	}
	if moeActiveBytes(size, 0, 0) != size {
		t.Fatal("dense")
	}
	b := &BenchResult{MemGBs: 20}
	dense := estTokS(b, ModelInfo{Size: size, Source: "local"})
	moe := estTokS(b, ModelInfo{Size: size, Active: a, Source: "local"})
	if dense > 1 || moe < 4 || moe < 6*dense {
		t.Fatalf("dense %.1f moe %.1f tok/s", dense, moe)
	}
	if estTokS(nil, ModelInfo{Size: 1}) != 0 {
		t.Fatal("no bench")
	}
}

func TestStreamChatSpeedEstimated(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fl := w.(http.Flusher)
		for i := 0; i < 3; i++ {
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":\"x%d \"}}]}\n\n", i)
			fl.Flush()
			time.Sleep(150 * time.Millisecond)
		}
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":5,\"completion_tokens\":7}}\n\ndata: [DONE]\n\n")
	}))
	defer srv.Close()
	var u chatUsage
	if _, err := streamChat(context.Background(), srv.URL, "", map[string]any{}, func(string) {}, nil, &u); err != nil {
		t.Fatal(err)
	}
	// 6 tokens after the first one in ~0.45 s
	if !u.Speed.Estimated || u.Speed.TokS < 8 || u.Speed.TokS > 20 || u.Speed.Tokens != 7 {
		t.Fatalf("speed %+v", u.Speed)
	}
}

// TestEngineTuningFallback – the engine started with a draft model and the 8-bit cache, then
// (rejected) without the draft, then the answer carries the engine's speed.
func TestEngineTuningFallback(t *testing.T) {
	if _, err := os.Stat(os.Args[0]); err != nil {
		t.Skip("no test binary")
	}
	dir := t.TempDir()
	models := filepath.Join(dir, "models")
	os.MkdirAll(models, 0o755)
	writeGGUF(t, filepath.Join(models, "big-7b.gguf"), llmKVs("qwen2", vocab(400, "")), 4<<30)
	writeGGUF(t, filepath.Join(models, "small-0.5b.gguf"), llmKVs("qwen2", vocab(380, "")), 300<<20)
	writeGGUF(t, filepath.Join(models, "other-1b.gguf"), llmKVs("llama", vocab(400, "<|eot|>")), 400<<20)
	logf := filepath.Join(dir, "args.log")
	t.Setenv("FAKE_LLAMA", "1")
	t.Setenv("FAKE_LLAMA_LOG", logf)
	t.Setenv("FAKE_LLAMA_REJECT", "-md")

	cfg := &Config{path: filepath.Join(dir, "cfg.json"), mu: new(sync.Mutex)}
	cfg.Dirs.Models, cfg.Dirs.Cache = models, filepath.Join(dir, "cache")
	cfg.Llama.ServerPath, cfg.Llama.CtxSize = os.Args[0], 8192
	b := newBackend(cfg)
	defer b.Stop()
	var notes []string
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	url, _, err := b.EnsureFull(ctx, "big-7b", nil, nil, 2, false, func(s string) { notes = append(notes, s) })
	if err != nil {
		t.Fatalf("start: %v\nnotes: %v", err, notes)
	}
	raw, _ := os.ReadFile(logf)
	runs := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(runs) != 2 || !strings.Contains(runs[0], "-md "+filepath.Join(models, "small-0.5b.gguf")) ||
		strings.Contains(runs[1], "-md") || !strings.Contains(runs[1], "-ctk q8_0") || !strings.Contains(runs[1], "--cache-reuse 256") {
		t.Fatalf("engine starts:\n%s", raw)
	}
	if b.tune.level("big-7b") != tuneCache {
		t.Fatalf("remembered level %d", b.tune.level("big-7b"))
	}
	var u chatUsage
	text := ""
	if _, err := streamChat(ctx, url, "", map[string]any{}, func(s string) { text += s }, nil, &u); err != nil {
		t.Fatal(err)
	}
	if text != "Ala ma kota" || u.Speed.TokS != 17.5 || u.Speed.PromptTokS != 321 || u.Speed.Accepted != 21 || u.Speed.Draft != 30 || u.Speed.Cached != 8 || u.Speed.Estimated {
		t.Fatalf("answer %q speed %+v", text, u.Speed)
	}
	// the same model again – the running engine is reused, no new start
	if _, _, err := b.EnsureFull(ctx, "big-7b", nil, nil, 4, false, nil); err != nil {
		t.Fatal(err)
	}
	if raw2, _ := os.ReadFile(logf); len(raw2) != len(raw) {
		t.Fatal("engine restarted for the same model")
	}
	// new engine settings – restarted, the speed-ups tried again (the draft is rejected again)
	cfg.Update(func(c *Config) { c.Llama.NoDraft = true })
	if _, _, err := b.EnsureFull(ctx, "big-7b", nil, nil, 4, false, nil); err != nil {
		t.Fatal(err)
	}
	raw3, _ := os.ReadFile(logf)
	runs = strings.Split(strings.TrimSpace(string(raw3)), "\n")
	if len(runs) != 3 || strings.Contains(runs[2], "-md") {
		t.Fatalf("after settings change:\n%s", raw3)
	}
}
