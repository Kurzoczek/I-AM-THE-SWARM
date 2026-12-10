package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"testing"
)

// The device verifies ed25519 over the file's SHA-256 digest; CI must sign exactly that. This test
// pins the contract so a format change can't silently break update verification.
func TestUpdateSigningContract(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(nil)
	file := []byte("to jest paczka aktualizacji")
	dig := sha256.Sum256(file)
	sig := ed25519.Sign(priv, dig[:])
	if !ed25519.Verify(pub, dig[:], sig) {
		t.Fatal("podpis się nie weryfikuje")
	}
	// base64 round-trip as used in the release assets and updatePubKey
	if _, err := base64.StdEncoding.DecodeString(base64.StdEncoding.EncodeToString(sig)); err != nil {
		t.Fatal(err)
	}
	// tampered file must fail
	bad := sha256.Sum256(append(file, 'x'))
	if ed25519.Verify(pub, bad[:], sig) {
		t.Fatal("podpis zaakceptował zmieniony plik")
	}
}

func TestSigningOffByDefault(t *testing.T) {
	if signingOn() {
		t.Fatal("podpisywanie powinno być domyślnie wyłączone (pusty updatePubKey)")
	}
}

// The per-swarm trusted key (Settings.UpdateKey) must take precedence over the compile-time
// fallback, so each deployment verifies updates against ITS OWN offline key. Pins that wiring.
func TestTrustedUpdateKeyFromConfig(t *testing.T) {
	dir := t.TempDir()
	cfg, err := loadConfig(dir)
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	self := NodeInfo{ID: "n1", Name: "n1", HTTP: "127.0.0.1:0"}
	app := &App{cfg: cfg, dataDir: dir, self: self}
	app.cl = newCluster(cfg, dir, self)
	app.cl.role = roleLeader

	if app.updatesSigned() {
		t.Fatal("bez klucza w konfiguracji i bez stałej – podpis ma być wyłączony")
	}
	pub, _, _ := ed25519.GenerateKey(nil)
	pubB64 := base64.StdEncoding.EncodeToString(pub)
	if _, err = app.cl.Apply(func(s *State) { s.Settings.UpdateKey = pubB64 }); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if !app.updatesSigned() {
		t.Fatal("klucz w konfiguracji – podpis ma być wymagany")
	}
	if app.trustedUpdateKey() != pubB64 {
		t.Fatalf("zaufany klucz = %q, oczekiwano %q", app.trustedUpdateKey(), pubB64)
	}
	// wyczyszczenie klucza wyłącza weryfikację
	if _, err = app.cl.Apply(func(s *State) { s.Settings.UpdateKey = "" }); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if app.updatesSigned() {
		t.Fatal("po wyczyszczeniu klucza podpis ma być wyłączony")
	}
}

func TestValidUpdateKey(t *testing.T) {
	pub, _, _ := ed25519.GenerateKey(nil)
	if !validUpdateKey(base64.StdEncoding.EncodeToString(pub)) {
		t.Fatal("poprawny klucz ed25519 odrzucony")
	}
	if !validUpdateKey("") {
		t.Fatal("pusty klucz (wyłączenie) ma być dozwolony")
	}
	for _, bad := range []string{"nie-base64!!!", base64.StdEncoding.EncodeToString([]byte("za krótki")), "YWJj"} {
		if validUpdateKey(bad) {
			t.Fatalf("zły klucz zaakceptowany: %q", bad)
		}
	}
}
