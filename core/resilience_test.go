package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Regression tests for errors found by the failure simulation (scripts/symulacja-awarii).

func TestStreamChatCutOffIsError(t *testing.T) {
	cases := map[string]string{
		"engine crashed mid-answer": "data: {\"choices\":[{\"delta\":{\"content\":\"Ala \"}}]}\n\n",
		"garbage only":              "data: {not json\n\n\x00\xff\n\ndata: [DONE]\n\n",
	}
	for name, body := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
		_, err := streamChat(context.Background(), srv.URL, "", map[string]any{}, func(string) {}, nil, nil)
		srv.Close()
		if err == nil {
			t.Errorf("%s: accepted as a finished answer", name)
		}
	}
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n") // empty but complete, no [DONE]
	}))
	defer ok.Close()
	if _, err := streamChat(context.Background(), ok.URL, "", map[string]any{}, func(string) {}, nil, nil); err != nil {
		t.Errorf("complete empty answer: %v", err)
	}
}

func TestLimitsClamped(t *testing.T) {
	l := Limits{Mode: "manual", MaxRAMPercent: 500, MaxThreads: -5, Slots: -1, MinBattery: 300, MaxTempC: -10}
	l.normalize()
	if l.MaxRAMPercent != 100 || l.MaxThreads != 0 || l.Slots != 0 || l.MinBattery != 100 || l.MaxTempC != 0 {
		t.Fatalf("%+v", l)
	}
	l = Limits{Mode: "turbo"}
	l.normalize()
	if l.Mode != "auto" {
		t.Fatal("unknown mode kept")
	}
}

func TestConfigRecoversFromDamage(t *testing.T) {
	dir := t.TempDir()
	c, err := loadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	c.Update(func(c *Config) { c.ClusterKey, c.SetupDone, c.Name = "swarm-k", true, "Telefon" })
	p := filepath.Join(dir, "config.json")
	os.WriteFile(p, []byte(`{"name": "Telefon", "clusterKey": `), 0o600)
	c2, err := loadConfig(dir)
	if err != nil {
		t.Fatalf("damaged config stopped the app: %v", err)
	}
	if c2.ClusterKey != "swarm-k" || !c2.SetupDone || c2.Name != "Telefon" {
		t.Fatalf("not restored from the backup: %+v", c2.Snapshot().Name)
	}
	m, _ := filepath.Glob(filepath.Join(dir, "config.json.uszkodzony-*"))
	if len(m) != 1 {
		t.Fatal("damaged file not kept")
	}
	// no backup either – defaults, still starts
	os.Remove(p + ".bak")
	os.WriteFile(p, []byte("garbage"), 0o600)
	if c3, err := loadConfig(dir); err != nil || c3.SetupDone {
		t.Fatalf("defaults expected: %v", err)
	}
	if b, _ := os.ReadFile(p); strings.Contains(string(b), "garbage") {
		t.Fatal("damaged file left in place")
	}
}
