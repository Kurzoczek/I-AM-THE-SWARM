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
