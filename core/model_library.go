package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// External files never become replication sources. Only an explicit import
// creates files inside the managed tree.
type modelLibrary struct {
	mu      sync.Mutex
	found   map[string]diskModel
	expires time.Time
}
type diskModel struct {
	Meta *modelMetadata `json:"meta,omitempty"`
	ModelFile
	Path    string `json:"path"`
	ID      string `json:"id,omitempty"`
	Missing bool   `json:"missing,omitempty"`
	parts   []os.FileInfo
}

func insideModelTree(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && (rel == "." || filepath.IsLocal(rel))
}
func diskModelAt(path string, verify bool) (diskModel, error) {
	m := diskModel{Path: path}
	file := filepath.Base(path)
	ext := filepath.Ext(file)
	if !filepath.IsAbs(path) || !slices.Contains(modelExts, strings.ToLower(ext)) || strings.HasPrefix(file, ".") || strings.ContainsAny(file, "'\\\r\n\x00") {
		return m, fmt.Errorf("Nieobsługiwany plik modelu")
	}
	m.Name, m.Kind = file, "file"
	count := 1
	if strings.EqualFold(ext, ".gguf") {
		m.Name, m.Kind = strings.TrimSuffix(file, ext), "gguf"
		if strings.Contains(strings.ToLower(m.Name), "mmproj") {
			return m, fmt.Errorf("Projektor obrazu")
		}
		if match := reSplit.FindStringSubmatch(m.Name); match != nil {
			count, _ = strconv.Atoi(match[2])
			if match[1] != "00001" || count < 1 || count > 512 {
				return m, fmt.Errorf("Wybierz pierwszą część GGUF")
			}
			m.Name = strings.TrimSuffix(m.Name, match[0])
		}
	}
	if m.Name == "" || m.Name == "." || m.Name == ".." {
		return m, fmt.Errorf("Nieprawidłowa nazwa")
	}
	for i := 1; i <= count; i++ {
		part := path
		if i > 1 {
			part = filepath.Join(filepath.Dir(path), fmt.Sprintf("%s-%05d-of-%05d%s", m.Name, i, count, ext))
		}
		st, err := os.Lstat(part)
		if err != nil || !st.Mode().IsRegular() || st.Size() == 0 {
			return m, fmt.Errorf("Niedostępny lub pusty plik: %s", filepath.Base(part))
		}
		if verify && m.Kind == "gguf" {
			f, err := os.Open(part)
			if err != nil {
				return m, err
			}
			var header [24]byte
			_, err = io.ReadFull(f, header[:])
			f.Close()
			version := binary.LittleEndian.Uint32(header[4:])
			if err != nil || string(header[:4]) != "GGUF" || version < 2 || version > 3 || binary.LittleEndian.Uint64(header[16:]) > 1<<20 {
				return m, fmt.Errorf("Nieprawidłowy nagłówek GGUF")
			}
		}
		m.parts = append(m.parts, st)
		m.Size += st.Size()
	}
	return m, nil
}
func (m diskModel) unchanged() bool {
	real, err := filepath.EvalSymlinks(m.Path)
	if err != nil || real != m.Path {
		return false
	}
	next, err := diskModelAt(m.Path, true)
	if err != nil || len(next.parts) != len(m.parts) {
		return false
	}
	for i, st := range m.parts {
		n := next.parts[i]
		if !os.SameFile(n, st) || n.Size() != st.Size() || !n.ModTime().Equal(st.ModTime()) {
			return false
		}
	}
	return true
}

func (l *modelLibrary) scan(ctx context.Context, root, managed string) ([]diskModel, bool, int, error) {
	if !filepath.IsAbs(root) || strings.HasPrefix(root, `\\`) {
		return nil, false, 0, fmt.Errorf("Podaj pełną ścieżkę do lokalnego folderu lub pliku")
	}
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, false, 0, err
	}
	if real, e := filepath.EvalSymlinks(managed); e == nil {
		managed = real
	}
	if insideModelTree(managed, root) {
		return nil, false, 0, fmt.Errorf("Folder aplikacji jest już indeksowany automatycznie")
	}
	l.found = map[string]diskModel{}
	out := []diskModel{}
	limited := false
	visited, skipped := 0, 0
	deadline := time.Now().Add(45 * time.Second)
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		visited++
		if visited > 300000 || len(out) >= 500 || time.Now().After(deadline) {
			limited = true
			return filepath.SkipAll
		}
		if e != nil {
			if path == root {
				return e
			}
			skipped++
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if d.IsDir() {
			if path != root && (d.Name() == ".git" || d.Name() == "$RECYCLE.BIN" || insideModelTree(managed, path)) {
				return filepath.SkipDir
			}
			return nil
		}
		if !slices.Contains(modelExts, strings.ToLower(filepath.Ext(path))) && path != root {
			return nil
		}
		m, err := diskModelAt(path, true)
		if err != nil {
			if path == root {
				return err
			}
			skipped++
			return nil
		}
		m.ID = newID()
		l.found[m.ID] = m
		out = append(out, m)
		return nil
	})
	l.expires = time.Now().Add(30 * time.Minute)
	return out, limited, skipped, err
}

