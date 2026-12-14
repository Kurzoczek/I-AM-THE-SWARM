package main

// Szyfrowanie komunikacji między urządzeniami roju.
//
// Każde urządzenie zna klucz roju, więc wszystkie potrafią z niego wyprowadzić TEN SAM
// urząd certyfikacji (CA roju, ECDSA P-256). Każde urządzenie wystawia sobie własny certyfikat
// podpisany przez CA roju i rozmawia z innymi przez TLS 1.3 z obustronną weryfikacją
// certyfikatów (mTLS). Kto nie zna klucza roju, nie ma ważnego certyfikatu – nie podsłucha,
// nie podszyje się i nie wejdzie w środek połączenia. Klucz roju nie krąży po sieci jawnie.
//
// Port szyfrowany = port panelu + 3 (domyślnie 7703). Na tym samym porcie działa panel przez
// HTTPS dla przeglądarek (certyfikat CA roju można zainstalować, żeby zniknęło ostrzeżenie).
// Dzielenie modelu (llama.cpp RPC) idzie przez szyfrowany tunel: port RPC + 1.

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// encOn – szyfrowanie włączone w ustawieniach roju (aktualizowane ze stanu).
var encOn atomic.Bool
var encRPC atomic.Bool

func tlsPortFor(httpPort int) int { return httpPort + 3 }

type swarmPKI struct {
	key    string
	caKey  *ecdsa.PrivateKey
	caCert *x509.Certificate
	caDER  []byte
	pool   *x509.CertPool

	mu     sync.Mutex
	leaves map[string]*tls.Certificate // według adresu IP, na który ktoś się łączy
	client *tls.Certificate
}

var pkiMu sync.Mutex
var pkiCache = map[string]*swarmPKI{}

// clusterPKI – CA roju wyprowadzone z klucza roju (tak samo na każdym urządzeniu).
func clusterPKI(key string) (*swarmPKI, error) {
	pkiMu.Lock()
	defer pkiMu.Unlock()
	if p := pkiCache[key]; p != nil {
		return p, nil
	}
	if key == "" {
		return nil, errors.New("brak klucza roju")
	}
	curve := elliptic.P256()
	n := new(big.Int).Sub(curve.Params().N, big.NewInt(1))
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte("iamtheswarm/ca/v1"))
	seed := mac.Sum(nil)
	mac.Reset()
	mac.Write([]byte("iamtheswarm/ca/v1/b"))
	seed = append(seed, mac.Sum(nil)...) // 64 bajty → równomierny skalar
	d := new(big.Int).SetBytes(seed)
	d.Mod(d, n)
	d.Add(d, big.NewInt(1))
	priv := &ecdsa.PrivateKey{D: d}
	priv.PublicKey.Curve = curve
	priv.PublicKey.X, priv.PublicKey.Y = curve.ScalarBaseMult(d.FillBytes(make([]byte, 32)))

	tag := clusterTag(key)
	tpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "I am THE SWARM – rój " + tag, Organization: []string{"I am THE SWARM"}},
		NotBefore:             time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:              time.Date(2124, 1, 1, 0, 0, 0, 0, time.UTC),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		SubjectKeyId:          skid(&priv.PublicKey),
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &priv.PublicKey, priv)
	if err != nil {
		return nil, err
	}
	ca, _ := x509.ParseCertificate(der)
	pool := x509.NewCertPool()
	pool.AddCert(ca)
	p := &swarmPKI{key: key, caKey: priv, caCert: ca, caDER: der, pool: pool, leaves: map[string]*tls.Certificate{}}
	pkiCache[key] = p
	return p, nil
}

func skid(pub *ecdsa.PublicKey) []byte {
	h := sha256.Sum256(elliptic.Marshal(pub.Curve, pub.X, pub.Y)) //nolint – wystarcza do identyfikatora
	return h[:20]
}

