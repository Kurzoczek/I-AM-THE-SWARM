package main

import (
	"net/http/httptest"
	"testing"
)

// Pins the authentication building blocks so a future change can't silently weaken them. The
// composed paths (session, cluster key, API key, open-LAN, this-device) are exercised end to end by
// the failure simulation (scripts/symulacja-awarii) and the security e2e checks.

func TestKeyFromRequestPrecedence(t *testing.T) {
	r := httptest.NewRequest("GET", "/x?key=qk", nil)
	if keyFromRequest(r) != "qk" {
		t.Fatal("query key")
	}
	r.Header.Set("X-Swarm-Key", "hk")
	if keyFromRequest(r) != "hk" {
		t.Fatal("header beats query")
	}
	r.Header.Set("Authorization", "Bearer bk")
	if keyFromRequest(r) != "bk" {
		t.Fatal("bearer wins")
	}
}

func TestKeyOK(t *testing.T) {
	r := httptest.NewRequest("GET", "/x", nil)
	r.Header.Set("Authorization", "Bearer swarm-abc")
	if !keyOK(r, "swarm-abc") {
		t.Fatal("matching key should pass")
	}
	if keyOK(r, "swarm-xyz") || keyOK(r, "") {
		t.Fatal("wrong or empty key must fail")
	}
}

func TestRoleLevelRoundTrip(t *testing.T) {
	for role, lvl := range roleLevel {
		if levelRole(lvl) != role {
			t.Errorf("%s <-> %d round-trip", role, lvl)
		}
	}
	// ordering invariant the whole model relies on
	if !(lvlViewer < lvlUser && lvlUser < lvlOperator && lvlOperator < lvlAdmin) {
		t.Fatal("role levels out of order")
	}
	if levelRole(lvlNone) != "" {
		t.Fatal("lvlNone has no role")
	}
}

func TestTokenHashStable(t *testing.T) {
	if tokenHash("sess-abc") != tokenHash("sess-abc") || tokenHash("sess-abc") == tokenHash("sess-abd") {
		t.Fatal("token hash must be stable and distinct")
	}
}