func copyModelPart(ctx context.Context, path, dest string, info os.FileInfo) error {
	in, err := os.Open(path)
	if err != nil {
		return err
	}
	defer in.Close()
	if st, e := in.Stat(); e != nil || !os.SameFile(info, st) {
		return fmt.Errorf("Plik źródłowy uległ zmianie")
	}
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer out.Close()
	buf := make([]byte, 1<<20)
	digest := sha256.New()
	for left := info.Size(); left > 0; {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := io.ReadFull(in, buf[:min(int64(len(buf)), left)])
		if err != nil {
			return err
		}
		written, err := out.Write(buf[:n])
		if err != nil {
			return err
		}
		if written != n {
			return io.ErrShortWrite
		}
		digest.Write(buf[:n])
		left -= int64(n)
	}
	if err = out.Sync(); err != nil {
		return err
	}
	if err = out.Close(); err != nil {
		return err
	}
	// Verify the temporary copy by reading it independently, before publication.
	// This detects damaged copies of the correct length as well as truncation.
	return checkImportedPart(ctx, dest, info.Size(), digest.Sum(nil))
}

func checkImportedPart(ctx context.Context, path string, size int64, want []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() || st.Size() != size {
		return fmt.Errorf("Nieprawidłowy rozmiar skopiowanego modelu")
	}
	h := sha256.New()
	buf := make([]byte, 1<<20)
	for left := size; left > 0; {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := io.ReadFull(f, buf[:min(int64(len(buf)), left)])
		if err != nil {
			return err
		}
		h.Write(buf[:n])
		left -= int64(n)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	var end [1]byte
	if n, err := f.Read(end[:]); n != 0 || err != io.EOF {
		return fmt.Errorf("Rozmiar kopii zmienił się podczas weryfikacji")
	}
	if !bytes.Equal(h.Sum(nil), want) {
		return fmt.Errorf("Suma SHA256 skopiowanego modelu nie zgadza się ze źródłem")
	}
	return nil
}

func (m diskModel) importInto(ctx context.Context, dir string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	if free := freeAt(dir); free > 0 && uint64(m.Size) > free {
		return fmt.Errorf("Za mało wolnego miejsca")
	}
	tmp, err := os.MkdirTemp(dir, ".swarm-import-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	for i, part := range m.parts {
		src := filepath.Join(filepath.Dir(m.Path), part.Name())
		if err := copyModelPart(ctx, src, filepath.Join(tmp, fmt.Sprint(i)+".part"), part); err != nil {
			return err
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if !m.unchanged() {
		return fmt.Errorf("Plik źródłowy uległ zmianie")
	}
	target := filepath.Join(dir, filepath.Base(m.Path))
	if m.Kind == "gguf" {
		target = filepath.Join(dir, m.Name)
		for i, part := range m.parts {
			if err := os.Rename(filepath.Join(tmp, fmt.Sprint(i)+".part"), filepath.Join(tmp, part.Name())); err != nil {
				return err
			}
		}
		if _, err := os.Lstat(target); !os.IsNotExist(err) {
			return fmt.Errorf("Folder docelowy już istnieje")
		}
		return os.Rename(tmp, target)
	}
	// Reserve the destination exclusively, including on FAT/exFAT and Android
	// storage where hard links may not be supported.
	reservation, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	info, err := reservation.Stat()
	reservation.Close()
	if err != nil {
		return err
	}
	if current, e := os.Lstat(target); e != nil || !os.SameFile(current, info) || current.Size() != 0 {
		return fmt.Errorf("Plik docelowy uległ zmianie")
	}
	err = os.Rename(filepath.Join(tmp, "0.part"), target)
	if err != nil {
		if current, e := os.Lstat(target); e == nil && os.SameFile(current, info) && current.Size() == 0 {
			os.Remove(target)
		}
	}
	return err
}

func (c *Config) storeLinks(paths []string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	prev := c.LinkedModels
	c.LinkedModels = paths
	if err := c.saveLocked(); err != nil {
		c.LinkedModels = prev
		return err
	}
	return nil
}

func (a *App) handleModelLibrary(w http.ResponseWriter, r *http.Request) {
	cfg := a.cfg.Snapshot()
	if !cfg.SetupDone || a.callerLevel(r) < lvlAdmin || !fromThisDevice(r) || r.Header.Get("X-Swarm-Node") != "" {
		httpErr(w, 403, "Otwórz panel na urządzeniu z plikami jako administrator")
		return
	}
	lib := &a.library
	list := func() {
		links := []diskModel{}
		for _, path := range cfg.LinkedModels {
			m, err := diskModelAt(path, false)
			m.Missing = err != nil
			links = append(links, m)
		}
		writeJSON(w, 200, map[string]any{"linked": links, "picker": canPickFolder(), "directory": cfg.Dirs.Models})
	}
	if r.Method == "GET" {
		list()
		return
	}
	if r.Method != "POST" {
		httpErr(w, 405, "GET / POST")
		return
	}
	var q struct {
		Action, Path, ID string
		LoRA             bool
	}
	if err := readJSON(r, &q); err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	if q.Action == "pick" && canPickFolder() {
		path, err := pickFolder("Wyszukaj modele", cfg.Dirs.Downloads)
		if err != nil {
			httpErr(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, map[string]string{"path": path})
		return
	}
	if !lib.mu.TryLock() {
		httpErr(w, 409, "Trwa operacja na modelach")
		return
	}
	defer lib.mu.Unlock()
	if moveNow().Running {
		httpErr(w, 409, "Trwa przenoszenie modeli")
		return
	}
	cfg = a.cfg.Snapshot()
	dir := cfg.Dirs.Models
	if q.Action == "lora" {
		reply := map[string]any{"items": localGGUFs(r.Context(), &cfg)}
		if path := strings.TrimSpace(q.Path); path != "" {
			if h, e := adapterHeader(path); e == nil {
				reply["adapter"] = h
			} else {
				reply["warning"] = e.Error()
			}
		}
		writeJSON(w, 200, reply)
		return
	}
	if q.Action == "scan" {
		items, limited, skipped, err := lib.scan(r.Context(), strings.TrimSpace(q.Path), dir)
		if err != nil {
			httpErr(w, 400, err.Error())
			return
		}
		if q.LoRA {
			selected := items[:0]
			for _, m := range items {
				if r.Context().Err() != nil {
					return
				}
				if m.Kind != "gguf" {
					continue
				}
				h, e := modelHeader(m.Path)
				if e != nil {
					skipped++
					continue
				}
				m.Meta = &h
				selected = append(selected, m)
			}
			items = selected
		}
		writeJSON(w, 200, map[string]any{"items": items, "limited": limited, "skipped": skipped})
		return
	}
	if q.Action == "unlink" {
		if !slices.Contains(cfg.LinkedModels, q.Path) {
			httpErr(w, 404, "Brak powiązania")
			return
		}
	} else if q.Action == "link" || q.Action == "import" {
		m, ok := lib.found[q.ID]
		if !ok || time.Now().After(lib.expires) || !m.unchanged() || insideModelTree(dir, m.Path) {
			httpErr(w, 409, "Wyszukaj modele ponownie")
			return
		}
		if m.Kind == "gguf" && q.Action == "link" {
			if h, e := modelHeader(m.Path); e != nil || h.Adapter {
				httpErr(w, 400, "Wybierz model bazowy GGUF")
				return
			}
		}
		q.Path = m.Path
		for _, cur := range scanModelFiles(dir) {
			if strings.EqualFold(cur.Name, m.Name) {
				httpErr(w, 409, "Model o tej nazwie już istnieje")
				return
			}
		}
		for _, path := range cfg.LinkedModels {
			cur, _ := diskModelAt(path, false)
			if strings.EqualFold(cur.Name, m.Name) && (path != m.Path || q.Action == "link") {
				httpErr(w, 409, "Model o tej nazwie już istnieje")
				return
			}
		}
		if q.Action == "import" {
			if err := m.importInto(r.Context(), dir); err != nil {
				httpErr(w, 400, err.Error())
				return
			}
		}
	} else {
		httpErr(w, 400, "Nieznana operacja")
		return
	}
	if q.Action == "link" {
		cfg.LinkedModels = append(cfg.LinkedModels, q.Path)
	} else {
		cfg.LinkedModels = slices.DeleteFunc(cfg.LinkedModels, func(p string) bool { return p == q.Path })
	}
	if err := a.cfg.storeLinks(cfg.LinkedModels); err != nil {
		httpErr(w, 500, err.Error())
		return
	}
	a.ag.be.Rescan()
	logf("Modele: %s · %s", q.Action, filepath.Base(q.Path))
	list()
}
