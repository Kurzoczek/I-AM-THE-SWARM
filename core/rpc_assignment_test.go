package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestHelperDisconnectDuringGeneration(t *testing.T) {
	st, rr := ramScenario(6 << 30)
	st.Settings.ModelCluster = ModelCluster{Enabled: true, Model: "large"}
	for _, r := range rr {
		r.LeaseAware = true
	}
	job := &Job{ID: "test-job", Kind: "chat", Model: "large", Status: "queued", Strict: true, Request: json.RawMessage("{\"messages\":[]}")}
	st.Jobs[job.ID] = job
	s := newScheduler(&Cluster{role: roleLeader, st: st})
	online := map[string]bool{"phone": true, "pc": true}
	alive := func(id string) bool { return online[id] }
	step := func(grace bool) {
		for _, a := range s.jobs(st, rr, alive, grace) {
			a(st)
		}
	}
	step(false)
	if len(job.RPC) != 2 || len(job.RPCNodes) != 2 || job.Lease == "" {
		t.Fatalf("%+v", job)
	}
	lease := job.Lease
	if busy := busyCounts(st, rr); busy["phone"] != 1 || busy["pc"] != 1 {
		t.Fatal(busy)
	}
	p := progressReq{Node: "phone", Job: job.ID, Lease: lease, Partial: "Pierwszy fragment"}
	if s.onProgress(p) != 200 {
		t.Fatal("valid progress rejected")
	}
	h := rr["phone"]
	h.LoadedModel = "large"
	h.RPCUse = job.RPC
	h.RPCSplit = job.Split
	rr["pc"].Accepting = false
	step(false)
	if job.Status != "running" {
		t.Fatal("temporary refusal is not a disconnect")
	}
	online["pc"] = false
	step(true)
	if job.Status != "running" {
		t.Fatal("ignored leader transition grace period")
	}
	step(false)
	if job.Status != "queued" || job.Node != "" || len(job.RPC)+len(job.Split)+len(job.RPCNodes) != 0 || job.Partial != p.Partial || job.Attempts != 1 || !strings.Contains(job.Note, "pc") {
		t.Fatal(job)
	}
	step(false)
	if job.Status != "paused" || job.Attempts != 1 {
		t.Fatalf("expected to wait safely %v", job)
	}
	// A different helper joins. The previous host and its stale RPC layout are still visible.
	backup := *rr["pc"]
	backup.Accepting = true
	backup.RPC = "backup:50052"
	backup.ID = "backup"
	rr["backup"] = &backup
	st.Nodes["backup"] = &NodeInfo{ID: "backup"}
	online["backup"] = true
	step(false)
	if job.Status != "running" || job.Lease == lease || !containsStr(job.RPC, backup.RPC) || containsStr(job.RPC, rr["pc"].RPC) {
		t.Fatal(job)
	}
	if s.onProgress(p) != 409 {
		t.Fatal("old progress accepted")
	}
	d := doneReq{Job: job.ID, Node: "phone", Lease: lease, Result: "obsolete"}
	if code, _ := s.onDone(d); code != 409 {
		t.Fatal("old result accepted")
	}
	body, err := chatRequestBody(job, "localhost")
	if err != nil || body["messages"].([]any)[0].(map[string]any)["content"] != p.Partial {
		t.Fatal(body, err)
	}
	d.Lease = job.Lease
	d.Result = p.Partial + " i dalsza część"
	if code, _ := s.onDone(d); code != 200 || job.Result != d.Result || job.Status != "done" {
		t.Fatal(job)
	}
}
func TestRPCDisconnectEdges(t *testing.T) {
	for _, tc := range []string{"lost-head", "changed-address", "warmup", "old-client", "missing-report", "retry-limit", "restored"} {
		t.Run(tc, func(t *testing.T) {
			st, rr := ramScenario(6 << 30)
			j := &Job{ID: "job", Node: "phone", Status: "running", Kind: "chat", Warmup: tc == "warmup", RPC: []string{rr["pc"].RPC}, RPCNodes: []string{"pc"}}
			st.Jobs[j.ID] = j
			if tc == "old-client" {
				j.RPCNodes = nil
			}
			if tc == "retry-limit" {
				j.Attempts = maxJobAttempts
			}
			if tc == "changed-address" {
				rr["pc"].RPC = "other"
			}
			if tc == "missing-report" {
				delete(rr, "pc")
			}
			alive := func(id string) bool {
				if tc == "lost-head" {
					return id != "phone"
				}
				return id == "phone" || tc == "changed-address"
			}
			s := newScheduler(nil)
			action := s.checkLease(st, j, alive, false, time.Now(), rr)
			if action == nil {
				t.Fatal("no recovery")
			}
			action(st)
			if tc == "warmup" || tc == "retry-limit" {
				if j.Status != "failed" {
					t.Fatal(j)
				}
				return
			}
			if j.Status != "queued" {
				t.Fatal(j)
			}
			if tc == "restored" {
				st.Settings.ModelCluster = ModelCluster{Enabled: true, Model: "large"}
				j.Model = "large"
				for _, a := range s.jobs(st, rr, func(string) bool { return true }, false) {
					a(st)
				}
				if j.Status != "running" || len(j.RPC) != 2 {
					t.Fatal(j)
				}
			}
		})
	}
}

