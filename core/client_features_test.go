package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestForgetOfflineClient(t *testing.T) {
	st := newState("test")
	st.Nodes["pc"] = &NodeInfo{ID: "pc"}
	st.Nodes["phone"] = &NodeInfo{ID: "phone", Name: "Motorola"}
	st.Voters = []string{"pc", "phone"}
	st.Settings.Compute = ComputePolicy{Mode: "manual", Percent: map[string]int{"pc": 70, "phone": 30}}
	st.Settings.UpdateSilent = map[string]bool{"phone": true}
	st.Settings.ModelCluster.Workers = []string{"phone"}
	old := st.clone()
	app := &App{self: *st.Nodes["pc"], cl: &Cluster{role: roleLeader, st: st, self: *st.Nodes["pc"], reports: map[string]*Report{"phone": {ID: "phone"}}}}
	remove := func(id string) int {
		w := httptest.NewRecorder()
		app.handleNodeAction2(w, httptest.NewRequest("DELETE", "/api/nodes/"+id, nil))
		return w.Code
	}
	if remove("pc") != 400 || remove("phone") != 200 || remove("phone") != 404 {
		t.Fatal("unexpected response")
	}
	st.mergeFrom(old)
	if st.Nodes["phone"] != nil || st.isVoter("phone") || app.cl.reports["phone"] != nil || st.Settings.UpdateSilent["phone"] || len(st.Settings.ModelCluster.Workers) > 0 || st.Settings.Compute.Mode != "auto" || st.Nodes["pc"] == nil {
		t.Fatal("removed client survived or returned")
	}
}

