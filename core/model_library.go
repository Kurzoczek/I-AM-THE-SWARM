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
	meter   transferMeter
	mu      sync.Mutex
	found   map[string]diskModel
	expires time.Time
}
type diskModel struct {
	Conflicts []string       `json:"conflicts,omitempty"`
	Movable   bool           `json:"movable,omitempty"`
	Meta      *modelMetadata `json:"meta,omitempty"`
	ModelFile
	Path    string `json:"path"`
	ID      string `json:"id,omitempty"`
	Missing bool   `json:"missing,omitempty"`
	parts   []os.FileInfo
}

// Use the same logical names as import, including GGUFs nested under other names.
func storageConflicts(dir string) map[string][]string {
	index := make(map[string][]string)
	for _, model := range scanModelFiles(dir) {
		key := strings.ToLower(model.Name)
		if model.Kind == "dir" {
			index[key] = append(index[key], filepath.Join(dir, model.Name))
			continue
		}
		for _, part := range model.Files {
			index[key] = append(index[key], filepath.Join(dir, filepath.FromSlash(part.Rel)))
		}
	}
	return index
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
	deadline := time.Now().Add(interval("scan"))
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
		realPath, resolveErr := filepath.EvalSymlinks(path)
		if resolveErr != nil || !insideModelTree(root, realPath) {
			skipped++
			if d.IsDir() {
				return filepath.SkipDir
			}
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
	l.expires = time.Now().Add(interval("expiry"))
	return out, limited, skipped, err
}

func checkImportedPart(ctx context.Context, path string, size int64, want []byte) error {
	return verifyImportedPart(ctx, path, size, want, nil)
}
func verifyImportedPart(ctx context.Context, path string, size int64, want []byte, notify transferProgress) error {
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
		reportTransfer(notify, "verify", size-left)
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
	return m.importWithMeter(ctx, dir, nil)
}
func (m diskModel) importWithMeter(ctx context.Context, dir string, meter *transferMeter) error {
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
		progress := func(phase string, n int64) {
			if meter != nil {
				meter.set(transferStatus{Active: true, Phase: phase, Name: part.Name(), Done: n, Total: part.Size()})
			}
		}
		src := filepath.Join(filepath.Dir(m.Path), part.Name())
		if err := checkedNativeCopy(ctx, src, filepath.Join(tmp, fmt.Sprint(i)+".part"), part, progress); err != nil {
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

func modelScanDefault(c Config) string {
	if c.Dirs.DefaultModelScanDir != "" {
		return c.Dirs.DefaultModelScanDir
	}
	return c.Dirs.Downloads
}

func validateModelScanDirectory(path string) (string, error) {
	if !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) {
		return "", fmt.Errorf("Podaj pełną ścieżkę do lokalnego folderu")
	}

	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}

	info, err := os.Stat(real)
	if err != nil {
		return "", err
	}

	if !info.IsDir() {
		return "", fmt.Errorf("Wybierz folder")
	}

	return filepath.Clean(real), nil
}

func (a *App) handleModelLibrary(w http.ResponseWriter, r *http.Request) {
	cfg := a.cfg.Snapshot()
	if !cfg.SetupDone || a.callerLevel(r) < lvlAdmin || !fromThisDevice(r) || r.Header.Get("X-Swarm-Node") != "" {
		httpErr(w, 403, "Otwórz panel na urządzeniu z plikami jako administrator")
		return
	}
	lib := &a.library
	if r.Method == "GET" && r.URL.Query().Get("progress") == "1" {
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, 200, lib.meter.snapshot())
		return
	}
	var imported string
	list := func() {
		links := []diskModel{}
		for _, path := range cfg.LinkedModels {
			m, err := diskModelAt(path, false)
			m.Missing = err != nil
			links = append(links, m)
		}
		writeJSON(w, 200, map[string]any{"default": modelDefault(cfg), "previous": cfg.Dirs.PreviousModels, "imported": imported, "transfer": lib.meter.snapshot(), "linked": links, "picker": canPickFolder(), "directory": cfg.Dirs.Models, "scanDefault": modelScanDefault(cfg), "scanFactory": cfg.Dirs.Downloads})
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
		path, err := pickFolder("Wyszukaj modele", modelScanDefault(cfg))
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

	if q.Action == "setModelDefault" || q.Action == "resetModelDefault" {
		if err := a.selectModelDefault(q.Path, q.Action == "resetModelDefault"); err != nil {
			httpErr(w, 409, err.Error())
			return
		}
		cfg = a.cfg.Snapshot()
		list()
		return
	}
	if q.Action == "setScanDefault" || q.Action == "resetScanDefault" {
		next := ""

		if q.Action == "setScanDefault" {
			var err error
			next, err = validateModelScanDirectory(q.Path)
			if err != nil {
				httpErr(w, 400, err.Error())
				return
			}
		}

		a.cfg.mu.Lock()

		previous := a.cfg.Dirs.DefaultModelScanDir
		a.cfg.Dirs.DefaultModelScanDir = next

		err := a.cfg.saveLocked()
		if err != nil {
			a.cfg.Dirs.DefaultModelScanDir = previous
		}

		a.cfg.mu.Unlock()

		if err != nil {
			httpErr(w, 500, err.Error())
			return
		}

		cfg = a.cfg.Snapshot()

		writeJSON(w, 200, map[string]any{
			"scanDefault": modelScanDefault(cfg),
			"scanFactory": cfg.Dirs.Downloads,
		})

		return
	}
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
		items, limited, skipped, err := lib.scan(r.Context(), q.Path, dir)
		if err != nil {
			httpErr(w, 400, err.Error())
			return
		}
		conflicts := storageConflicts(dir)
		for i := range items {
			items[i].Movable = canRelocate(items[i], cfg)
			items[i].Conflicts = conflicts[strings.ToLower(items[i].Name)]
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
	} else if q.Action == "link" || q.Action == "import" || q.Action == "move" {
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
		if q.Action == "move" && q.Path != m.Path {
			httpErr(w, 409, "Wyszukaj modele ponownie")
			return
		}
		q.Path = m.Path
		if paths := storageConflicts(dir)[strings.ToLower(m.Name)]; len(paths) > 0 {
			httpErr(w, 409, "Model o tej nazwie już istnieje: "+paths[0])
			return
		}
		for _, path := range cfg.LinkedModels {
			cur, _ := diskModelAt(path, false)
			if strings.EqualFold(cur.Name, m.Name) && (path != m.Path || q.Action == "link") {
				httpErr(w, 409, "Model o tej nazwie już istnieje")
				return
			}
		}
		if q.Action == "move" {
			if !canRelocate(m, cfg) {
				httpErr(w, 409, "Wyszukaj modele ponownie")
				return
			}
		}
		if q.Action == "import" || q.Action == "move" {
			imported = filepath.Join(dir, filepath.Base(m.Path))
			if m.Kind == "gguf" {
				imported = filepath.Join(dir, m.Name, filepath.Base(m.Path))
			}
			defer lib.meter.set(transferStatus{})
			if err := m.importWithMeter(r.Context(), dir, &lib.meter); err != nil {
				logf("Import %s: %v", filepath.Base(m.Path), err)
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
	if q.Action == "move" {
		m := lib.found[q.ID]
		if r.Context().Err() != nil || !m.unchanged() || !fileExists(imported) || os.Remove(m.Path) != nil {
			httpErr(w, 409, "Kopia zapisana. Sprawdź plik źródłowy.")
			return
		}
		delete(lib.found, q.ID)
	}
	lib.meter.set(transferStatus{})
	logf("Modele: %s · %s", q.Action, filepath.Base(q.Path))
	list()
}
