package main

import "testing"

func TestMigrateConfig(t *testing.T) {
	c := &Config{} // schema 0 (older format)
	if !migrateConfig(c) || c.Schema != configSchema {
		t.Fatalf("0 -> current: changed=%v schema=%d", migrateConfig(c), c.Schema)
	}
	if migrateConfig(c) { // idempotent
		t.Fatal("second run should change nothing")
	}
	// data from a newer version is left as-is, not downgraded
	c2 := &Config{Schema: configSchema + 5}
	if migrateConfig(c2) || c2.Schema != configSchema+5 {
		t.Fatalf("newer schema must be preserved: %d", c2.Schema)
	}
}

func TestMigrateState(t *testing.T) {
	s := &State{}
	migrateState(s)
	if s.Schema != stateSchema {
		t.Fatalf("state schema -> %d, want %d", s.Schema, stateSchema)
	}
	s2 := &State{Schema: stateSchema + 3}
	migrateState(s2)
	if s2.Schema != stateSchema+3 {
		t.Fatal("newer state schema must be preserved")
	}
}
