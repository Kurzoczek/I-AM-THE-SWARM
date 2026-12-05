package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestReadGGUF(t *testing.T) {
	var b bytes.Buffer
	w := func(v any) { binary.Write(&b, binary.LittleEndian, v) }
	str := func(s string) { w(uint64(len(s))); b.WriteString(s) }
	b.WriteString("GGUF")
	w(uint32(3))
	w(uint64(0)) // tensory
	w(uint64(9)) // pary klucz–wartość
	str("general.architecture")
	w(uint32(8))
	str("llama")
	str("tokenizer.ggml.tokens")
	w(uint32(9))
	w(uint32(8))
	w(uint64(3))
	str("<s>")
	str("a")
	str("b")
	str("llama.rope.freq_base")
	w(uint32(6))
	w(float32(500000))
	str("llama.block_count")
	w(uint32(4))
	w(uint32(16))
	str("llama.attention.head_count")
	w(uint32(4))
	w(uint32(32))
	str("llama.attention.head_count_kv")
	w(uint32(9)) // tablica: liczba głowic na warstwę
	w(uint32(5))
	w(uint64(2))
	w(int32(8))
	w(int32(8))
	str("llama.embedding_length")
	w(uint32(4))
	w(uint32(2048))
	str("llama.context_length")
	w(uint32(4))
	w(uint32(131072))
	str("general.flag")
	w(uint32(7))
	w(uint8(1))
	p := filepath.Join(t.TempDir(), "m.gguf")
	os.WriteFile(p, b.Bytes(), 0o644)
	g, err := readGGUF(p)
	if err != nil {
		t.Fatal(err)
	}
	if g.Arch != "llama" || g.Layers != 16 || g.KVHeads != 8 || g.CtxTrain != 131072 {
		t.Fatalf("złe metadane: %+v", g)
	}
	if got := g.kvPerToken(); got != 16*8*(64+64)*2 {
		t.Fatalf("KV na token: %d", got)
	}
}
