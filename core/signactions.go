package main

// Per-user action signing with EPHEMERAL, session-bound keys (non-repudiation without keys at rest).
// On each panel load the browser generates an ECDSA P-256 keypair in RAM (WebCrypto, non-extractable,
// never stored) and binds its PUBLIC half to the current session. Every state-changing action is then
// signed by that private key, which lives only in the tab's memory and dies when the tab/app closes.
// The server stores only the public key, on the Session — so:
//   - the private key is never at rest and never leaves the browser (can't be forged by the server or
//     a cluster-key holder);
//   - key lifecycle == session lifecycle: logout or expiry drops it automatically (pruneSessions),
//     so a lost device needs no manual key revocation;
//   - public keys ride in replicated state, so any node that becomes coordinator can already verify.
//
// Stage 1 (this file): model, bind endpoint, verification helper, canonical message. Verification is
// wired in AUDIT mode first (callers log, do not reject) so the client can roll out before enforcement.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"math/big"
	"net/http"
	"strconv"
	"strings"
	"time"
)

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
	Valid   bool   // the signature verified against the session's bound key
	User    string // whose session signed (when present)
	Reason  string // why it failed, when it did
}

// checkActionSig – verify the X-Swarm-Sig* headers against the PUBLIC key bound to the caller's
// session. Does not reject; callers decide (audit vs enforce). Body is buffered by the caller.
func (a *App) checkActionSig(r *http.Request, body []byte) actionSigResult {
	sigB64 := r.Header.Get("X-Swarm-Sig")
	if sigB64 == "" {
		return actionSigResult{Present: false}
	}
	ts := r.Header.Get("X-Swarm-Ts")
	nonce := r.Header.Get("X-Swarm-Nonce")
	res := actionSigResult{Present: true}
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
		if ses := s.Sessions[tokenHash(keyFromRequest(r))]; ses != nil {
			pubB64, res.User = ses.SignPub, ses.User
		}
	})
	if pubB64 == "" {
		res.Reason = "sesja nie ma zarejestrowanego klucza podpisu"
		return res
	}
	pub, err := parsePubP256(pubB64)
	if err != nil {
		res.Reason = "zapisany klucz publiczny jest wadliwy"
		return res
	}
	if err := verifyActionSig(pub, canonicalAction(r.Method, r.URL.Path, body, ts, nonce), sig); err != nil {
		res.Reason = err.Error()
		return res
	}
	res.Valid = true
	return res
}

// handleMySignKey – bind an ephemeral action-signing public key to the caller's current session.
//   POST /api/me/signkey  {pub}   -> {ok:true}   (re-binds on every page load)
//   GET  /api/me/signkey          -> {bound:bool}
func (a *App) handleMySignKey(w http.ResponseWriter, r *http.Request) {
	id := a.identity(r)
	if id.Level == lvlNone || id.Via != "session" {
		httpErr(w, 401, "Podpis działań dotyczy kont użytkowników – zaloguj się")
		return
	}
	tok := keyFromRequest(r)
	switch r.Method {
	case "POST":
		var q struct{ Pub string }
		if err := readJSON(r, &q); err != nil {
			httpErr(w, 400, err.Error())
			return
		}
		if !validPubP256(q.Pub) {
			httpErr(w, 400, "Oczekiwano klucza publicznego ECDSA P-256 (SPKI, base64)")
			return
		}
		_, err := a.cl.Apply(func(st *State) {
			if ses := st.Sessions[tokenHash(tok)]; ses != nil {
				ses.SignPub = strings.TrimSpace(q.Pub)
			}
		})
		if err != nil {
			httpErr(w, 503, err.Error())
			return
		}
		writeJSON(w, 200, map[string]any{"ok": true})
	case "GET":
		bound := false
		a.cl.View(func(s *State) {
			if ses := s.Sessions[tokenHash(tok)]; ses != nil {
				bound = ses.SignPub != ""
			}
		})
		writeJSON(w, 200, map[string]any{"bound": bound})
	default:
		httpErr(w, 405, "POST, GET")
	}
}
