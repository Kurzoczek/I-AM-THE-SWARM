package main

// Per-user action signing (non-repudiation). Every state-changing action a user takes can be signed
// in their browser with a private key that NEVER leaves the device (WebCrypto ECDSA P-256, marked
// non-extractable, kept in IndexedDB). The server stores only the matching PUBLIC key per enrolled
// device and verifies the signature before trusting the action — so an action provably came from that
// user on that device, and neither the server nor anyone with the cluster key can forge it.
//
// Stage 1 (this file): data model, enrollment, verification helper, canonical message. Verification is
// wired in AUDIT mode first (log valid/invalid/absent, do not reject) so enrolment can roll out before
// enforcement. The private key is client-side only; the server is given public keys and signatures.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// SignKey – one enrolled device key for a user (public half only; private stays in that browser).
type SignKey struct {
	ID       string    `json:"id"`
	Pub      string    `json:"pub"` // base64 SPKI DER of an ECDSA P-256 public key
	Label    string    `json:"label"`
	Added    time.Time `json:"added"`
	LastUsed time.Time `json:"lastUsed,omitempty"`
}

const sigMaxSkew = 5 * time.Minute // reject signatures whose timestamp is too far off (replay window)

// parsePubP256 – decode a base64 SPKI public key and confirm it is ECDSA on P-256.
func parsePubP256(pubB64 string) (*ecdsa.PublicKey, error) {
	der, err := base64.StdEncoding.DecodeString(strings.TrimSpace(pubB64))
	if err != nil {
		return nil, errors.New("klucz publiczny nie jest poprawnym base64")
	}
	pk, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, errors.New("klucz publiczny nie jest poprawnym SPKI")
	}
	ec, ok := pk.(*ecdsa.PublicKey)
	if !ok || ec.Curve != elliptic.P256() {
		return nil, errors.New("oczekiwano klucza ECDSA P-256")
	}
	return ec, nil
}

// validPubP256 – whether the base64 value is a usable ECDSA P-256 public key.
func validPubP256(pubB64 string) bool {
	_, err := parsePubP256(pubB64)
	return err == nil
}

// canonicalAction – the exact bytes the client signs and the server verifies. Binding method, path,
// body digest, timestamp and nonce stops an action being replayed, retargeted, or altered in flight.
func canonicalAction(method, path string, body []byte, ts, nonce string) []byte {
	bh := sha256.Sum256(body)
	msg := method + "\n" + path + "\n" + base64.StdEncoding.EncodeToString(bh[:]) + "\n" + ts + "\n" + nonce
	return []byte(msg)
}

// verifyActionSig – verify a WebCrypto ECDSA/P-256 signature (raw r||s, 64 bytes) over canonicalAction.
func verifyActionSig(pub *ecdsa.PublicKey, msg, sigRaw []byte) error {
	if len(sigRaw) != 64 {
		return errors.New("podpis ma zły rozmiar (oczekiwano 64 B r||s)")
	}
	r := new(big.Int).SetBytes(sigRaw[:32])
	s := new(big.Int).SetBytes(sigRaw[32:])
	h := sha256.Sum256(msg)
	if !ecdsa.Verify(pub, h[:], r, s) {
		return errors.New("podpis działania się nie zgadza")
	}
	return nil
}

// actionSigResult – outcome of checking the signature headers on a request.
type actionSigResult struct {
	Present bool   // the client sent signature headers
	Valid   bool   // the signature verified against an enrolled key
	KeyID   string // which enrolled key verified (or was claimed)
	Reason  string // why it failed, when it did
}

