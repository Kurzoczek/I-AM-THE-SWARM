package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// A package contains a standard tool.json and an optional files/ tree.
// {package} is expanded once, on installation, never by the job runner.
const (
	packageBytes   = 8 << 30
	packageUpload  = packageBytes + (32 << 20)
	packageEntries = 10000
	packageJSON    = 1 << 20
	packageRoot    = "{package}"
)

var packageName = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9_.-]{0,95}$`)
var packageReserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[0-9¹²³]|lpt[0-9¹²³])([ .]|$)`)

type toolPlan struct {
	Upload string   `json:"upload,omitempty"`
	Tool   Tool     `json:"tool"`
	Names  []string `json:"files"`
	Size   int64    `json:"size"`
	Digest string   `json:"digest"`
	seen   map[string]bool
}

func (p *toolPlan) add(name string, size uint64) error {
	if len(p.Names) >= packageEntries || size > packageBytes || p.Size+int64(size) > packageBytes {
		return fmt.Errorf("limit ZIP: 10 000 wpisów, 8 GiB po rozpakowaniu")
	}
	path := strings.TrimSuffix(name, "/")
	if len(name) > 1024 || !utf8.ValidString(path) || !fs.ValidPath(path) || path == "." || !filepath.IsLocal(path) || strings.ContainsAny(path, `\:*?"<>|`) {
		return fmt.Errorf("nieprawidłowa ścieżka ZIP: %q", name)
	}
	if p.seen == nil {
		p.seen = map[string]bool{}
	}
	for _, part := range strings.Split(path, "/") {
		if strings.TrimRight(part, ". ") != part || packageReserved.MatchString(part) || strings.IndexFunc(part, func(r rune) bool { return r < 32 }) >= 0 {
			return fmt.Errorf("nieprzenośna nazwa: %q", name)
		}
	}
	key := strings.ToLower(path)
	if p.seen[key] {
		return fmt.Errorf("powtórzony wpis: %q", name)
	}
	p.seen[key] = true
	p.Names = append(p.Names, name)
	p.Size += int64(size)
	return nil
}

func checkPackageTool(t Tool) error {
	if !packageName.MatchString(t.Name) || strings.TrimSpace(t.Command) == "" || strings.ContainsRune(t.Command, 0) {
		return fmt.Errorf("sprawdź nazwę i polecenie narzędzia")
	}
	if t.Needs != "" && !packageName.MatchString(t.Needs) {
		return fmt.Errorf("nieprawidłowe pole needs")
	}
	return nil
}

// Preserve placeholders for swarm-managed paths and external dependencies.
func mapPackagePaths(t *Tool, from, to string) {
	replace := func(s string) string {
		if from == packageRoot {
			if strings.HasPrefix(s, packageRoot+"/") {
				return filepath.Join(to, filepath.FromSlash(strings.TrimPrefix(s, packageRoot+"/")))
			}
			s = strings.ReplaceAll(s, packageRoot+"/", to+string(filepath.Separator))
			return strings.ReplaceAll(s, packageRoot, to)
		}
		norm := filepath.ToSlash(s)
		prefix := filepath.ToSlash(from)
		if norm == prefix {
			return to
		}
		if strings.Contains(norm, prefix+"/") {
			return strings.ReplaceAll(norm, prefix+"/", to+"/")
		}
		return s
	}
	t.WorkDir = replace(t.WorkDir)
	t.Command = replace(t.Command)
	for i, v := range t.Args {
		t.Args[i] = replace(v)
	}
	for i, v := range t.Params {
		t.Params[i].Default = replace(v.Default)
	}
	t.Stdin = replace(t.Stdin)
	t.OutputGlob = replace(t.OutputGlob)
}

