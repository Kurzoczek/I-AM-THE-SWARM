package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func TestToolPackageRoundTrip(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "Mój program")
	input := filepath.Join(src, "data", "tekst.txt")
	if err := os.MkdirAll(filepath.Dir(input), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(input, []byte("SWARM-OK"), 0600); err != nil {
		t.Fatal(err)
	}
	script, body, bin, prefix := "run.sh", "cat data/tekst.txt\n", "sh", []string{}
	if runtime.GOOS == "windows" {
		script, body, bin, prefix = "run.cmd", "@type data\\tekst.txt\r\n", "cmd.exe", []string{"/d", "/c", "call"}
	}
	path := filepath.Join(src, script)
	if err := os.WriteFile(path, []byte(body), 0700); err != nil {
		t.Fatal(err)
	}
	tool := Tool{Name: "example", Command: bin, Args: append(prefix, path), WorkDir: src, Params: []ToolParam{{Name: "in", Default: input}}, Note: "żółć", Resumable: true}
	cfg := &Config{mu: &sync.Mutex{}, path: filepath.Join(base, "config.json"), Tools: []Tool{tool}}
	a := &App{cfg: cfg, dataDir: base}
	q := packageAction{Action: "scan", Root: src, Name: tool.Name, Folder: base}
	preview, err := a.exportPackage(q)
	if err != nil {
		t.Fatal(err)
	}
	p := preview.(toolPlan)
	if p.Tool.WorkDir != packageRoot || len(p.Names) != 3 || p.Tool.Params[0].Default != "{package}/data/tekst.txt" {
		t.Fatalf("%+v", p)
	}
	q.Action = "export"
	if _, err = a.exportPackage(q); err == nil {
		t.Fatal("missing confirmation")
	}
	q.Digest = p.Digest
	result, err := a.exportPackage(q)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(result.(map[string]string)["path"])
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(src, src+"-old"); err != nil {
		t.Fatal(err)
	}
	var ticket string
	post := func(digest, name string) (any, error) {
		if digest != "" {
			return a.finishToolUpload(packageAction{Action: "install", Upload: ticket, Name: name, Digest: digest})
		}
		r := httptest.NewRequest("POST", "/api/tool-package", bytes.NewReader(raw))
		return a.importPackage(httptest.NewRecorder(), r)
	}
	check, err := post("", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Tools) != 1 {
		t.Fatal("preview installed tool")
	}
	hash := check.(toolPlan).Digest
	ticket = check.(toolPlan).Upload
	if _, err = post("invalid", "copy"); err == nil {
		t.Fatal("changed package accepted")
	}
	if _, err = post(hash, "EXAMPLE"); err == nil {
		t.Fatal("overwritten tool")
	}
	pub, err := post(hash, "copy")
	if err != nil {
		t.Fatal(err)
	}
	restored := pub.(Tool)
	if len(cfg.Tools) != 2 || restored.Note != tool.Note || !restored.Resumable || restored.WorkDir == src {
		t.Fatal(restored)
	}
	data, err := os.ReadFile(restored.Params[0].Default)
	if err != nil || string(data) != "SWARM-OK" {
		t.Fatal(err)
	}
	persisted, err := os.ReadFile(cfg.path)
	var saved Config
	if err != nil || json.Unmarshal(persisted, &saved) != nil || len(saved.Tools) != 2 {
		t.Fatal("tool not persisted")
	}
	// Only the known test fixture is run here. The installer must never run it.
	cmd := exec.Command(restored.Command, restored.Args...)
	cmd.Dir = restored.WorkDir
	out, err := cmd.CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "SWARM-OK" {
		t.Fatalf("%s: %v", out, err)
	}
	if _, e := os.Stat(filepath.Join(base, ticket)); !os.IsNotExist(e) {
		t.Fatal("temporary file not removed")
	}
	check, err = post("", "")
	if err != nil {
		t.Fatal(err)
	}
	ticket = check.(toolPlan).Upload
	cfg.path = filepath.Join(base, "missing", "config.json")
	if _, err = post(hash, "fail"); err == nil || len(cfg.Tools) != 2 {
		t.Fatal("failed save left a tool")
	}
	if _, e := a.finishToolUpload(packageAction{Action: "cancel", Upload: ticket}); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(filepath.Join(base, ticket)); !os.IsNotExist(e) {
		t.Fatal("cancel failed")
	}
	dirs, _ := os.ReadDir(filepath.Join(base, "tool-packages"))
	if len(dirs) != 1 {
		t.Fatal("leftover extraction folders", len(dirs))
	}
}

