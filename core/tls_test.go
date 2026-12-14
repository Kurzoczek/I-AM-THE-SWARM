package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net"
	"syscall"
	"testing"
	"time"
)

// Rezerwacja obejmuje oba porty; ponawiamy wyłącznie nieudaną rezerwację,
// nigdy nie powtarzamy nieudanego transferu danych.
func rpcTestAddrInUse(err error) bool {
	return errors.Is(err, syscall.EADDRINUSE) || errors.Is(err, syscall.Errno(10048))
}

func listenRPCTestPair(t *testing.T) net.Listener {
	t.Helper()
	oldKey := clusterKeyForTLS()
	if err := ensureRPCTunnelServer(false, 0); err != nil {
		t.Fatal(err)
	}
	setClusterKeyForTLS("swarm-test-key-1234")
	t.Cleanup(func() { setClusterKeyForTLS(oldKey) })
	for i := 0; i < 128; i++ {
		// Choose a test-only pair below the usual Windows dynamic-port range.
		// The actual bind, not the random choice, proves the port is available.
		port := 20000 + rand.Intn(10000)
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			if rpcTestAddrInUse(err) {
				t.Logf("RPC test setup: backend port %d occupied, selecting another pair", port)
				continue
			}
			t.Fatal(err)
		}
		err = ensureRPCTunnelServer(true, port)
		if err == nil {
			t.Cleanup(func() { ln.Close() })
			t.Cleanup(func() {
				if err := ensureRPCTunnelServer(false, 0); err != nil {
					t.Error(err)
				}
			})
			return ln
		}
		ln.Close()
		if !rpcTestAddrInUse(err) {
			t.Fatal(err)
		}
		t.Logf("RPC test setup: port %d occupied, selecting another pair", port+1)
	}
	t.Fatal("unable to allocate RPC port pair")
	return nil
}

// Każdy test używa jednej rzeczywistej sesji TCP -> mTLS -> TCP.
func rpcTestConnection(t *testing.T, handler func(net.Conn) error) (net.Conn, <-chan error) {
	t.Helper()
	echo := listenRPCTestPair(t)
	done := make(chan error, 1)
	go func() {
		defer close(done)
		c, err := echo.Accept()
		if err != nil {
			done <- err
			return
		}
		defer c.Close()
		if err := c.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
			done <- err
			return
		}
		done <- handler(c)
	}()
	// Zamknij listener również przy błędzie przed połączeniem i zaczekaj na serwer testowy.
	t.Cleanup(func() {
		echo.Close()
		select {
		case <-done:
		case <-time.After(11 * time.Second):
			t.Error("RPC test backend did not stop")
		}
	})
	port := echo.Addr().(*net.TCPAddr).Port
	remote := fmt.Sprintf("127.0.0.1:%d", port)
	local, err := tunnels.get(remote)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { tunnels.close(remote) })
	c, err := net.DialTimeout("tcp", local, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	if err := c.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return c, done
}