func scanToolFolder(t Tool, root, config string) (toolPlan, error) {
	p := toolPlan{Tool: t, Names: []string{}}
	if err := checkPackageTool(t); err != nil {
		return p, err
	}
	if root == "" {
		return p, nil
	}
	root = filepath.Clean(root)
	if !filepath.IsAbs(root) || filepath.Dir(root) == root || strings.HasPrefix(root, `\\`) {
		return p, fmt.Errorf("wybierz osobny folder narzędzia")
	}
	home, _ := os.UserHomeDir()
	if strings.EqualFold(root, home) {
		return p, fmt.Errorf("nie można spakować całego katalogu domowego")
	}
	if rel, err := filepath.Rel(root, config); err == nil && filepath.IsLocal(rel) {
		return p, fmt.Errorf("folder zawiera konfigurację roju")
	}
	rootInfo, err := os.Lstat(root)
	if err != nil {
		return p, err
	}
	if !rootInfo.IsDir() || rootInfo.Mode()&os.ModeSymlink != 0 {
		return p, fmt.Errorf("wybierz folder bez dowiązań")
	}
	mapPackagePaths(&p.Tool, root, packageRoot)
	if p.Tool.WorkDir == "" {
		p.Tool.WorkDir = packageRoot
	}
	// Prefer a real command from this directory, including Windows PATHEXT
	// and programs in nested bin/ directories. Outside dependencies stay external.
	cmd := t.Command
	if !filepath.IsAbs(cmd) && !strings.Contains(cmd, "{") && filepath.IsLocal(cmd) {
		candidates := []string{filepath.Join(root, cmd)}
		if runtime.GOOS == "windows" && filepath.Ext(cmd) == "" {
			candidates = append(candidates, filepath.Join(root, cmd+".exe"))
		}
		if resolved, ok := toolCommand(t); ok && filepath.IsAbs(resolved) {
			candidates = append(candidates, resolved)
		}
		for _, candidate := range candidates {
			if rel, e := filepath.Rel(root, candidate); e == nil && filepath.IsLocal(rel) {
				if st, e := os.Stat(candidate); e == nil && st.Mode().IsRegular() {
					p.Tool.Command = packageRoot + "/" + filepath.ToSlash(rel)
					break
				}
			}
		}
	}
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
		if e != nil || path == root {
			return e
		}
		rel, e := filepath.Rel(root, path)
		if e != nil {
			return e
		}
		name := filepath.ToSlash(rel)
		info, e := d.Info()
		if e != nil {
			return e
		}
		if info.Mode()&os.ModeSymlink != 0 || (!info.IsDir() && !info.Mode().IsRegular()) {
			return fmt.Errorf("dowiązanie lub plik specjalny: %s", name)
		}
		if info.IsDir() {
			return p.add(name+"/", 0)
		}
		return p.add(name, uint64(info.Size()))
	})
	return p, err
}

// Validate the two references that must point to a real file and directory.
// Bare commands and paths to external runtimes remain machine dependencies.
func (p toolPlan) checkReferences() error {
	// A directory can be implicit in a ZIP. Look up prefixes without
	// allocating a separate map entry for every ancestor of every file.
	names := append([]string(nil), p.Names...)
	sort.Strings(names)
	isDir := func(name string) bool {
		prefix := name + "/"
		i := sort.SearchStrings(names, prefix)
		return i < len(names) && strings.HasPrefix(names[i], prefix)
	}
	for _, name := range names {
		if !strings.HasSuffix(name, "/") && isDir(name) {
			return fmt.Errorf("plik i folder o tej samej nazwie: %s", name)
		}
	}
	check := func(s string, dir bool) error {
		if !strings.Contains(s, packageRoot) {
			return nil
		}
		if dir {
			s = strings.TrimSuffix(s, "/")
		}
		if dir && s == packageRoot {
			return nil
		}
		path, ok := strings.CutPrefix(s, packageRoot+"/")
		if ok && path != "" && !strings.HasSuffix(path, "/") {
			if dir && isDir(path) {
				return nil
			}
			if !dir {
				if i := sort.SearchStrings(names, path); i < len(names) && names[i] == path {
					return nil
				}
			}
		}
		return fmt.Errorf("brak programu lub folderu w paczce: %q", s)
	}
	if err := check(p.Tool.Command, false); err != nil {
		return err
	}
	return check(p.Tool.WorkDir, true)
}

