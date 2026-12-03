//go:build linux

package main

import (
	"context"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"syscall"
)

// listenUDPShared – port wykrywania może współdzielić kilka procesów (np. dwie instancje
// na jednym komputerze); każdy dostaje kopię rozgłoszenia.
func listenUDPShared(addr string) (net.PacketConn, error) {
	lc := net.ListenConfig{Control: func(network, address string, c syscall.RawConn) error {
		c.Control(func(fd uintptr) {
			syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1)
			syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, 0xf /* SO_REUSEPORT */, 1)
		})
		return nil
	}}
	return lc.ListenPacket(context.Background(), "udp4", addr)
}

// ensureLinger – Linux (.deb, usługa użytkownika systemd): włącza „linger”, żeby rdzeń
// startował razem z komputerem, a nie dopiero po zalogowaniu (np. po zaniku prądu).
func ensureLinger() {
	if isAndroid() || os.Getenv("INVOCATION_ID") == "" { // tylko gdy działamy jako usługa systemd
		return
	}
	u, err := user.Current()
	if err != nil || u.Uid == "0" {
		return
	}
	if _, err := os.Stat(filepath.Join("/var/lib/systemd/linger", u.Username)); err == nil {
		return
	}
	if err := exec.Command("loginctl", "enable-linger", u.Username).Run(); err != nil {
		logf("Nie udało się włączyć startu bez logowania (loginctl enable-linger %s): %v", u.Username, err)
		return
	}
	logf("Włączono start roju razem z komputerem (bez logowania)")
}