// issue – certyfikat urządzenia (serwer i klient) z adresami IP, pod którymi jest widoczne.
func (p *swarmPKI) issue(ips []net.IP, name string) (*tls.Certificate, error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	tpl := &x509.Certificate{
		SerialNumber:   serial,
		Subject:        pkix.Name{CommonName: name, Organization: []string{"I am THE SWARM"}},
		NotBefore:      time.Now().Add(-2 * time.Hour),
		NotAfter:       time.Now().Add(397 * 24 * time.Hour),
		KeyUsage:       x509.KeyUsageDigitalSignature,
		ExtKeyUsage:    []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		IPAddresses:    ips,
		DNSNames:       []string{"localhost", mdnsName},
		AuthorityKeyId: p.caCert.SubjectKeyId,
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, p.caCert, &k.PublicKey, p.caKey)
	if err != nil {
		return nil, err
	}
	leaf, _ := x509.ParseCertificate(der)
	return &tls.Certificate{Certificate: [][]byte{der, p.caDER}, PrivateKey: k, Leaf: leaf}, nil
}

func (p *swarmPKI) leafFor(ip string) (*tls.Certificate, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if c := p.leaves[ip]; c != nil && time.Until(c.Leaf.NotAfter) > 24*time.Hour {
		return c, nil
	}
	ips := []net.IP{net.ParseIP("127.0.0.1")}
	if x := net.ParseIP(ip); x != nil {
		ips = append(ips, x)
	}
	if h, _, err := net.SplitHostPort(selfHTTP()); err == nil {
		if x := net.ParseIP(h); x != nil {
			ips = append(ips, x)
		}
	}
	c, err := p.issue(ips, "urządzenie roju")
	if err == nil {
		p.leaves[ip] = c
	}
	return c, err
}

func (p *swarmPKI) clientCert() (*tls.Certificate, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.client != nil && time.Until(p.client.Leaf.NotAfter) > 24*time.Hour {
		return p.client, nil
	}
	c, err := p.issue(nil, "urządzenie roju (klient)")
	if err == nil {
		p.client = c
	}
	return c, err
}

// verifyPeer – certyfikat drugiej strony musi być podpisany przez CA tego roju (adresy IP nie
// mają znaczenia: telefon może dostać inny adres w sieci).
func (p *swarmPKI) verifyPeer(raw [][]byte, _ [][]*x509.Certificate) error {
	if len(raw) == 0 {
		return errors.New("brak certyfikatu urządzenia roju")
	}
	leaf, err := x509.ParseCertificate(raw[0])
	if err != nil {
		return err
	}
	_, err = leaf.Verify(x509.VerifyOptions{Roots: p.pool, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageAny}})
	if err != nil {
		return fmt.Errorf("certyfikat spoza roju: %w", err)
	}
	return nil
}

func (p *swarmPKI) serverTLS() *tls.Config {
	return &tls.Config{
		MinVersion: tls.VersionTLS12, // przeglądarki; między urządzeniami i tak TLS 1.3
		GetCertificate: func(h *tls.ClientHelloInfo) (*tls.Certificate, error) {
			ip := ""
			if h.Conn != nil {
				ip, _, _ = net.SplitHostPort(h.Conn.LocalAddr().String())
			}
			return p.leafFor(ip)
		},
		ClientAuth: tls.VerifyClientCertIfGiven, // urządzenia: certyfikat roju; przeglądarki: bez
		ClientCAs:  p.pool,
	}
}

func (p *swarmPKI) clientTLS() *tls.Config {
	return &tls.Config{
		MinVersion:         tls.VersionTLS13,
		InsecureSkipVerify: true, // weryfikacja własna: podpis CA roju (verifyPeer)
		VerifyPeerCertificate: func(raw [][]byte, chains [][]*x509.Certificate) error {
			return p.verifyPeer(raw, chains)
		},
		GetClientCertificate: func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
			return p.clientCert()
		},
	}
}

func (p *swarmPKI) caPEM() []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: p.caDER})
}

// ---------- klient: ruch do innych urządzeń automatycznie przez TLS ----------

var currentKey atomic.Value // klucz roju (do wyprowadzenia CA)

func setClusterKeyForTLS(k string) { currentKey.Store(k) }

func clusterKeyForTLS() string {
	k, _ := currentKey.Load().(string)
	return k
}

var tlsTransport struct {
	sync.Mutex
	key string
	t   *http.Transport
}