func TestInteractiveCPULimitsAndStop(t *testing.T) {
	app := &App{cfg: &Config{mu: &sync.Mutex{}}, ag: &Agent{}}
	run := func(body string) int {
		w := httptest.NewRecorder()
		app.handleCPUTest(w, httptest.NewRequest("POST", "/", strings.NewReader(body)))
		return w.Code
	}
	if run(`{"threads":0,"load":10,"seconds":1}`) != 400 || run(`{"threads":1,"load":101,"seconds":1}`) != 400 || run(`{"threads":1,"load":50,"seconds":31}`) != 400 {
		t.Fatal("accepted invalid load")
	}
	good := `{"threads":1,"load":10,"seconds":1}`
	app.testingCPU.Store(true)
	if run(good) != 409 {
		t.Fatal("concurrent test allowed")
	}
	app.testingCPU.Store(false)
	app.ag.lastM.Thermal = 3
	if run(good) != 409 {
		t.Fatal("thermal guard failed")
	}
	app.ag.lastM.Thermal = 0
	if run(good) != 200 || app.cfg.Bench != nil {
		t.Fatal("test failed or changed calibration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	start := time.Now()
	measureCPU(ctx, 1, 10, 5*time.Second)
	if time.Since(start) > 2*time.Second {
		t.Fatal("did not stop")
	}
}

func TestFileLogRetriesAndMemoryDownload(t *testing.T) {
	old := appLog
	l := &fileLog{}
	appLog = l
	defer func() {
		appLog = old
		if l.f != nil {
			l.f.Close()
		}
	}()
	dir := t.TempDir()
	block := filepath.Join(dir, logDirName)
	if err := os.WriteFile(block, []byte("blocked"), 0600); err != nil {
		t.Fatal(err)
	}
	openFileLog(dir)
	if l.status() == "" {
		t.Fatal("hidden failure")
	}
	app := &App{cfg: &Config{mu: &sync.Mutex{}, Name: "test"}, started: time.Now()}
	request := func(method, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		app.handleLogs(w, httptest.NewRequest(method, path, strings.NewReader(`{"action":"checkpoint"}`)))
		return w
	}
	request("POST", "/")
	if !strings.Contains(request("GET", "/?source=app&download=1").Body.String(), "CPU:") {
		t.Fatal("memory export failed")
	}
	if err := os.Remove(block); err != nil {
		t.Fatal(err)
	}
	request("POST", "/")
	if l.status() != "" || !strings.Contains(request("GET", "/?download=1").Body.String(), "CPU:") {
		t.Fatal("disk retry failed", l.status())
	}
	l.size = logMaxSize
	l.write("rotate")
	l.write("after")
	if lines := readLogTail(l.files(), 2, ""); len(lines) != 2 || !strings.Contains(lines[0], "rotate") || !strings.Contains(lines[1], "after") {
		t.Fatal(lines)
	}
}

func TestDiskModelsRegisterImportAndCancel(t *testing.T) {
	src := t.TempDir()
	dir := t.TempDir()
	cfg := &Config{mu: &sync.Mutex{}, path: filepath.Join(t.TempDir(), "config.json"), SetupDone: true}
	cfg.Dirs.Models = dir
	cfg.Llama.ServerPath = os.Args[0]
	app := &App{cfg: cfg, ag: &Agent{cfg: cfg, be: newBackend(cfg)}}
	req := func(method, body string, local bool, want int) string {
		t.Helper()
		r := httptest.NewRequest(method, "/api/local/model-library", strings.NewReader(body))
		r.Header.Set("X-Swarm-Role", "admin")
		if local {
			r.RemoteAddr = "127.0.0.1:8000"
		}
		w := httptest.NewRecorder()
		app.handleModelLibrary(w, r)
		if w.Code != want {
			t.Fatalf("%d wanted %d: %s", w.Code, want, w.Body.String())
		}
		return w.Body.String()
	}
	req("GET", "", false, 403)
	req("POST", `{"action":"link","id":"unknown"}`, true, 409)
	put := func(path string, data []byte) {
		t.Helper()
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	header := append([]byte("GGUF\x03"), make([]byte, 27)...)
	one := filepath.Join(src, "Demo-00001-of-00002.gguf")
	two := filepath.Join(src, "Demo-00002-of-00002.gguf")
	put(one, header)
	put(filepath.Join(src, "invalid.gguf"), []byte("test"))
	put(filepath.Join(src, "notes.txt"), []byte("ignored"))
	scan := func() []diskModel {
		b, _ := json.Marshal(map[string]string{"action": "scan", "path": src})
		var got struct{ Items []diskModel }
		if err := json.Unmarshal([]byte(req("POST", string(b), true, 200)), &got); err != nil {
			t.Fatal(err)
		}
		return got.Items
	}
	if len(scan()) != 0 {
		t.Fatal("incomplete or invalid model indexed")
	}
	put(two, header)
	models := scan()
	if len(models) != 1 || models[0].Name != "Demo" || models[0].Size != 64 {
		t.Fatal(models)
	}
	m := models[0]
	op := func(action string, code int) {
		req("POST", fmt.Sprintf(`{"action":"%s","id":"%s"}`, action, m.ID), true, code)
	}
	op("link", 200)
	op("link", 409)
	var saved Config
	data, err := os.ReadFile(cfg.path)
	if err != nil || json.Unmarshal(data, &saved) != nil || len(saved.LinkedModels) != 1 {
		t.Fatal("not persisted")
	}
	if found, ok := app.ag.be.find("Demo"); !ok || found.path != m.Path {
		t.Fatal("engine cannot see link")
	}
	if len(scanModelFiles(dir)) != 0 {
		t.Fatal("link exposed to sync")
	}
	unlink, _ := json.Marshal(map[string]string{"action": "unlink", "path": m.Path})
	req("POST", string(unlink), true, 200)
	if _, err := os.Stat(one); err != nil || len(cfg.LinkedModels) != 0 {
		t.Fatal("unlink touched original")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if app.library.found[m.ID].importInto(ctx, dir) == nil {
		t.Fatal("ignored cancellation")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatal("partial files left")
	}
	op("link", 200)
	op("import", 200)
	op("import", 409)
	if len(cfg.LinkedModels) != 0 || len(scanModelFiles(dir)) != 1 {
		t.Fatal("import not registered")
	}
	if found, ok := app.ag.be.find("Demo"); !ok || !insideModelTree(dir, found.path) {
		t.Fatal("engine did not switch to imported file")
	}
	if data, err := os.ReadFile(two); err != nil || string(data) != string(header) {
		t.Fatal("original changed")
	}
	put(filepath.Join(src, "example.onnx"), []byte("onnx"))
	for _, m = range scan() {
		if m.Name == "example.onnx" {
			op("import", 200)
			op("import", 409)
		}
	}
	if len(scanModelFiles(dir)) != 2 {
		t.Fatal("tool model missing")
	}
}

func TestImportedModelChecksum(t *testing.T) {
	path := filepath.Join(t.TempDir(), "copy.part")
	original := []byte("0123456789")
	want := sha256.Sum256(original)
	put := func(b []byte) {
		t.Helper()
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	put(original)
	if err := checkImportedPart(context.Background(), path, int64(len(original)), want[:]); err != nil {
		t.Fatal(err)
	}
	put([]byte("0123456788"))
	if err := checkImportedPart(context.Background(), path, int64(len(original)), want[:]); err == nil || !strings.Contains(err.Error(), "SHA256") {
		t.Fatalf("same-length corruption accepted: %v", err)
	}
	put(original[:5])
	if err := checkImportedPart(context.Background(), path, int64(len(original)), want[:]); err == nil {
		t.Fatal("truncated file accepted")
	}
	put(original)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := checkImportedPart(ctx, path, int64(len(original)), want[:]); err != context.Canceled {
		t.Fatalf("cancellation ignored: %v", err)
	}
}
