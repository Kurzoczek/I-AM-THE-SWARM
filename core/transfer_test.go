package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

var transferSamples = []string{"Zażółć gęślą jaźń ąęśćź", "English & (file)", "español niño", "français été œ", "中文模型", "हिन्दी मॉडल", "Українська їжак", "日本語 한국어", "العربية עברית", "A\u0301 😀"}

func TestNativeUnicodeTransfer(t *testing.T) {
	base := t.TempDir()
	ctx := context.WithValue(context.Background(), quietTransferKey{}, true)
	for _, sample := range transferSamples {
		t.Run(sample, func(t *testing.T) {
			root := filepath.Join(base, sample)
			if e := os.Mkdir(root, 0700); e != nil {
				t.Fatal(e)
			}
			src := filepath.Join(root, sample+".bin")
			dst := filepath.Join(root, "kopia.part")
			data := bytes.Repeat([]byte("model"), 65536)
			if e := os.WriteFile(src, data, 0600); e != nil {
				t.Fatal(e)
			}
			st, e := os.Lstat(src)
			if e != nil {
				t.Fatal(e)
			}
			if e = checkedNativeCopy(ctx, src, dst, st, nil); e != nil {
				t.Fatal(e)
			}
			for _, p := range []string{src, dst} {
				b, e := os.ReadFile(p)
				if e != nil || !bytes.Equal(b, data) {
					t.Fatal("data mismatch", e)
				}
			}
			if e = checkedNativeCopy(ctx, src, dst, st, nil); e == nil {
				t.Fatal("overwritten")
			}
		})
	}
}

func TestTransferFolderAndJSON(t *testing.T) {
	if _, err := decodeFolderSelection([]byte{0xff}); err == nil {
		t.Fatal("invalid encoding accepted")
	}
	for _, name := range transferSamples {
		path := filepath.Join(t.TempDir(), name)
		if e := os.Mkdir(path, 0700); e != nil {
			t.Fatal(e)
		}
		selected, err := decodeFolderSelection([]byte(path + "\r\n"))
		if err != nil || selected != path {
			t.Fatal(selected, err)
		}
		a := &App{}
		out, err := a.exportPackage(packageAction{Action: "json", Folder: selected, Definition: &Tool{Name: "sample", Command: "python", Title: name}})
		if err != nil {
			t.Fatal(err)
		}
		file := out.(map[string]string)["path"]
		b, e := os.ReadFile(file)
		var got Tool
		if e != nil || filepath.Dir(file) != path || json.Unmarshal(b, &got) != nil || got.Title != name {
			t.Fatal("JSON round trip", name, e)
		}
	}
}
func TestTransferFolderCommit(t *testing.T) {
	for _, mode := range []string{"rename", "copy", "cancel", "rename-save-fail", "copy-save-fail"} {
		t.Run(mode, func(t *testing.T) {
			moveCancel.Store(false)
			defer moveCancel.Store(false)
			root := t.TempDir()
			cur := filepath.Join(root, "oryginał")
			target := filepath.Join(root, "新模型")
			if e := os.Mkdir(cur, 0700); e != nil {
				t.Fatal(e)
			}
			name := "próba.bin"
			data := []byte("SWARM")
			if e := os.WriteFile(filepath.Join(cur, name), data, 0600); e != nil {
				t.Fatal(e)
			}
			cfg := &Config{mu: &sync.Mutex{}, path: filepath.Join(root, "config.json")}
			cfg.Dirs.Models = cur
			a := &App{cfg: cfg, dataDir: root}
			if mode == "cancel" {
				moveCancel.Store(true)
			}
			if mode == "rename-save-fail" || mode == "copy-save-fail" {
				cfg.path = filepath.Join(root, "missing", "test.json")
			}
			var err error
			if mode == "rename" || mode == "rename-save-fail" {
				err = a.moveModelsTo(cur, target)
			} else {
				err = a.copyModelTree(cur, target)
			}
			if mode == "rename" || mode == "copy" {
				if err != nil || cfg.Dirs.Models != target {
					t.Fatal(err, cfg.Dirs.Models)
				}
				if _, e := os.Stat(cur); !os.IsNotExist(e) {
					t.Fatal("source still present")
				}
			} else if err == nil || cfg.Dirs.Models != cur {
				t.Fatal("failure did not protect original", mode)
			}
			b, e := os.ReadFile(filepath.Join(cfg.Dirs.Models, name))
			if e != nil || !bytes.Equal(b, data) {
				t.Fatal(e)
			}
		})
	}
}
