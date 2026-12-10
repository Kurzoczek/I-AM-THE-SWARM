package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"testing"
)

// signRawP256 – sign like WebCrypto ECDSA/P-256 does: raw r||s, each 32 bytes.
func signRawP256(t *testing.T, k *ecdsa.PrivateKey, msg []byte) []byte {
	h := sha256.Sum256(msg)
	r, s, err := ecdsa.Sign(rand.Reader, k, h[:])
	if err != nil {
		t.Fatal(err)
	}
	out := make([]byte, 64)
	r.FillBytes(out[:32])
	s.FillBytes(out[32:])
	return out
}

// The server must verify a WebCrypto-style ECDSA P-256 action signature over the canonical message,
// and reject a tampered body or a signature from another key. Pins the non-repudiation contract.
func TestActionSigRoundTrip(t *testing.T) {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	spki, _ := x509.MarshalPKIXPublicKey(&k.PublicKey)
	pubB64 := base64.StdEncoding.EncodeToString(spki)
	pub, err := parsePubP256(pubB64)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	body := []byte(`{"action":"delete","model":"x.gguf"}`)
	msg := canonicalAction("POST", "/api/models/delete", body, "1733875200", "nonce123")
	sig := signRawP256(t, k, msg)
	if err := verifyActionSig(pub, msg, sig); err != nil {
		t.Fatalf("poprawny podpis odrzucony: %v", err)
	}
	// tampered body -> different canonical message -> must fail
	bad := canonicalAction("POST", "/api/models/delete", []byte(`{"action":"delete","model":"OTHER.gguf"}`), "1733875200", "nonce123")
	if verifyActionSig(pub, bad, sig) == nil {
		t.Fatal("podpis zaakceptował zmienione ciało żądania")
	}
	// signature from another key -> must fail
	k2, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if verifyActionSig(pub, msg, signRawP256(t, k2, msg)) == nil {
		t.Fatal("podpis innym kluczem zaakceptowany")
	}
}

func TestValidPubP256(t *testing.T) {
	k, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	spki, _ := x509.MarshalPKIXPublicKey(&k.PublicKey)
	if !validPubP256(base64.StdEncoding.EncodeToString(spki)) {
		t.Fatal("poprawny klucz P-256 odrzucony")
	}
	for _, bad := range []string{"", "nie-base64!!!", base64.StdEncoding.EncodeToString([]byte("junk"))} {
		if validPubP256(bad) {
			t.Fatalf("zły klucz zaakceptowany: %q", bad)
		}
	}
	// ed25519 SPKI is not P-256 -> must be rejected
	edPub, _, _ := ed25519GenerateForTest()
	spkiEd, _ := x509.MarshalPKIXPublicKey(edPub)
	if validPubP256(base64.StdEncoding.EncodeToString(spkiEd)) {
		t.Fatal("klucz ed25519 zaakceptowany jako P-256")
	}
}
