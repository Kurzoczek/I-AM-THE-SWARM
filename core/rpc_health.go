package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

// A custom path is authoritative. Never substitute a bundled server for an invalid path.
func rpcExecutable(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" || path == "@wbudowany" {
		path = os.Getenv("SWARM_RPC_SERVER")
		if path == "" {
			return "", errors.New("Nie wykryto programu rpc-server")
		}
	}
	if net.ParseIP(strings.Trim(path, "[]")) != nil || strings.Contains(path, "://") || strings.HasPrefix(path, `\\`) || strings.HasPrefix(path, "//") {
		return "", errors.New("Ścieżka RPC musi wskazywać lokalny program, nie adres sieciowy")
	}
	if filepath.Base(path) == path {
		var err error
		path, err = exec.LookPath(path)
		if err != nil {
			return "", errors.New("Nie znaleziono programu rpc-server")
		}
	}
	if !filepath.IsAbs(path) {
		return "", errors.New("Podaj pełną ścieżkę programu rpc-server")
	}
	if !engineExecutable(path) {
		return "", errors.New("Brak pliku wykonywalnego RPC lub uprawnień do uruchomienia")
	}
	return path, nil
}

func engineExecutable(path string) bool {
	fi, err := os.Stat(path)
	if err != nil || !fi.Mode().IsRegular() {
		return false
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Ext(path), ".exe")
	}
	return fi.Mode().Perm()&0111 != 0
}

func validateRPCConfig(l *LlamaConfig) error {
	l.RPCPath = strings.TrimSpace(l.RPCPath)
	if l.RPCPort == 0 {
		l.RPCPort = 50052
	}
	if l.RPCPort < 1 || l.RPCPort > 65534 {
		return errors.New("Port RPC musi należeć do zakresu 1–65534")
	}
	if l.RPCPath != "" && l.RPCPath != "@wbudowany" {
		_, err := rpcExecutable(l.RPCPath)
		return err
	}
	return nil
}

// Only the process-local port changes on Android. Keep the preferred port in settings.
func selectRPCPort(preferred int, bind string, encrypted, android bool) (int, string, error) {
	if preferred < 1 || preferred > 65534 {
		return 0, "port", errors.New("invalid RPC port")
	}
	var last error
	var reason string
	for i := 0; i < 17; i++ {
		port := preferred
		if i > 0 {
			port = 27460 + 2*(i-1)
			if port == preferred {
				continue
			}
		}
		// Don't point a newly created TLS tunnel at an existing local service.
		ln, err := net.Listen("tcp", net.JoinHostPort(bind, fmt.Sprint(port)))
		reason = "port"
		if err == nil {
			reason = "tls"
			err = ensureRPCTunnelServer(encrypted, port)
			ln.Close()
			if err == nil {
				return port, "", nil
			}
		}
		last = err
		// Windows can return WSAEACCES for a port held with exclusive access.
		exclusive := runtime.GOOS == "windows" && errors.Is(err, syscall.Errno(10013))
		if !exclusive && !errors.Is(err, syscall.EADDRINUSE) && !errors.Is(err, syscall.Errno(10048)) {
			break
		}
		reason = "busy"
		if !android {
			break
		}
	}
	return 0, reason, last
}

func (b *Backend) stopRPCLocked() {
	if b.rpcProc != nil {
		p := b.rpcProc
		b.rpcProc = nil
		p.Kill()
	}
	b.rpcReady = false
	b.rpcPort = 0
	ensureRPCTunnelServer(false, 0)
}

func (b *Backend) rpcFailureLocked(reason string, err error) {
	b.stopRPCLocked()
	b.rpcIssue = reason
	b.rpcFailAt = time.Now()
	logf("RPC [%s]: %v", reason, err)
}

// Probe once per startup, not once per refresh. The process watcher handles later exits.
func (b *Backend) watchRPCStart(p *os.Process, port int) {
	deadline := time.Now().Add(12 * time.Second)
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	for {
		time.Sleep(150 * time.Millisecond)
		b.mu.Lock()
		if b.rpcProc != p {
			b.mu.Unlock()
			return
		}
		b.mu.Unlock()
		c, err := net.DialTimeout("tcp", addr, 300*time.Millisecond)
		if err == nil {
			c.Close()
		}
		b.mu.Lock()
		if b.rpcProc != p {
			b.mu.Unlock()
			return
		}
		if err == nil {
			b.rpcReady = true
			b.rpcIssue = ""
			logf("RPC gotowy na porcie %d", port)
			b.mu.Unlock()
			return
		}
		if time.Now().After(deadline) {
			b.rpcFailureLocked("timeout", err)
			b.mu.Unlock()
			return
		}
		b.mu.Unlock()
	}
}

func (b *Backend) rpcStatus() (int, string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.rpcProc == nil {
		return 0, b.rpcIssue
	}
	if !b.rpcReady {
		return 0, "starting"
	}
	if encRPC.Load() && !rpcTunnelReady() {
		return 0, "tls"
	}
	return b.rpcPort, ""
}

func (b *Backend) rpcEndpointLocked(cfg Config) string {
	if b.rpcPort != 0 {
		cfg.Llama.RPCPort = b.rpcPort
	}
	return rpcEndpoint(cfg)
}
