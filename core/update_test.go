package main

import "testing"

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
