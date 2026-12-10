package main

// Authenticity of auto-updates, independent of GitHub. The SHA-256 digest only proves the file did
// not change in transit – it comes from the GitHub API, so whoever can replace a release can replace
// the digest too. A signature with a key that lives only on the release machine proves the build
// really is ours. Each release asset is signed; the device verifies the signature with a public key
// baked into the binary before installing.
//
// Dormant by default: with no public key set (updatePubKey == ""), verification is skipped and the
// existing SHA-256 check stands, so updates keep working until signing is set up. To turn it on:
//   1. `swarm -genkey` prints a key pair.
//   2. put the private key in the GitHub secret SWARM_SIGN_KEY (the release workflow signs assets),
//   3. paste the public key below (updatePubKey) and ship one build – from then on every device
//      installs only signed updates.

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// updatePubKey – compile-time fallback ed25519 public key (base64, 32 bytes). Empty by default.
// The per-swarm trusted key in Settings.UpdateKey (set once at setup, admin-only to change) takes
// precedence, so each deployment signs with ITS OWN offline key without rebuilding the binary.
var updatePubKey = ""

// signingOn – whether update signatures are required at compile time (no swarm state). Kept for the
// default-off contract; runtime decisions use (*App).updatesSigned, which also honours the config key.
func signingOn() bool { return strings.TrimSpace(updatePubKey) != "" }

// trustedUpdateKey – the public key this swarm verifies updates against: the per-swarm config key if
// set, otherwise the compile-time fallback. The config key never has to be secret (it only verifies).
func (a *App) trustedUpdateKey() string {
	k := ""
	a.cl.View(func(s *State) { k = strings.TrimSpace(s.Settings.UpdateKey) })
	if k != "" {
		return k
	}
	return strings.TrimSpace(updatePubKey)
}

// updatesSigned – whether this swarm requires signed updates right now.
func (a *App) updatesSigned() bool { return a.trustedUpdateKey() != "" }

// validUpdateKey – accepts a base64 ed25519 public key (32 bytes) or empty (clears signing).
func validUpdateKey(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return true
	}
	b, err := base64.StdEncoding.DecodeString(s)
	return err == nil && len(b) == ed25519.PublicKeySize
}

// verifyReleaseSignature – checks that the downloaded file is signed by our key. No-op when signing
// is off. The signature is a release asset named "<asset>.sig" (base64 of the ed25519 signature over
// the file's SHA-256 digest bytes).
func (a *App) verifyReleaseSignature(rel *Release, asset RelAsset, file string) error {
	trusted := a.trustedUpdateKey()
	if trusted == "" {
		return nil
	}
	pub, err := base64.StdEncoding.DecodeString(trusted)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return fmt.Errorf("zły zaufany klucz publiczny aktualizacji")
	}
	sigAsset, ok := rel.Assets[asset.Name+".sig"]
	if !ok {
		return fmt.Errorf("brak podpisu dla %s – aktualizacja odrzucona", asset.Name)
	}
	sigB, err := a.fetchSig(sigAsset)
	if err != nil {
		return fmt.Errorf("nie pobrano podpisu: %v", err)
	}
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sigB)))
	if err != nil {
		return fmt.Errorf("zły format podpisu")
	}
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if !ed25519.Verify(pub, h.Sum(nil), sig) {
		return fmt.Errorf("podpis aktualizacji się nie zgadza – plik nie pochodzi z zaufanego źródła, instalacja przerwana")
	}
	logf("Podpis aktualizacji %s zweryfikowany", rel.Tag)
	return nil
}

func (a *App) fetchSig(asset RelAsset) ([]byte, error) {
	url := asset.URL
	if url == "" {
		return nil, fmt.Errorf("brak adresu podpisu")
	}
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Accept", "application/octet-stream")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	resp, err := httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 4096))
}

// genKeyAndPrint – `swarm -genkey`: prints a fresh ed25519 key pair for update signing.
func genKeyAndPrint() {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, "błąd generowania klucza:", err)
		os.Exit(1)
	}
	fmt.Println("Klucz do podpisywania aktualizacji (ed25519):")
	fmt.Println()
	fmt.Println("  Publiczny (wklej do updatePubKey w signing.go):")
	fmt.Println("   ", base64.StdEncoding.EncodeToString(pub))
	fmt.Println()
	fmt.Println("  Prywatny (ustaw jako sekret GitHub SWARM_SIGN_KEY – NIE commituj):")
	fmt.Println("   ", base64.StdEncoding.EncodeToString(priv))
}

// signFileAndPrint – `swarm -sign <plik>`: podpisuje plik kluczem z SWARM_SIGN_KEY i wypisuje podpis
// (base64). Używane przez CI do wygenerowania „<asset>.sig”. Podpis jest nad SHA-256 pliku, dokładnie
// tak, jak weryfikuje urządzenie.
func signFileAndPrint(path string) {
	keyB64 := strings.TrimSpace(os.Getenv("SWARM_SIGN_KEY"))
	if keyB64 == "" {
		fmt.Fprintln(os.Stderr, "brak SWARM_SIGN_KEY")
		os.Exit(1)
	}
	key, err := base64.StdEncoding.DecodeString(keyB64)
	if err != nil || len(key) != ed25519.PrivateKeySize {
		fmt.Fprintln(os.Stderr, "zły klucz prywatny w SWARM_SIGN_KEY")
		os.Exit(1)
	}
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	sig := ed25519.Sign(ed25519.PrivateKey(key), h.Sum(nil))
	fmt.Print(base64.StdEncoding.EncodeToString(sig))
}