// Use identical bytes for digesting and archiving. Keep just a fixed-size
// digest per file in the running hash so file boundaries are unambiguous.
func (p toolPlan) streamFiles(root string, z *zip.Writer) (string, error) {
	p.Digest = ""
	data, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	sum := sha256.New()
	sum.Write(data)
	var total int64
	for _, name := range p.Names {
		src := filepath.Join(root, filepath.FromSlash(name))
		info, e := os.Lstat(src)
		if e != nil {
			return "", e
		}
		if info.Mode()&os.ModeSymlink != 0 || info.IsDir() != strings.HasSuffix(name, "/") || (!info.IsDir() && !info.Mode().IsRegular()) {
			return "", fmt.Errorf("zmiana typu: %s", name)
		}
		fileHash := sha256.New()
		var dst io.Writer = fileHash
		if z != nil {
			h, e := zip.FileInfoHeader(info)
			if e != nil {
				return "", e
			}
			h.Name = "files/" + name
			if !info.IsDir() {
				h.Method = zip.Deflate
			}
			entry, e := z.CreateHeader(h)
			if e != nil {
				return "", e
			}
			dst = io.MultiWriter(entry, fileHash)
		}
		if info.IsDir() {
			continue
		}
		f, e := os.Open(src)
		if e != nil {
			return "", e
		}
		opened, e := f.Stat()
		if e != nil || !os.SameFile(info, opened) || !opened.Mode().IsRegular() {
			f.Close()
			return "", fmt.Errorf("zmiana pliku: %s", name)
		}
		n, e := io.Copy(dst, io.LimitReader(f, p.Size-total+1))
		f.Close()
		if e != nil {
			return "", e
		}
		total += n
		if total > p.Size || n != info.Size() {
			return "", fmt.Errorf("zmiana podczas odczytu: %s", name)
		}
		sum.Write([]byte{byte(info.Mode() & 0111)})
		sum.Write(fileHash.Sum(nil))
	}
	if total != p.Size {
		return "", fmt.Errorf("zmieniła się zawartość folderu")
	}
	return fmt.Sprintf("%x", sum.Sum(nil)), nil
}

func zipTool(w io.Writer, root string, p toolPlan) error {
	data, err := json.MarshalIndent(p.Tool, "", "  ")
	if err != nil {
		return err
	}
	if len(data) > packageJSON {
		return fmt.Errorf("tool.json > 1 MiB")
	}
	z := zip.NewWriter(w)
	out, err := z.Create("tool.json")
	if err != nil {
		return err
	}
	if _, err = out.Write(data); err != nil {
		return err
	}
	digest, err := p.streamFiles(root, z)
	if err != nil {
		return err
	}
	if digest != p.Digest {
		return fmt.Errorf("zawartość zmieniona – ponów podgląd")
	}
	return z.Close()
}

func readToolZIP(z *zip.Reader) (toolPlan, error) {
	p := toolPlan{Names: []string{}}
	var definition *zip.File
	for _, f := range z.File {
		if f.Flags&1 != 0 || (!f.Mode().IsRegular() && !f.Mode().IsDir()) || f.Mode().IsDir() != strings.HasSuffix(f.Name, "/") || (f.Mode().IsDir() && f.UncompressedSize64 != 0) {
			return p, fmt.Errorf("niedozwolony typ wpisu: %q", f.Name)
		}
		if f.Name == "tool.json" && definition == nil && f.UncompressedSize64 <= packageJSON {
			definition = f
			continue
		}
		if f.Name == "files/" {
			continue
		}
		if !strings.HasPrefix(f.Name, "files/") {
			return p, fmt.Errorf("oczekiwano tool.json i files/: %q", f.Name)
		}
		if err := p.add(strings.TrimPrefix(f.Name, "files/"), f.UncompressedSize64); err != nil {
			return p, err
		}
	}
	if definition == nil {
		return p, fmt.Errorf("brak tool.json")
	}
	rc, err := definition.Open()
	if err != nil {
		return p, err
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, packageJSON+1))
	if err != nil {
		return p, err
	}
	if err = json.Unmarshal(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), &p.Tool); err != nil {
		return p, err
	}
	if err = checkPackageTool(p.Tool); err != nil {
		return p, err
	}
	return p, p.checkReferences()
}

func extractToolZIP(z *zip.Reader, root string) error {
	for _, f := range z.File {
		if f.Name == "tool.json" || f.Name == "files/" {
			continue
		}
		name := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(f.Name, "files/")))
		if f.Mode().IsDir() {
			if err := os.MkdirAll(name, 0700); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
			return err
		}
		src, err := f.Open()
		if err != nil {
			return err
		}
		dst, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600|(f.Mode()&0100))
		if err != nil {
			src.Close()
			return err
		}
		n, err := io.Copy(dst, io.LimitReader(src, int64(f.UncompressedSize64)+1))
		src.Close()
		closeErr := dst.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		if n != int64(f.UncompressedSize64) {
			return fmt.Errorf("błędny rozmiar: %s", f.Name)
		}
	}
	return nil
}

