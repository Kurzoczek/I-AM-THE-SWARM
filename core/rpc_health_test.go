package main

import (
	"net"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
)

func TestRPCSettingsValidation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SWARM_RPC_SERVER", os.Args[0])
	for _, p := range []string{"127.0.0.1", "192.168.1.3", "::1", "http://localhost:50052", "localhost:50052", dir, filepath.Join(dir, "missing.exe")} {
		if validateRPCConfig(&LlamaConfig{RPCPath: p}) == nil {
			t.Errorf("accepted %q", p)
		}
	}
	for _, p := range []string{"", "@wbudowany", os.Args[0]} {
		if err := validateRPCConfig(&LlamaConfig{RPCPath: p}); err != nil {
			t.Fatal(err)
		}
	}
	for _, port := range []int{-1, 65535, 65536} {
		if validateRPCConfig(&LlamaConfig{RPCPort: port}) == nil {
			t.Errorf("accepted port %d", port)
		}
	}
}
func TestRPCDiscovery(t *testing.T) {
	t.Setenv("SWARM_RPC_SERVER", "")
	t.Setenv("SWARM_LLAMA_SERVER", "")
	dir := filepath.Join(t.TempDir(), "Ścieżka ze spacją", "llama")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	ext := ""
	if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	for _, name := range []string{"ggml-rpc-server", "llama-server"} {
		if err := os.WriteFile(filepath.Join(dir, name+ext), []byte("fixture"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	detectEngineDirs([]string{t.TempDir(), dir})
	if os.Getenv("SWARM_RPC_SERVER") != filepath.Join(dir, "ggml-rpc-server"+ext) || os.Getenv("SWARM_LLAMA_SERVER") != filepath.Join(dir, "llama-server"+ext) {
		t.Fatal("missing installation")
	}
}
func TestRPCAndroidFallback(t *testing.T) {
	t.Setenv("SWARM_TEST", "1")
	t.Setenv("SWARM_LOOPBACK", "1")
	old := clusterKeyForTLS()
	setClusterKeyForTLS("test-rpc-pair")
	t.Cleanup(func() { ensureRPCTunnelServer(false, 0); setClusterKeyForTLS(old) })
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	busy := ln.Addr().(*net.TCPAddr).Port
	for _, p := range []int{busy, busy - 1} {
		if p >= 65535 {
			continue
		}
		if _, why, err := selectRPCPort(p, "127.0.0.1", true, false); err == nil || why != "busy" {
			t.Fatalf("expected conflict %d: %s %v", p, why, err)
		}
		actual, _, err := selectRPCPort(p, "127.0.0.1", true, true)
		if err != nil || actual == p || !rpcTunnelReady() {
			t.Fatalf("fallback %d: %v", actual, err)
		}
		ensureRPCTunnelServer(false, 0)
	}
}
func TestRPCMissingFileBackoff(t *testing.T) {
	b := &Backend{cfg: &Config{mu: &sync.Mutex{}, Llama: LlamaConfig{RPCPath: "192.168.1.2", ShareRAM: true, RPCPort: 50052}}}
	b.EnsureRPC(true)
	first := b.rpcFailAt
	b.EnsureRPC(true)
	if first.IsZero() || b.rpcFailAt != first || b.rpcIssue != "path" || b.RPCRunning() {
		t.Fatal("missing path not suppressed")
	}
	b.EnsureRPC(false)
	if !b.rpcFailAt.IsZero() {
		t.Fatal("reset failed")
	}
}
func TestRPCReadyAfterListen(t *testing.T) {
	old := encRPC.Load()
	encRPC.Store(false)
	defer encRPC.Store(old)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	proc := new(os.Process)
	b := &Backend{rpcPort: ln.Addr().(*net.TCPAddr).Port, rpcProc: proc}
	if b.RPCRunning() {
		t.Fatal("reported before probe")
	}
	b.watchRPCStart(proc, b.rpcPort)
	if !b.RPCRunning() {
		t.Fatal("not ready")
	}
	b.rpcProc = nil
	if b.RPCRunning() {
		t.Fatal("false positive after exit")
	}
}
