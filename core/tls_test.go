package main

import (
	"bufio"
	"fmt"
	"net"
	"testing"
)

// Tunel RPC: połączenie przez TLS z certyfikatami roju dociera do lokalnego „rpc-server”.
func TestRPCTunnel(t *testing.T) {
	setClusterKeyForTLS("swarm-test-key-1234")
	echo, _ := net.Listen("tcp", "127.0.0.1:0")
	go func() {
		for {
			c, err := echo.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				l, _ := bufio.NewReader(c).ReadString('\n')
				fmt.Fprint(c, "echo:"+l)
			}(c)
		}
	}()
	port := echo.Addr().(*net.TCPAddr).Port
	ensureRPCTunnelServer(true, port)
	defer ensureRPCTunnelServer(false, port)
	local, err := tunnels.get(fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Fatal(err)
	}
	c, err := net.Dial("tcp", local)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	fmt.Fprint(c, "tensor\n")
	got, _ := bufio.NewReader(c).ReadString('\n')
	if got != "echo:tensor\n" {
		t.Fatalf("tunel zwrócił %q", got)
	}
}

// Ten sam klucz roju → ten sam urząd certyfikacji na każdym urządzeniu.
func TestDeterministicCA(t *testing.T) {
	a, _ := clusterPKI("swarm-abc")
	delete(pkiCache, "swarm-abc")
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