func swarmTLSTransport() (*http.Transport, error) {
	key := clusterKeyForTLS()
	tlsTransport.Lock()
	defer tlsTransport.Unlock()
	if tlsTransport.t != nil && tlsTransport.key == key {
		return tlsTransport.t, nil
	}
	p, err := clusterPKI(key)
	if err != nil {
		return nil, err
	}
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.TLSClientConfig = p.clientTLS()
	t.ForceAttemptHTTP2 = false
	tlsTransport.key, tlsTransport.t = key, t
	return t, nil
}

func isLoopbackHost(host string) bool {
	h := host
	if x, _, err := net.SplitHostPort(host); err == nil {
		h = x
	}
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// peerPorts – porty paneli urządzeń roju (ruch do nich szyfrujemy).
var peerPorts sync.Map

func notePeer(addr string) {
	if _, p, err := net.SplitHostPort(addr); err == nil {
		peerPorts.Store(p, true)
	}
}

// toTLS – czy to żądanie do innego urządzenia roju (a nie do internetu / lokalnego silnika).
func toTLS(r *http.Request) bool {
	if !encOn.Load() || r.URL.Scheme != "http" {
		return false
	}
	if isLoopbackHost(r.URL.Host) && (os.Getenv("SWARM_TEST") != "1" || sameNode(r.URL.Host) || !knownPeerAddr(r.URL.Host)) {
		return false
	}
	if strings.HasPrefix(r.URL.Path, "/internal/") {
		return true
	}
	_, p, err := net.SplitHostPort(r.URL.Host)
	if err != nil {
		return false
	}
	_, known := peerPorts.Load(p)
	k := clusterKeyForTLS()
	return known && (r.Header.Get("X-Swarm-Node") != "" || (k != "" && r.Header.Get("Authorization") == "Bearer "+k))
}

func rewriteTLS(r *http.Request) (*http.Request, error) {
	host, p, err := net.SplitHostPort(r.URL.Host)
	if err != nil {
		return nil, err
	}
	port, _ := strconv.Atoi(p)
	r2 := r.Clone(r.Context())
	r2.URL.Scheme = "https"
	r2.URL.Host = net.JoinHostPort(host, strconv.Itoa(tlsPortFor(port)))
	r2.Host = r2.URL.Host
	return r2, nil
}

// ---------- serwer ----------

func (a *App) serveTLS(handler http.Handler) {
	cfg := a.cfg.Snapshot()
	addr := fmt.Sprintf(":%d", tlsPortFor(cfg.HTTPPort))
	for {
		p, err := clusterPKI(clusterKeyForTLS())
		if err != nil {
			time.Sleep(3 * time.Second) // jeszcze bez roju (kreator)
			continue
		}
		srv := &http.Server{Addr: addr, Handler: handler, TLSConfig: p.serverTLS(), ReadHeaderTimeout: 15 * time.Second,
			ErrorLog: quietLog()}
		ln, err := net.Listen("tcp", listenAddr(addr))
		if err != nil {
			logf("Port szyfrowany %s niedostępny: %v", addr, err)
			return
		}
		logf("Szyfrowany port roju (TLS): %s", addr)
		key := p.key
		go func() { // zmiana klucza roju (np. dołączenie do innego roju) → nowe CA
			for clusterKeyForTLS() == key {
				time.Sleep(3 * time.Second)
			}
			srv.Close()
		}()
		srv.ServeTLS(ln, "", "")
	}
}

// peerVerified – żądanie przyszło szyfrowanym kanałem od urządzenia z certyfikatem roju.
func peerVerified(r *http.Request) bool {
	return r.TLS != nil && len(r.TLS.VerifiedChains) > 0
}

// ---------- tunel dla llama.cpp RPC ----------

type rpcTunnels struct {
	mu        sync.Mutex
	listeners map[string]net.Listener
	local     map[string]string // zdalny host:port → 127.0.0.1:port
}

var tunnels = &rpcTunnels{local: map[string]string{}}

// mapRPC – adresy rpc-server innych urządzeń zamieniane na lokalne końcówki szyfrowanych tuneli.
// Jeżeli szyfrowanie RPC jest włączone, błąd tworzenia tunelu nie może ujawnić adresu jawnego RPC.
func mapRPC(eps []string) ([]string, error) {
	if !encRPC.Load() {
		return eps, nil
	}
	// Sprawdź całą listę przed przydzieleniem lokalnych portów.
	for _, ep := range eps {
		if _, err := rpcTLSTarget(ep); err != nil {
			return nil, err
		}
	}
	out := make([]string, 0, len(eps))
	for _, ep := range eps {
		local, err := tunnels.get(ep)
		if err != nil {
			return nil, fmt.Errorf("secure RPC tunnel unavailable for %s: %w", ep, err)
		}
		out = append(out, local)
	}
	return out, nil
}

func rpcTLSTarget(remote string) (string, error) {
	host, p, err := net.SplitHostPort(remote)
	if err != nil {
		return "", fmt.Errorf("invalid RPC endpoint %q: %w", remote, err)
	}
	port, err := strconv.Atoi(p)
	if err != nil || port < 1 || port >= 65535 || host == "" {
		return "", fmt.Errorf("invalid RPC endpoint: %s", remote)
	}
	return net.JoinHostPort(host, strconv.Itoa(port+1)), nil
}

func (t *rpcTunnels) get(remote string) (string, error) {
	target, err := rpcTLSTarget(remote)
	if err != nil {
		return "", err
	}
	if clusterKeyForTLS() == "" {
		return "", errors.New("brak klucza roju dla tunelu RPC")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if l := t.local[remote]; l != "" && t.listeners[remote] != nil {
		return l, nil
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	if t.listeners == nil {
		t.listeners = make(map[string]net.Listener)
	}
	if t.local == nil {
		t.local = make(map[string]string)
	}
	t.listeners[remote] = ln
	t.local[remote] = ln.Addr().String()
	go func() {
		defer func() {
			t.mu.Lock()
			defer t.mu.Unlock()
			if t.listeners[remote] == ln {
				ln.Close()
				delete(t.listeners, remote)
				delete(t.local, remote)
			}
		}()
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				pk, err := clusterPKI(clusterKeyForTLS())
				if err != nil {
					logf("Tunel RPC do %s: %v", target, err)
					return
				}
				d := &net.Dialer{Timeout: 5 * time.Second}
				s, err := tls.DialWithDialer(d, "tcp", target, pk.clientTLS())
				if err != nil {
					logf("Tunel RPC do %s: %v", target, err)
					return
				}
				defer s.Close()
				noDelay(c)
				pipe(c, s)
			}(c)
		}
	}()
	return t.local[remote], nil
}

func (t *rpcTunnels) close(remote string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if ln := t.listeners[remote]; ln != nil {
		ln.Close()
	}
	delete(t.listeners, remote)
	delete(t.local, remote)
}

const maxRPCServerConnections = 1024

var rpcTunnelServer struct {
	sync.Mutex
	ln     net.Listener
	port   int
	key    string
	active map[net.Conn]struct{}
}

// abortRPCConn – podczas awarii lub zmiany konfiguracji nie czekamy na TLS close_notify.
func abortRPCConn(c net.Conn) {
	if tc, ok := c.(*tls.Conn); ok {
		_ = tc.NetConn().Close()
		return
	}
	_ = c.Close()
}

// stopRPCTunnelServerLocked wymaga blokady rpcTunnelServer.
func stopRPCTunnelServerLocked() {
	if rpcTunnelServer.ln != nil {
		_ = rpcTunnelServer.ln.Close()
	}
	for c := range rpcTunnelServer.active {
		abortRPCConn(c)
	}
	rpcTunnelServer.ln = nil
	rpcTunnelServer.port = 0
	rpcTunnelServer.key = ""
	rpcTunnelServer.active = nil
}

// ensureRPCTunnelServer – przyjmuje wyłącznie uwierzytelnione połączenia TLS 1.3
// na porcie RPC+1 i przekazuje je do lokalnego rpc-server.
func ensureRPCTunnelServer(on bool, rpcPort int) error {
	rpcTunnelServer.Lock()
	defer rpcTunnelServer.Unlock()
	if !on {
		stopRPCTunnelServerLocked()
		return nil
	}
	if rpcPort < 1 || rpcPort >= 65535 {
		stopRPCTunnelServerLocked()
		return fmt.Errorf("invalid RPC port: %d", rpcPort)
	}
	key := clusterKeyForTLS()
	if rpcTunnelServer.ln != nil && rpcTunnelServer.port == rpcPort && rpcTunnelServer.key == key {
		return nil
	}
	stopRPCTunnelServerLocked()
	pk, err := clusterPKI(key)
	if err != nil {
		return err
	}
	cfg := pk.serverTLS()
	cfg.ClientAuth = tls.RequireAndVerifyClientCert
	cfg.MinVersion = tls.VersionTLS13
	ln, err := tls.Listen("tcp", listenAddr(fmt.Sprintf(":%d", rpcPort+1)), cfg)
	if err != nil {
		return fmt.Errorf("RPC TLS listener: %w", err)
	}
	rpcTunnelServer.ln = ln
	rpcTunnelServer.port = rpcPort
	rpcTunnelServer.key = key
	rpcTunnelServer.active = make(map[net.Conn]struct{})
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				rpcTunnelServer.Lock()
				if rpcTunnelServer.ln == ln {
					stopRPCTunnelServerLocked()
				}
				rpcTunnelServer.Unlock()
				return
			}
			rpcTunnelServer.Lock()
			if rpcTunnelServer.ln != ln || len(rpcTunnelServer.active) >= maxRPCServerConnections {
				rpcTunnelServer.Unlock()
				abortRPCConn(c)
				continue
			}
			rpcTunnelServer.active[c] = struct{}{}
			rpcTunnelServer.Unlock()
			go func(c net.Conn) {
				defer func() {
					rpcTunnelServer.Lock()
					if rpcTunnelServer.ln == ln {
						delete(rpcTunnelServer.active, c)
					}
					rpcTunnelServer.Unlock()
				}()
				defer c.Close()
				tc, ok := c.(*tls.Conn)
				if !ok {
					return
				}
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				err := tc.HandshakeContext(ctx)
				cancel()
				if err != nil {
					return
				}
				// Nie otwieraj połączenia do rpc-servera przed uwierzytelnieniem klienta.
				rpcTunnelServer.Lock()
				current := rpcTunnelServer.ln == ln && rpcTunnelServer.key == clusterKeyForTLS()
				rpcTunnelServer.Unlock()
				if !current {
					return
				}
				s, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", rpcPort), 5*time.Second)
				if err != nil {
					return
				}
				defer s.Close()
				noDelay(s)
				pipe(c, s)
			}(c)
		}
	}()
	return nil
}