func (a *App) installToolZIP(z *zip.Reader, name string) (Tool, error) {
	p, err := readToolZIP(z)
	if err != nil {
		return Tool{}, err
	}
	t := p.Tool
	t.Name = name
	if err = checkPackageTool(t); err != nil {
		return Tool{}, err
	}
	base := filepath.Join(a.dataDir, "tool-packages")
	if err = os.MkdirAll(base, 0700); err != nil {
		return Tool{}, err
	}
	root, err := os.MkdirTemp(base, "pkg-")
	if err != nil {
		return Tool{}, err
	}
	committed := false
	defer func() {
		if !committed {
			os.RemoveAll(root)
		}
	}()
	if err = extractToolZIP(z, root); err != nil {
		return Tool{}, err
	}
	mapPackagePaths(&t, packageRoot, root)
	cfg := a.cfg
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	for _, old := range cfg.Tools {
		if strings.EqualFold(old.Name, t.Name) {
			return Tool{}, fmt.Errorf("nazwa jest zajęta, wybierz inną")
		}
	}
	old := cfg.Tools
	cfg.Tools = append(cfg.Tools, t)
	if err = cfg.saveLocked(); err != nil {
		cfg.Tools = old
		return Tool{}, err
	}
	committed = true
	return t, nil
}

type packageAction struct {
	Action, Name, Root, Folder, Digest, Upload string
	Document                                   bool
	Definition                                 *Tool
}

func (a *App) exportPackage(q packageAction) (any, error) {
	if q.Action == "pick" {
		if !canPickFolder() {
			return nil, fmt.Errorf("wpisz pełną ścieżkę folderu")
		}
		path, err := pickFolder("Wybierz folder", q.Folder)
		return map[string]string{"folder": path}, err
	}
	var p toolPlan
	ext := ".zip"
	switch q.Action {
	case "json":
		if q.Definition == nil {
			return nil, fmt.Errorf("brak definicji")
		}
		if err := checkPackageTool(*q.Definition); err != nil {
			return nil, err
		}
		p.Tool = *q.Definition
		ext = ".json"
	case "scan", "export":
		cfg := a.cfg.Snapshot()
		var t Tool
		for _, v := range cfg.Tools {
			if v.Name == q.Name {
				t = v
				break
			}
		}
		var err error
		q.Root = strings.TrimSpace(q.Root)
		if q.Root != "" {
			q.Root = filepath.Clean(q.Root)
		}
		if q.Root != "" {
			// Paths in templates can refer to the managed tools directory.
			for _, token := range []string{"{tools}", "{models}"} {
				base := toolsRoot(cfg)
				if token == "{models}" {
					base = cfg.Dirs.Models
				}
				if base == "" {
					continue
				}
				if rel, e := filepath.Rel(base, q.Root); e == nil && filepath.IsLocal(rel) {
					v := token
					if rel != "." {
						v += "/" + filepath.ToSlash(rel)
					}
					mapPackagePaths(&t, v, packageRoot)
				}
			}
		}
		p, err = scanToolFolder(t, q.Root, cfg.path)
		if err != nil {
			return nil, err
		}
		if err = p.checkReferences(); err != nil {
			return nil, err
		}
		if q.Action == "scan" {
			p.Digest, err = p.streamFiles(q.Root, nil)
			return p, err
		}
		if len(q.Digest) != 64 {
			return nil, fmt.Errorf("ponów podgląd")
		}
		p.Digest = q.Digest
	default:
		return nil, fmt.Errorf("nieznana operacja")
	}
	if q.Document {
		if !isAndroid() {
			return nil, fmt.Errorf("tylko Android")
		}
		q.Folder = filepath.Join(a.dataDir, "tool-exports")
		if err := os.MkdirAll(q.Folder, 0700); err != nil {
			return nil, err
		}
		// Remove abandoned document-picker exports after a day.
		entries, _ := os.ReadDir(q.Folder)
		for _, e := range entries {
			if info, err := e.Info(); err == nil && info.Mode().IsRegular() && time.Since(info.ModTime()) > 24*time.Hour && (strings.HasSuffix(e.Name(), ".zip") || strings.HasSuffix(e.Name(), ".json")) {
				os.Remove(filepath.Join(q.Folder, e.Name()))
			}
		}
	}
	if !filepath.IsAbs(q.Folder) {
		return nil, fmt.Errorf("wybierz folder docelowy")
	}
	if q.Root != "" && ext == ".zip" {
		if rel, e := filepath.Rel(q.Root, q.Folder); e == nil && filepath.IsLocal(rel) {
			return nil, fmt.Errorf("zapisz ZIP poza pakowanym folderem")
		}
	}
	f, err := os.CreateTemp(q.Folder, "swarm-"+p.Tool.Name+"-*"+ext)
	if err != nil {
		return nil, err
	}
	if ext == ".zip" {
		err = zipTool(f, q.Root, p)
	} else {
		enc := json.NewEncoder(f)
		enc.SetIndent("", "  ")
		err = enc.Encode(p.Tool)
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		os.Remove(f.Name())
		return nil, err
	}
	return map[string]string{"path": f.Name(), "name": filepath.Base(f.Name())}, nil
}

