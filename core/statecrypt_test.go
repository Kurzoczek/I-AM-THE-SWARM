package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

// The state file must be unreadable at rest without the cluster key, survive a round-trip, reject a
// wrong key or tampering, and migrate legacy plaintext transparently.
func TestStateEncryptRoundTrip(t *testing.T) {
	plain, _ := json.Marshal(map[string]any{"settings": map[string]any{"clusterName": "SIM"}, "secretish": "sess-abc"})
	key := "swarm-top-secret-cluster-key"

	enc, err := encryptState(plain, key)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	if bytes.Contains(enc, []byte("clusterName")) || bytes.Contains(enc, []byte("sess-abc")) {
		t.Fatal("zaszyfrowany plik zawiera jawny tekst stanu")
	}
	if !bytes.HasPrefix(enc, []byte(stateMagic)) {
		t.Fatal("brak nagłówka szyfrowania")
	}
	dec, err := decryptState(enc, key)
	if err != nil || !bytes.Equal(dec, plain) {
		t.Fatalf("round-trip: %v", err)
	}
	// wrong key -> error
	if _, err := decryptState(enc, "zły-klucz"); err == nil {
		t.Fatal("zły klucz odszyfrował stan")
	}
	// tamper one byte of ciphertext -> error
	bad := append([]byte(nil), enc...)
	bad[len(bad)-1] ^= 0xff
	if _, err := decryptState(bad, key); err == nil {
		t.Fatal("zmodyfikowany szyfrogram został przyjęty")
	}
	// no cluster key yet -> plaintext passthrough (setup wizard)
	if out, _ := encryptState(plain, ""); !bytes.Equal(out, plain) {
		t.Fatal("bez klucza stan powinien zostać jawny (kreator)")
	}
	// legacy plaintext (no magic) -> returned as-is on decrypt (transparent migration)
	if out, err := decryptState(plain, key); err != nil || !bytes.Equal(out, plain) {
		t.Fatalf("stary jawny stan nie przeszedł: %v", err)
	}
}