// rpcTunnelReady sprawdza aktualny nasłuch i klucz, a nie gotowość procesu llama.cpp.
func rpcTunnelReady() bool {
	rpcTunnelServer.Lock()
	defer rpcTunnelServer.Unlock()
	return rpcTunnelServer.ln != nil && rpcTunnelServer.key == clusterKeyForTLS()
}

func noDelay(c net.Conn) {
	if t, ok := c.(*net.TCPConn); ok {
		t.SetNoDelay(true)
	}
}

func pipe(a, b net.Conn) {
	done := make(chan error, 2)
	transfer := func(dst, src net.Conn) {
		_, err := io.Copy(dst, src)
		if err == nil {
			if cw, ok := dst.(interface{ CloseWrite() error }); ok {
				err = cw.CloseWrite()
			} else {
				err = errors.New("connection does not support half-close")
			}
		}
		done <- err
	}
	go transfer(a, b)
	go transfer(b, a)
	// Prawidłowy EOF zamyka tylko kierunek zapisu; druga strona może jeszcze odpowiadać.
	// Błąd przerywa oba kierunki i odblokowuje drugą goroutine.
	if err := <-done; err != nil {
		abortRPCConn(a)
		abortRPCConn(b)
	}
	if err := <-done; err != nil {
		abortRPCConn(a)
		abortRPCConn(b)
	}
}