func TestRPCTunnel(t *testing.T) {
	c, done := rpcTestConnection(t, func(c net.Conn) error {
		line, err := bufio.NewReader(c).ReadString('\n')
		if err != nil {
			return err
		}
		_, err = fmt.Fprint(c, "echo:"+line)
		return err
	})
	if _, err := fmt.Fprint(c, "tensor\n"); err != nil {
		t.Fatal(err)
	}
	got, err := bufio.NewReader(c).ReadString('\n')
	if err != nil || got != "echo:tensor\n" {
		t.Fatalf("tunel zwrócił %q (err=%v)", got, err)
	}
	// Sprawdź również wynik rzeczywistej operacji backendu.
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestRPCHalfClose(t *testing.T) {
	payload := bytes.Repeat([]byte("tensor-data\x00"), 32768)
	c, done := rpcTestConnection(t, func(c net.Conn) error {
		got, err := io.ReadAll(io.LimitReader(c, int64(len(payload)+1)))
		if err != nil {
			return err
		}
		if !bytes.Equal(got, payload) {
			return fmt.Errorf("backend got %d bytes, expected %d", len(got), len(payload))
		}
		_, err = c.Write(got)
		return err
	})
	if _, err := io.Copy(c, bytes.NewReader(payload)); err != nil {
		t.Fatal(err)
	}
	if err := c.(*net.TCPConn).CloseWrite(); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(io.LimitReader(c, int64(len(payload)+1)))
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("half-close: got %d bytes, expected %d (err=%v)", len(got), len(payload), err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestRPCOccupiedTLSPort(t *testing.T) {
	oldKey := clusterKeyForTLS()
	t.Cleanup(func() { setClusterKeyForTLS(oldKey) })
	setClusterKeyForTLS("swarm-test-key-1234")
	if err := ensureRPCTunnelServer(false, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ensureRPCTunnelServer(false, 0) })
	blocker, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Close()
	port := blocker.Addr().(*net.TCPAddr).Port
	if err := ensureRPCTunnelServer(true, port-1); !rpcTestAddrInUse(err) {
		t.Fatalf("expected occupied TLS port error, got %v", err)
	}
	if rpcTunnelReady() {
		t.Fatal("RPC reported ready after failed TLS bind")
	}
}

func TestRPCEncryptionFailsClosed(t *testing.T) {
	oldRPC := encRPC.Load()
	t.Cleanup(func() { encRPC.Store(oldRPC) })
	encRPC.Store(true)
	for _, endpoint := range []string{"invalid-endpoint", "127.0.0.1:65535", "127.0.0.1:0", ":1234"} {
		mapped, err := mapRPC([]string{endpoint})
		if err == nil || len(mapped) != 0 {
			t.Fatalf("encrypted RPC accepted invalid endpoint %q: %v, %v", endpoint, mapped, err)
		}
	}
}

func TestRPCRejectsUnauthenticated(t *testing.T) {
	backend := listenRPCTestPair(t).(*net.TCPListener)
	port := backend.Addr().(*net.TCPAddr).Port
	c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port+1), 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if err := c.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprint(c, "NOT-TLS\n"); err != nil {
		t.Fatal(err)
	}
	_, err = io.Copy(io.Discard, c)
	if ne, ok := err.(net.Error); ok && ne.Timeout() {
		t.Fatal("unauthenticated connection was not terminated")
	}
	if err := backend.SetDeadline(time.Now().Add(100 * time.Millisecond)); err != nil {
		t.Fatal(err)
	}
	unexpected, err := backend.Accept()
	if err == nil {
		unexpected.Close()
		t.Fatal("unauthenticated client reached backend")
	}
	if ne, ok := err.(net.Error); !ok || !ne.Timeout() {
		t.Fatalf("expected backend accept timeout, got %v", err)
	}
}

// Ten sam klucz roju → ten sam urząd certyfikacji na każdym urządzeniu.
func TestDeterministicCA(t *testing.T) {
	a, _ := clusterPKI("swarm-abc")
	pkiMu.Lock()
	delete(pkiCache, "swarm-abc")
	pkiMu.Unlock()
	b, _ := clusterPKI("swarm-abc")
	if !a.caKey.PublicKey.Equal(&b.caKey.PublicKey) {
		t.Fatal("różne klucze CA dla tego samego klucza roju")
	}
	leaf, _ := a.issue(nil, "x")
	if err := b.verifyPeer(leaf.Certificate, nil); err != nil {
		t.Fatal(err)
	}
	c, _ := clusterPKI("swarm-inny")
	if err := c.verifyPeer(leaf.Certificate, nil); err == nil {
		t.Fatal("certyfikat innego roju został przyjęty")
	}
}

func TestPBKDF2(t *testing.T) {
	// wektor testowy RFC 7914 (PBKDF2-HMAC-SHA256, P="passwd", S="salt", c=1)
	got := fmt.Sprintf("%x", pbkdf2([]byte("passwd"), []byte("salt"), 1))
	if got != "55ac046e56e3089fec1691c22544b605f94185216dde0465e68b9d57c20dacbc" {
		t.Fatal(got)
	}
	u := &User{}
	u.Salt, u.Hash, u.Iter = hashPassword("tajne-hasło")
	if !u.check("tajne-hasło") || u.check("zle") {
		t.Fatal("sprawdzanie hasła")
	}
}
