package main

// Encryption at rest for the swarm state file (state.json). Everything in it — settings, jobs,
// hashed session tokens, public keys, events — is sealed with AES-256-GCM. The key is DERIVED from
// the cluster key (HKDF-SHA256), never written to disk itself, so a stolen state.json in isolation
// (a stray copy, a backup, a lost disk) is unreadable without the cluster key.
//
// Honest scope: on an unattended device (a phone, a headless node) the cluster key must be reachable
// by the process at boot, so it lives in config. If the WHOLE data dir is taken, config travels with
// it. This is a defense-in-depth layer (it defeats casual reads and isolated-file theft), not a
// hardware-backed secret store. The irreducible root secret is the cluster key.

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
)

const stateMagic = "SWES1:" // marks an encrypted state file; its absence means legacy plaintext

// stateKey – HKDF-SHA256(cluster key) -> 32-byte AES key. Empty cluster key -> nil (pre-setup, nothing
// secret yet). The cluster key is high-entropy, so one extract+expand block suffices.
func stateKey(clusterKey string) []byte {
	if clusterKey == "" {
		return nil
	}
	mac := hmac.New(sha256.New, []byte("iamtheswarm-state-v1")) // HKDF-Extract (salt)
	mac.Write([]byte(clusterKey))
	prk := mac.Sum(nil)
	exp := hmac.New(sha256.New, prk) // HKDF-Expand, L=32, info + counter 0x01
	exp.Write([]byte("state-aes-256-gcm"))
	exp.Write([]byte{0x01})
	return exp.Sum(nil)
}

// encryptState – seal the state bytes. With no cluster key yet, returns the plaintext unchanged so the
// setup wizard still works; once a key exists every save is encrypted.
func encryptState(plain []byte, clusterKey string) ([]byte, error) {
	key := stateKey(clusterKey)
	if key == nil {
		return plain, nil
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	ct := gcm.Seal(nil, nonce, plain, nil)
	out := make([]byte, 0, len(stateMagic)+len(nonce)+len(ct))
	out = append(out, stateMagic...)
	out = append(out, nonce...)
	out = append(out, ct...)
	return out, nil
}

// decryptState – open a sealed state file. A file without the magic is returned as-is (legacy
// plaintext -> transparent migration on the next save). A key mismatch or tamper returns an error; the
// caller then starts from empty state and re-syncs from the swarm, exactly as for a missing file.
func decryptState(data []byte, clusterKey string) ([]byte, error) {
	if !bytes.HasPrefix(data, []byte(stateMagic)) {
		return data, nil
	}
	key := stateKey(clusterKey)
	if key == nil {
		return nil, errors.New("plik stanu zaszyfrowany, a brak klucza roju")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	body := data[len(stateMagic):]
	ns := gcm.NonceSize()
	if len(body) < ns {
		return nil, errors.New("uszkodzony zaszyfrowany plik stanu")
	}
	return gcm.Open(nil, body[:ns], body[ns:], nil)
}