// checkActionSig – read X-Swarm-Sig* headers and verify against the user's enrolled keys. Does not
// reject; callers decide (audit vs enforce). Body has already been buffered by the caller.
func (a *App) checkActionSig(r *http.Request, user string, body []byte) actionSigResult {
	sigB64 := r.Header.Get("X-Swarm-Sig")
	keyID := r.Header.Get("X-Swarm-Sig-Key")
	ts := r.Header.Get("X-Swarm-Ts")
	nonce := r.Header.Get("X-Swarm-Nonce")
	if sigB64 == "" {
		return actionSigResult{Present: false}
	}
	res := actionSigResult{Present: true, KeyID: keyID}
	sec, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		res.Reason = "zły znacznik czasu"
		return res
	}
	if d := time.Since(time.Unix(sec, 0)); d > sigMaxSkew || d < -sigMaxSkew {
		res.Reason = "znacznik czasu poza oknem (powtórzenie?)"
		return res
	}
	sig, err := base64.StdEncoding.DecodeString(sigB64)
	if err != nil {
		res.Reason = "podpis nie jest base64"
		return res
	}
	var pubB64 string
	a.cl.View(func(s *State) {
		if u := s.Users[userKey(user)]; u != nil {
			for _, k := range u.SignKeys {
				if k.ID == keyID {
					pubB64 = k.Pub
				}
			}
		}
	})
	if pubB64 == "" {
		res.Reason = "nieznany klucz podpisu dla tego konta"
		return res
	}
	pub, err := parsePubP256(pubB64)
	if err != nil {
		res.Reason = "zapisany klucz publiczny jest wadliwy"
		return res
	}
	msg := canonicalAction(r.Method, r.URL.Path, body, ts, nonce)
	if err := verifyActionSig(pub, msg, sig); err != nil {
		res.Reason = err.Error()
		return res
	}
	res.Valid = true
	return res
}

// handleMySignKey – a logged-in user enrols a device public key, lists their keys, or revokes one.
//   POST   /api/me/signkey        {pub, label}  -> {id}
//   GET    /api/me/signkey                        -> [{id,label,added,lastUsed}]
//   DELETE /api/me/signkey/<id>
func (a *App) handleMySignKey(w http.ResponseWriter, r *http.Request) {
	id := a.identity(r)
	if id.Level == lvlNone || id.Via != "session" {
		httpErr(w, 401, "Podpis działań dotyczy kont użytkowników – zaloguj się")
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/api/me/signkey")
	rest = strings.Trim(rest, "/")
	switch {
	case r.Method == "POST" && rest == "":
		var q struct{ Pub, Label string }
		if err := readJSON(r, &q); err != nil {
			httpErr(w, 400, err.Error())
			return
		}
		if !validPubP256(q.Pub) {
			httpErr(w, 400, "Oczekiwano klucza publicznego ECDSA P-256 (SPKI, base64)")
			return
		}
		k := SignKey{ID: newID(), Pub: strings.TrimSpace(q.Pub), Label: strings.TrimSpace(q.Label), Added: time.Now()}
		if k.Label == "" {
			k.Label = "urządzenie"
		}
		_, err := a.cl.Apply(func(st *State) {
			u := st.Users[userKey(id.Name)]
			if u == nil {
				return
			}
			if len(u.SignKeys) >= 20 { // keep the set bounded
				u.SignKeys = u.SignKeys[len(u.SignKeys)-19:]
			}
			u.SignKeys = append(u.SignKeys, k)
			st.addEvent("info", fmt.Sprintf("Zarejestrowano klucz podpisu działań „%s” – %s", k.Label, id.Name))
		})
		if err != nil {
			httpErr(w, 503, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"id": k.ID})
	case r.Method == "GET" && rest == "":
		var out []map[string]any
		a.cl.View(func(s *State) {
			if u := s.Users[userKey(id.Name)]; u != nil {
				for _, k := range u.SignKeys {
					out = append(out, map[string]any{"id": k.ID, "label": k.Label, "added": k.Added, "lastUsed": k.LastUsed})
				}
			}
		})
		writeJSON(w, 200, map[string]any{"keys": out})
	case r.Method == "DELETE" && rest != "":
		_, err := a.cl.Apply(func(st *State) {
			u := st.Users[userKey(id.Name)]
			if u == nil {
				return
			}
			keep := u.SignKeys[:0]
			for _, k := range u.SignKeys {
				if k.ID != rest {
					keep = append(keep, k)
				}
			}
			u.SignKeys = keep
			st.addEvent("info", "Usunięto klucz podpisu działań – "+id.Name)
		})
		if err != nil {
			httpErr(w, 503, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	default:
		httpErr(w, 405, "POST, GET, DELETE")
	}
}
