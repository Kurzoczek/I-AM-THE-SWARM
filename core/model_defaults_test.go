package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestWhisperMoveAndConflicts(t *testing.T) {
	var c Config
	src, dst := t.TempDir(), t.TempDir()
	c.Dirs.Models = dst
	c.Dirs.PreviousModels = src
	write := func(root, name, body string) string {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	path := write(src, "whisper/ggml-small.bin", "whisper")
	m, err := diskModelAt(path, true)
	if err != nil || !canRelocate(m, c) {
		t.Fatal("Whisper not movable", err)
	}
	if err = m.importInto(context.Background(), dst); err != nil {
		t.Fatal(err)
	}
	write(dst, "q.gguf", "1")
	write(dst, "Qwen/q.gguf", "2")
	index := storageConflicts(dst)
	if len(index["q"]) != 2 || len(index["ggml-small.bin"]) != 1 {
		t.Fatal(index)
	}
	dest := write(dst, "ggml-small.bin", "other")
	if m.importInto(context.Background(), dst) == nil {
		t.Fatal("overwrite")
	}
	for p, want := range map[string]string{dest: "other", path: "whisper"} {
		b, e := os.ReadFile(p)
		if e != nil || string(b) != want {
			t.Fatal(p, e)
		}
	}
	m.Path = filepath.Join(src, "ggml-00001-of-00002.bin")
	if canRelocate(m, c) {
		t.Fatal("shard")
	}
}

func TestModelDefaultSwitch(t *testing.T) {
	old := t.TempDir()
	dest := filepath.Join(t.TempDir(), "Żółć 模型")
	if err := os.Mkdir(dest, 0700); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{old, dest} {
		if err := os.WriteFile(filepath.Join(dir, "keep"), []byte(dir), 0600); err != nil {
			t.Fatal(err)
		}
	}
	c := &Config{mu: &sync.Mutex{}, path: filepath.Join(t.TempDir(), "config.json")}
	c.Dirs.Models = old
	c.Dirs.Downloads = "custom"
	c.Dirs.DefaultModelScanDir = "scan"
	if err := c.setModelDefault(dest, false); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(c.path)
	if err != nil {
		t.Fatal(err)
	}
	var saved Config
	if err = json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	real, _ := filepath.EvalSymlinks(dest)
	if saved.Dirs.Models != real || modelDefault(saved) != real || saved.Dirs.PreviousModels != old || saved.Dirs.Downloads != "custom" || modelScanDefault(saved) != "scan" {
		t.Fatal(saved.Dirs)
	}
	for _, dir := range []string{old, dest} {
		b, err := os.ReadFile(filepath.Join(dir, "keep"))
		if err != nil || string(b) != dir {
			t.Fatal("unexpected file change", err)
		}
	}
	before := c.Dirs
	c.path = filepath.Join(old, "missing", "config.json")
	if c.setModelDefault(old, false) == nil || c.Dirs != before {
		t.Fatal("failed save changed directories")
	}
	if c.setModelDefault("relative", false) == nil {
		t.Fatal("relative path accepted")
	}
}

func TestModelMoveScope(t *testing.T) {
	var c Config
	c.Dirs.Models = t.TempDir()
	c.Dirs.PreviousModels = t.TempDir()
	c.Dirs.DefaultModels = c.Dirs.Models
	m := diskModel{Path: filepath.Join(c.Dirs.PreviousModels, "one.gguf"), parts: make([]os.FileInfo, 1)}
	m.Kind = "gguf"
	if !canRelocate(m, c) {
		t.Fatal("previous folder excluded")
	}
	m.parts = append(m.parts, nil)
	if canRelocate(m, c) {
		t.Fatal("partial move allowed")
	}
	m.parts = m.parts[:1]
	m.Path = filepath.Join(t.TempDir(), "one.gguf")
	if canRelocate(m, c) {
		t.Fatal("unrelated folder allowed")
	}
}