// Exercise the coordinator through its HTTP handlers. One client stops
// sending reports while the model owner still streams partial progress.
func TestHelperHeartbeatOverHTTP(t *testing.T) {
	st, rr := ramScenario(5027784896)
	st.Settings.ModelCluster = ModelCluster{Enabled: true, Model: "large"}
	st.Voters = []string{"phone"}
	rr["phone"].LeaseAware = true
	j := &Job{ID: "stream", Kind: "chat", Model: "large", Strict: true, Status: "queued"}
	st.Jobs[j.ID] = j
	cl := &Cluster{role: roleLeader, st: st, self: *st.Nodes["phone"], reports: map[string]*Report{}, becameLeaderAt: time.Now().Add(-15 * time.Second)}
	s := newScheduler(cl)
	app := &App{cl: cl, sch: s}
	mux := http.NewServeMux()
	mux.HandleFunc("/report", app.handleReport)
	mux.HandleFunc("/progress", app.handleProgress)
	mux.HandleFunc("/done", app.handleDone)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	post := func(path string, data any, want int) {
		b, err := json.Marshal(data)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := srv.Client().Post(srv.URL+path, "application/json", bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatal(path, resp.StatusCode)
		}
	}
	tick := func() { s.lastVoters = time.Now(); s.tick() }
	post("/report", rr["pc"], 200)
	post("/report", rr["phone"], 200)
	tick()
	if len(j.RPC) != 2 || j.Lease == "" {
		t.Fatal(j)
	}
	old := j.Lease
	p := progressReq{Node: j.Node, Lease: old, Job: j.ID, Partial: "Test"}
	post("/progress", p, 200)
	tick()
	if j.Status != "running" {
		t.Fatal("healthy split interrupted")
	}
	if os.Getenv("SWARM_TEST_REAL_TIMEOUT") == "1" {
		for i := 0; i < 8; i++ {
			time.Sleep(time.Second)
			post("/report", rr["phone"], 200)
			post("/progress", p, 200)
			tick()
			if j.Status != "running" {
				t.Logf("helper loss detected after %d s", i+1)
				break
			}
		}
	} else {
		cl.mu.Lock()
		cl.reports["pc"].ReceivedAt = time.Now().Add(-8 * time.Second)
		cl.mu.Unlock()
		tick()
	}
	if j.Status != "queued" || j.Attempts != 1 || j.Partial != "Test" {
		t.Fatal(j)
	}
	tick()
	if j.Status != "running" || j.Node != "phone" || !slices.Equal(j.RPC, []string{rr["phone"].RPC}) || j.Lease == old {
		t.Fatal(j)
	}
	post("/progress", p, 409)
	d := doneReq{Job: j.ID, Node: "phone", Lease: old, Result: "obsolete"}
	post("/done", d, 409)
	d.Lease = j.Lease
	d.Result = "Test OK"
	post("/done", d, 200)
	if j.Status != "done" || j.Result != "Test OK" {
		t.Fatal(j)
	}
}