func (a *App) importPackage(w http.ResponseWriter, r *http.Request) (any, error) {
	if r.ContentLength > packageUpload {
		return nil, fmt.Errorf("ZIP > 8 GiB + 32 MiB")
	}
	// Also sweep interrupted previews after an application restart.
	old, _ := os.ReadDir(a.dataDir)
	for _, e := range old {
		if packageUploadName.MatchString(e.Name()) {
			if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > 24*time.Hour {
				os.Remove(filepath.Join(a.dataDir, e.Name()))
			}
		}
	}
	f, err := os.CreateTemp(a.dataDir, ".tool-upload-*")
	if err != nil {
		return nil, err
	}
	keep := false
	defer func() {
		if !keep {
			os.Remove(f.Name())
		}
	}()
	defer f.Close()
	h := sha256.New()
	size, err := io.Copy(io.MultiWriter(f, h), http.MaxBytesReader(w, r.Body, packageUpload))
	if err != nil {
		return nil, err
	}
	digest := fmt.Sprintf("%x", h.Sum(nil))
	z, err := zip.NewReader(f, size)
	if err != nil {
		return nil, err
	}
	if len(z.File) > packageEntries+2 {
		return nil, fmt.Errorf("za dużo wpisów ZIP")
	}
	p, err := readToolZIP(z)
	if err != nil {
		return nil, err
	}
	p.Digest = digest
	p.Upload = filepath.Base(f.Name())
	keep = true
	path := f.Name()
	time.AfterFunc(30*time.Minute, func() { os.Remove(path) })
	return p, nil
}

// Confirm with a small JSON action so session signatures apply. The uploaded
// bytes remain private and the browser need not send a large ZIP twice.
var packageUploadName = regexp.MustCompile(`^\.tool-upload-[0-9]+$`)

func (a *App) finishToolUpload(q packageAction) (any, error) {
	if !packageUploadName.MatchString(q.Upload) {
		return nil, fmt.Errorf("nieprawidłowy identyfikator ZIP")
	}
	path := filepath.Join(a.dataDir, q.Upload)
	if q.Action == "cancel" {
		os.Remove(path)
		return true, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	h := sha256.New()
	size, err := io.Copy(h, io.LimitReader(f, packageUpload+1))
	if err != nil {
		return nil, err
	}
	if size > packageUpload || q.Digest != fmt.Sprintf("%x", h.Sum(nil)) {
		return nil, fmt.Errorf("plik zmieniony po podglądzie")
	}
	z, err := zip.NewReader(f, size)
	if err != nil {
		return nil, err
	}
	t, err := a.installToolZIP(z, q.Name)
	if err == nil {
		f.Close()
		os.Remove(path)
	}
	return t, err
}

func (a *App) handleToolPackage(w http.ResponseWriter, r *http.Request) {
	if !trustedLocal(r) || r.Header.Get("X-Swarm-Package") != "1" {
		httpErr(w, 403, "Otwórz panel lokalny na urządzeniu administratora")
		return
	}
	if r.Method != "POST" {
		httpErr(w, 405, "POST")
		return
	}
	var out any
	var err error
	switch r.Header.Get("Content-Type") {
	case "application/zip":
		out, err = a.importPackage(w, r)
	case "application/json":
		var q packageAction
		if err = readJSON(r, &q); err == nil {
			if q.Action == "install" || q.Action == "cancel" {
				out, err = a.finishToolUpload(q)
			} else {
				out, err = a.exportPackage(q)
			}
		}
	default:
		httpErr(w, 415, "ZIP / JSON")
		return
	}
	if err != nil {
		httpErr(w, 400, err.Error())
		return
	}
	writeJSON(w, 200, out)
}
