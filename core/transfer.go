package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type quietTransferKey struct{}

func quietTransfer(ctx context.Context) bool { return ctx.Value(quietTransferKey{}) == true }

type transferStatus struct {
	Active bool   `json:"active"`
	Phase  string `json:"phase"`
	Name   string `json:"name"`
	Done   int64  `json:"done"`
	Total  int64  `json:"total"`
}
type transferMeter struct {
	mu    sync.Mutex
	value transferStatus
}

func (m *transferMeter) snapshot() transferStatus { m.mu.Lock(); defer m.mu.Unlock(); return m.value }
func (m *transferMeter) set(v transferStatus)     { m.mu.Lock(); m.value = v; m.mu.Unlock() }

type transferProgress func(phase string, n int64)

func reportTransfer(fn transferProgress, stage string, n int64) {
	if fn != nil {
		fn(stage, n)
	}
}

func sameModelFile(a, b os.FileInfo) bool {
	return a != nil && b != nil && a.Mode().IsRegular() && b.Mode().IsRegular() && os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}
func checkedNativeCopy(ctx context.Context, src, dst string, info os.FileInfo, notify transferProgress) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	src, err := filepath.Abs(src)
	if err != nil {
		return err
	}
	dst, err = filepath.Abs(dst)
	if err != nil {
		return err
	}
	before, err := os.Lstat(src)
	if err != nil || !sameModelFile(info, before) {
		return fmt.Errorf("plik źródłowy uległ zmianie: %s", src)
	}
	if _, e := os.Lstat(dst); !os.IsNotExist(e) {
		return fmt.Errorf("zajęty cel: %s", dst)
	}
	reportTransfer(notify, "copy", 0)
	if err = nativeModelCopy(ctx, src, dst); err != nil {
		return fmt.Errorf("kopiowanie %s: %w", info.Name(), err)
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	copied, err := os.Lstat(dst)
	if err != nil || !copied.Mode().IsRegular() || copied.Size() != info.Size() || os.SameFile(info, copied) {
		return fmt.Errorf("nieprawidłowa kopia: %s", dst)
	}
	// Both hashes are computed after the system copy. Never use bytes reported
	// by a file manager as evidence that the file is complete.
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if st, e := in.Stat(); e != nil || !sameModelFile(info, st) {
		return fmt.Errorf("zmiana źródła: %s", src)
	}
	h := sha256.New()
	buf := make([]byte, 1<<20)
	reportTransfer(notify, "source", 0)
	for n := int64(0); n < info.Size(); {
		if err := ctx.Err(); err != nil {
			return err
		}
		count, e := io.ReadFull(in, buf[:min(int64(len(buf)), info.Size()-n)])
		if e != nil {
			return e
		}
		h.Write(buf[:count])
		n += int64(count)
		reportTransfer(notify, "source", n)
	}
	reportTransfer(notify, "verify", 0)
	if err = verifyImportedPart(ctx, dst, info.Size(), h.Sum(nil), notify); err != nil {
		return err
	}
	if st, e := os.Lstat(src); e != nil || !sameModelFile(info, st) {
		return fmt.Errorf("źródło zmieniło się podczas kopiowania: %s", src)
	}
	if st, e := os.Lstat(dst); e != nil || !sameModelFile(copied, st) {
		return fmt.Errorf("kopia zmieniła się podczas weryfikacji: %s", dst)
	}
	return ctx.Err()
}

// Interrupt the system cp process or stop before publication on cancellation.
func moveContext() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		ticker := time.NewTicker(120 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if moveCancel.Load() {
					cancel()
					return
				}
			}
		}
	}()
	return ctx, cancel
}
