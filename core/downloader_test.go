package main

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func testDownloader(t *testing.T, keep int) *Downloader {
	dir := t.TempDir()
	cfg := &Config{path: filepath.Join(dir, "c.json"), mu: new(sync.Mutex)}
	cfg.Dirs.Cache, cfg.Dirs.Models, cfg.Dirs.Downloads = filepath.Join(dir, "cache"), filepath.Join(dir, "m"), filepath.Join(dir, "d")
	cfg.DownloadsKeepHours = keep
	return &Downloader{cfg: cfg, m: map[string]*DownloadInfo{}}
}

func TestDownloadsPruneAndForget(t *testing.T) {
	d := testDownloader(t, 0)
	now := time.Now()
	d.m["old"] = &DownloadInfo{ID: "old", Status: "gotowe", Started: now.Add(-30 * time.Hour), Finished: now.Add(-25 * time.Hour)}
	d.m["new"] = &DownloadInfo{ID: "new", Status: "gotowe", Started: now, Finished: now}
	d.m["err"] = &DownloadInfo{ID: "err", Status: "błąd", Started: now.Add(-30 * time.Hour), Finished: now.Add(-25 * time.Hour)}
	d.m["run"] = &DownloadInfo{ID: "run", Status: "pobieranie", Started: now}
	ids := map[string]bool{}
	for _, x := range d.List() {
		ids[x.ID] = true
	}
	if ids["old"] || !ids["new"] || !ids["err"] || !ids["run"] {
		t.Fatalf("after 24 h only the old finished entry goes: %v", ids)
	}
	if got := d.Forget("run"); len(got) != 0 {
		t.Fatal("an active download was removed")
	}
	if got := d.Forget(); len(got) != 2 {
		t.Fatalf("clear removed %d, want 2 (new, err)", len(got))
	}
	if len(d.List()) != 1 {
		t.Fatal("the active download must stay")
	}
	never := testDownloader(t, -1)
	never.m["old"] = &DownloadInfo{ID: "old", Status: "gotowe", Finished: now.Add(-1000 * time.Hour)}
	if len(never.List()) != 1 {
		t.Fatal("-1 = keep until removed")
	}
}

func TestDownloadStartDeduplicates(t *testing.T) {
	d := testDownloader(t, 0)
	os.MkdirAll(d.cfg.Snapshot().Dirs.Models, 0o755)
	p := filepath.Join(d.cfg.Snapshot().Dirs.Models, "x.gguf")
	d.m["a"] = &DownloadInfo{ID: "a", Status: "pobieranie", Path: p, cancel: make(chan struct{})}
	got, err := d.Start("http://127.0.0.1:1/x.gguf", "models", "x.gguf")
	if err != nil || got.ID != "a" || len(d.m) != 1 {
		t.Fatalf("second start of the same file: %v %v (%d entries)", got, err, len(d.m))
	}
}