func TestToolPackageBadArchive(t *testing.T) {
	for _, name := range []string{"files/../escape", "files//etc/test", "files/C:/test", "files/bad\\name", "files/NUL.txt", "files/dup", "files/shortcut", "tool.json", "files/trailing. ", "files/a:stream"} {
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		meta, _ := z.Create("tool.json")
		meta.Write([]byte(`{"name":"sample","command":"python"}`))
		z.Create("files/DUP")
		h := &zip.FileHeader{Name: name}
		if name == "files/shortcut" {
			h.SetMode(os.ModeSymlink | 0777)
		}
		z.CreateHeader(h)
		z.Close()
		r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		if err == nil {
			if _, e := readToolZIP(r); e == nil {
				t.Errorf("accepted %q", name)
			}
		}
	}
	var plan toolPlan
	if plan.add("big", packageBytes+1) == nil {
		t.Fatal("size limit")
	}
	a := &App{}
	r := httptest.NewRequest("POST", "http://127.0.0.1/api/tool-package", nil)
	r.Header.Set("X-Swarm-Package", "1")
	w := httptest.NewRecorder()
	a.handleToolPackage(w, r)
	if w.Code != 403 {
		t.Fatalf("remote access %d", w.Code)
	}
}

func TestToolPackageCorruptAndJSON(t *testing.T) {
	base := t.TempDir()
	cfg := &Config{mu: &sync.Mutex{}, path: filepath.Join(base, "config.json")}
	a := &App{cfg: cfg, dataDir: base}
	tool := Tool{Name: "script", Command: "python", Args: []string{"run.py"}}
	res, err := a.exportPackage(packageAction{Action: "json", Folder: base, Definition: &tool})
	if err != nil {
		t.Fatal(err)
	}
	meta, err := os.ReadFile(res.(map[string]string)["path"])
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	w, _ := z.Create("tool.json")
	w.Write(meta)
	entry, _ := z.CreateHeader(&zip.FileHeader{Name: "files/run.py", Method: zip.Store})
	entry.Write([]byte("unique test payload"))
	z.Close()
	b := buf.Bytes()
	i := bytes.Index(b, []byte("unique test payload"))
	if i < 0 {
		t.Fatal("missing payload")
	}
	b[i] ^= 1
	r, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = a.installToolZIP(r, "script"); err == nil || len(cfg.Tools) != 0 {
		t.Fatal("corrupt payload accepted")
	}
	if files, _ := os.ReadDir(filepath.Join(base, "tool-packages")); len(files) != 0 {
		t.Fatal("incomplete extraction")
	}
}

func TestToolPackagePreviewContent(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "program")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "run.py")
	if err := os.WriteFile(path, []byte("print(1)"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := &Config{mu: &sync.Mutex{}, path: filepath.Join(base, "config.json"), Tools: []Tool{{Name: "demo", Command: "python", Args: []string{path}}}}
	a := &App{cfg: cfg, dataDir: base}
	q := packageAction{Action: "scan", Root: root, Name: "demo", Folder: base}
	preview, err := a.exportPackage(q)
	if err != nil {
		t.Fatal(err)
	}
	plan := preview.(toolPlan)
	q.Action = "export"
	q.Digest = plan.Digest
	if err = os.WriteFile(path, []byte("print(2)"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = a.exportPackage(q); err == nil {
		t.Error("accepted a different script of identical size")
	}
	if matches, _ := filepath.Glob(filepath.Join(base, "*.zip")); len(matches) != 0 {
		t.Error("stale archive left behind")
	}
}

func TestToolPackageReferences(t *testing.T) {
	for _, tc := range []struct {
		cmd, work string
		valid     bool
	}{
		{"{package}/bin/app", "{package}/bin", true},
		{"python", "{package}", true},
		{"python", "{package}/bin/", true},
		{"{package}/bin/app/", "{package}", false},
		{"{package}/missing", "{package}", false},
		{"{package}/bin", "{package}", false},
		{"{package}/bin/app", "{package}/missing", false},
		{"{package}/../outside", "{package}", false},
		{"{package}/bin/app", "{package}/../outside", false},
	} {
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		meta, _ := z.Create("tool.json")
		if err := json.NewEncoder(meta).Encode(Tool{Name: "sample", Command: tc.cmd, WorkDir: tc.work}); err != nil {
			t.Fatal(err)
		}
		z.Create("files/bin/app")
		z.Close()
		r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		if err != nil {
			t.Fatal(err)
		}
		if _, err = readToolZIP(r); (err == nil) != tc.valid {
			t.Errorf("%+v: %v", tc, err)
		}
	}
}
