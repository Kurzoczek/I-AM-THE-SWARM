package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// A compromised or abusive non-admin account must not be able to flood the swarm with an
// unbounded number of queued jobs. handleCreateJob caps jobs "in flight" per account
// (maxUserPendingJobs); admins are exempt. Pins that gate so it can't silently regress.
func TestPerUserJobCap(t *testing.T) {
	dir := t.TempDir()
	cfg, err := loadConfig(dir)
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	cfg.Update(func(c *Config) { c.ClusterKey = "swarm-test-key" })
	self := NodeInfo{ID: "n1", Name: "n1", HTTP: "127.0.0.1:0"}
	app := &App{cfg: cfg, dataDir: dir, self: self}
	app.cl = newCluster(cfg, dir, self)
	app.cl.role = roleLeader // single-node leader so Apply/WaitCommit succeed in-test

	// Seed the cap's worth of in-flight jobs already owned by alice.
	if _, err = app.cl.Apply(func(s *State) {
		for i := 0; i < maxUserPendingJobs; i++ {
			id := newID()
			s.Jobs[id] = &Job{ID: id, Kind: "tool", Tool: "x", Status: "queued", By: "alice"}
		}
	}); err != nil {
		t.Fatalf("seed: %v", err)
	}

	mk := func(user, role string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/jobs", strings.NewReader(`{"kind":"tool","tool":"x"}`))
		r.Header.Set("X-Swarm-Key", "swarm-test-key") // proxied in the swarm's name
		if user != "" {
			r.Header.Set("X-Swarm-User", user)
			r.Header.Set("X-Swarm-Role", role)
		}
		w := httptest.NewRecorder()
		app.handleCreateJob(w, r)
		return w
	}

	// alice is already at the cap → rejected (429).
	if w := mk("alice", "user"); w.Code != 429 {
		t.Fatalf("alice over cap: got %d, want 429", w.Code)
	}
	// A different user is unaffected by alice's count.
	if w := mk("bob", "user"); w.Code != 200 {
		t.Fatalf("bob under own cap: got %d, want 200", w.Code)
	}
	// Admin (bare cluster key, no on-behalf user) is exempt even past the cap.
	if w := mk("", ""); w.Code != 200 {
		t.Fatalf("admin exempt: got %d, want 200", w.Code)
	}
}
