package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

// FuzzReadGGUF – a damaged or hostile model file must not crash or hang the reader.
func FuzzReadGGUF(f *testing.F) {
	var b bytes.Buffer
	b.WriteString("GGUF")
	binary.Write(&b, binary.LittleEndian, uint32(3))
	binary.Write(&b, binary.LittleEndian, uint64(0))
	binary.Write(&b, binary.LittleEndian, uint64(1))
	binary.Write(&b, binary.LittleEndian, uint64(20))
	b.WriteString("general.architecture")
	binary.Write(&b, binary.LittleEndian, uint32(8))
	binary.Write(&b, binary.LittleEndian, uint64(5))
	b.WriteString("llama")
	f.Add(b.Bytes())
	f.Add([]byte("GGUF\x03\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\xff\xff\xff\xff\x00\x00\x00\x00"))
	dir := f.TempDir()
	f.Fuzz(func(t *testing.T, data []byte) {
		p := filepath.Join(dir, "m.gguf")
		os.WriteFile(p, data, 0o644)
		readGGUF(p)
	})
}

// FuzzStreamChat – arbitrary bytes from an engine (or a hostile external server).
func FuzzStreamChat(f *testing.F) {
	f.Add([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"a\"}}]}\n\ndata: [DONE]\n\n"))
	f.Add([]byte("data: {\"timings\":{\"predicted_per_second\":1e308,\"predicted_n\":-5}}\n\n"))
	var cur atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(cur.Load().([]byte)) }))
	defer srv.Close()
	f.Fuzz(func(t *testing.T, data []byte) {
		cur.Store(data)
		var u chatUsage
		streamChat(context.Background(), srv.URL, "", map[string]any{}, func(string) {}, func(string) {}, &u)
	})
}
