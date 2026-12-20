package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCoordinatorPatchRace(t *testing.T) {
	st := newState("test")
	a := &App{cl: &Cluster{st: st, role: roleLeader}}
	version := settingsVersion(st)
	run := func(key string, remote bool) int {
		data, _ := json.Marshal(map[string]any{"version": version, "changes": map[string]any{key: true}})
		req := httptest.NewRequest("PATCH", "/api/settings", bytes.NewReader(data))
		if !remote {
			req.RemoteAddr = "127.0.0.1:8000"
		}
		w := httptest.NewRecorder()
		a.handleSettings(w, req)
		return w.Code
	}
	if run("apiOpenLan", true) != 403 {
		t.Fatal("remote write accepted")
	}
	a.cl.role = roleFollower
	if run("apiOpenLan", false) != 403 {
		t.Fatal("follower accepted write")
	}
	a.cl.role = roleLeader
	codes := make(chan int, 12)
	for i := 0; i < 12; i++ {
		go func() { codes <- run("apiOpenLan", false) }()
	}
	counts := map[int]int{}
	for i := 0; i < 12; i++ {
		counts[<-codes]++
	}
	if counts[200] != 1 || counts[409] != 11 || !st.Settings.APIOpenLAN || st.Version != 1 {
		t.Fatal(counts, st.Version)
	}
}
func TestPartialDevicePreservesFoldersAndWWW(t *testing.T) {
	var c Config
	c.Dirs = Dirs{Models: "new", PreviousModels: "old", DefaultModelScanDir: "scan", DefaultModels: "default"}
	c.Web.Enabled = true
	c.Web.Root = "folder"
	c.Limits.Mode = "auto"
	c.Limits.MaxThreads = 4
	c.Llama.ShareRAM = true
	q, err := mergeFields(c, configPatch{Changes: map[string]json.RawMessage{"limits": []byte(`{"maxThreads":2}`)}})
	if err != nil {
		t.Fatal(err)
	}
	out := c
	applyConfigUpdate(&out, &q)
	if out.Dirs != c.Dirs || out.Web.Root != "folder" || !out.Web.Enabled || !out.Llama.ShareRAM || out.Limits.MaxThreads != 2 {
		t.Fatal("lost unrelated fields")
	}
}
func TestPatchAuditAndMode(t *testing.T) {
	old := newState("test").Settings
	old.Compute = ComputePolicy{Mode: "manual", Percent: map[string]int{"a": 100}}
	next, err := mergeFields(old, configPatch{Changes: map[string]json.RawMessage{"compute": []byte(`{"mode":"auto"}`), "hfToken": []byte(`"private-token"`)}})
	if err != nil || next.Compute.Percent["a"] != 100 {
		t.Fatal(err, next.Compute)
	}
	next.APIKeys = []APIKey{{Key: "private-key"}}
	summary := changeSummary(old, next)
	if strings.Contains(summary, "private") || !strings.Contains(summary, "manual") || !strings.Contains(summary, "auto") {
		t.Fatal(summary)
	}
}
func TestForceOnlyIgnoresFreeRAM(t *testing.T) {
	st, rr := ramScenario(4 << 30)
	alive := func(string) bool { return true }
	for _, r := range rr {
		r.Metrics.RAMAvail = 100 << 20
	}
	plan := func(force bool) ClusterPlan { return previewCluster(st, rr, alive, "large", "phone", nil, force) }
	if plan(false).OK || !plan(true).OK {
		t.Fatal(plan(true).Reason)
	}
	for _, r := range rr {
		r.RPCShareLimit = 128
	}
	if plan(true).OK {
		t.Fatal("ignored device limits")
	}
	st.Settings.AllowSharding = false
	if plan(true).OK {
		t.Fatal("ignored switch")
	}
}
func TestHeartbeatDuringBlockedScan(t *testing.T) {
	a := &Agent{cfg: &Config{SetupDone: true, mu: &sync.Mutex{}}, self: NodeInfo{ID: "client"}}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ready := make(chan struct{})
	defer close(ready)
	got := make(chan *Report, 8)
	go a.pulse(ctx, func() time.Duration { return 10 * time.Millisecond }, func() *Report { <-ready; return &Report{} }, func(r *Report) {
		select {
		case got <- r:
		case <-ctx.Done():
		}
	})
	for i := 0; i < 3; i++ {
		select {
		case r := <-got:
			if r.ID != "client" || r.Accepting {
				t.Fatal("invalid busy report")
			}
		case <-ctx.Done():
			t.Fatal("heartbeat stalled")
		}
	}
}