// ---------- pomocnicze ----------

// quietLog – błędy uzgadniania TLS (np. przeglądarka z ostrzeżeniem o certyfikacie) bez szumu w dzienniku.
func quietLog() *log.Logger { return log.New(io.Discard, "", 0) }

// handleCACert – certyfikat CA roju do zainstalowania (panel przez HTTPS bez ostrzeżeń).
func (a *App) handleCACert(w http.ResponseWriter, r *http.Request) {
	p, err := clusterPKI(a.cfg.Snapshot().ClusterKey)
	if err != nil {
		httpErr(w, 503, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/x-x509-ca-cert")
	w.Header().Set("Content-Disposition", `attachment; filename="iamtheswarm-ca.crt"`)
	w.Write(p.caPEM())
}

// securityLoop – klucz roju, ustawienia szyfrowania i znane urządzenia → warstwa TLS.
func (a *App) securityLoop() {
	for {
		a.applySecurity()
		time.Sleep(2 * time.Second)
	}
}

func (a *App) applySecurity() {
	cfg := a.cfg.Snapshot()
	setClusterKeyForTLS(cfg.ClusterKey)
	var on, rpc bool
	a.cl.View(func(s *State) {
		on = s.Settings.Transport != "plain"
		rpc = s.Settings.TransportRPC != "plain"
		for _, n := range s.Nodes {
			notePeer(n.HTTP)
		}
	})
	if cfg.SetupDone {
		encOn.Store(on)
		encRPC.Store(on && rpc)
	}
}

// tlsCall – wywołanie innego urządzenia zawsze przez TLS (dołączanie: klucz nie idzie jawnie);
// jeśli urządzenie nie ma portu szyfrowanego (starsza wersja), a wolno – zwykłe HTTP.
func tlsCall(addr, path, key string, in, out any, timeout time.Duration, allowPlain bool) error {
	notePeer(addr)
	host, p, err := net.SplitHostPort(addr)
	if err == nil {
		var pk *swarmPKI
		if pk, err = clusterPKI(key); err != nil {
			return err
		}
		port, _ := strconv.Atoi(p)
		t := http.DefaultTransport.(*http.Transport).Clone()
		t.TLSClientConfig = pk.clientTLS()
		cl := &http.Client{Transport: t, Timeout: timeout}
		var body []byte
		body, err = json.Marshal(in)
		if err != nil {
			return err
		}
		req, _ := http.NewRequest("POST", "https://"+net.JoinHostPort(host, strconv.Itoa(tlsPortFor(port)))+path, bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		if os.Getenv("SWARM_TEST") == "1" {
			req.Header.Set("X-Swarm-From", selfHTTP())
		}
		var resp *http.Response
		resp, err = cl.Do(req)
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode >= 300 {
				var e struct {
					Error struct{ Message string }
				}
				json.NewDecoder(resp.Body).Decode(&e)
				return fmt.Errorf("%s", firstNonEmpty(e.Error.Message, resp.Status))
			}
			if out != nil {
				return json.NewDecoder(resp.Body).Decode(out)
			}
			return nil
		}
		if !allowPlain || !isConnRefused(err) {
			return err
		}
	}
	return callJSON(context.Background(), "POST", "http://"+addr+path, key, in, out, timeout)
}

func isConnRefused(err error) bool {
	s := err.Error()
	return strings.Contains(s, "refused") || strings.Contains(s, "odmow") || strings.Contains(s, "actively refused")
}

// fromThisDevice – żądanie z tego samego urządzenia (127.0.0.1), nie z sieci.
// W trybie testowym kilka „urządzeń” działa na jednym komputerze – rozróżniamy je nagłówkiem.
func fromThisDevice(r *http.Request) bool {
	if !isLocalRequest(r) {
		return false
	}
	if os.Getenv("SWARM_TEST") == "1" {
		f := r.Header.Get("X-Swarm-From")
		return f == "" || f == selfHTTP()
	}
	return true
}

func knownPeerAddr(host string) bool {
	_, p, err := net.SplitHostPort(host)
	if err != nil {
		return false
	}
	_, ok := peerPorts.Load(p)
	return ok
}
