package main

import "testing"

func TestRedactSecrets(t *testing.T) {
	cases := map[string]string{
		"klucz swarm-abcDEF123456 w logu":             "klucz swarm-*** w logu",
		"token sess-00aa11bb22cc kończy":              "token sess-*** kończy",
		"Authorization: Bearer eyJhbGciOi.JIUzI1.xyz": "Authorization: Bearer ***",
		"GET /x?key=swarm-secret9999&a=1":             "GET /x?key=***&a=1",
		`{"password":"tajne123","role":"admin"}`:      `{"password":"***","role":"admin"}`,
		"nic do ukrycia tutaj":                        "nic do ukrycia tutaj",
	}
	for in, want := range cases {
		if got := redactSecrets(in); got != want {
			t.Errorf("redact(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLogLevelNames(t *testing.T) {
	for name, want := range map[string]int32{"": logNormal, "normal": logNormal, "verbose": logVerbose, "debug": logDebug, "wszystko": logDebug} {
		if got := logLevelFromName(name); got != want {
			t.Errorf("%q -> %d, want %d", name, got, want)
		}
	}
	if logLevelName(logDebug) != "debug" || logLevelName(logNormal) != "normal" {
		t.Fatal("name round-trip")
	}
}
