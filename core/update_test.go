package main

import (
	"strings"
	"testing"
)

func TestCmpVersion(t *testing.T) {
	cases := map[string]int{"v0.5.0-beta.11": -1, "v0.5.1-beta.12": 0, "v0.5.1-beta.13": 1, "v0.5.1-beta.11": -1, "v0.6.0": 1, "v0.5.1": 0, "zly": 0}
	for tag, want := range cases {
		if got := cmpVersion(tag, "0.5.1", "12"); got != want {
			t.Errorf("%s: %d, oczekiwano %d", tag, got, want)
		}
	}
	if cmpVersion("v0.5.1-beta.3", "0.5.1", "") != 0 {
		t.Error("bez numeru kompilacji nie rozstrzygamy")
	}
}

func TestDecodeUpdateRepo(t *testing.T) {
	const project = "neutral-owner/project"
	for _, tc := range []struct {
		body string
		ok   bool
	}{
		{`{"id":1481436638,"full_name":"neutral-owner/project"}`, true},
		{`{"id":1,"full_name":"neutral-owner/project"}`, false},
		{`{"id":1481436638,"full_name":"neutral-owner/project/extra"}`, false},
		{`{"id":1481436638,"full_name":"neutral-owner/.."}`, false},
		{`{"id":1481436638,"full_name":"neutral-owner%2Fproject"}`, false},
		{"not JSON", false},
	} {
		got, err := decodeUpdateRepo(strings.NewReader(tc.body))
		if (err == nil) != tc.ok || (tc.ok && got != project) {
			t.Errorf("decodeUpdateRepo(%q) = %q, %v", tc.body, got, err)
		}
	}
}

func TestValidUpdateAssetURL(t *testing.T) {
	const project = "neutral-owner/project"
	for _, tc := range []struct {
		raw string
		ok  bool
	}{
		{"https://github.com/neutral-owner/project/releases/download/v0.7.1-beta.71/swarm-linux-amd64", true},
		{"https://github.com/neutral-owner/project/releases/download/v0.7.1/swarm-linux-amd64.sig", true},
		{"http://github.com/neutral-owner/project/releases/download/v0.7.1/x", false},
		{"https://github.com.other.test/neutral-owner/project/releases/download/v0.7.1/x", false},
		{"https://github.com/other/project/releases/download/v0.7.1/x", false},
		{"https://github.com/neutral-owner/project/other/v0.7.1/x", false},
		{"https://github.com/neutral-owner/project/releases/download/v0.7.1/..", false},
		{"https://github.com/neutral-owner/project/releases/download/v0.7.1/x%2Fy", false},
		{"https://github.com/neutral-owner/project/releases/download/v0.7.1/x?target=other", false},
		{"https://other@github.com/neutral-owner/project/releases/download/v0.7.1/x", false},
	} {
		if got := validUpdateAssetURL(tc.raw, project); got != tc.ok {
			t.Errorf("validUpdateAssetURL(%q) = %v; want %v", tc.raw, got, tc.ok)
		}
	}
}
