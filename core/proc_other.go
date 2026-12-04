//go:build !windows

package main

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

func hideWindow(cmd *exec.Cmd) {}

// detach – własna grupa procesów: Ctrl+C w terminalu i zakończenie rdzenia nie zamykają silnika.
func detach(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func processAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}

// procIs – czy proces to wskazany program (Linux/Android: /proc; gdzie indziej – zakładamy, że tak).
func procIs(pid int, exe string) bool {
	if exe == "" {
		return true
	}
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cmdline")
	if err != nil {
		return runtime.GOOS != "linux" && runtime.GOOS != "android"
	}
	cl := strings.ReplaceAll(string(b), "\x00", " ")
	// na Androidzie programy są w aplikacji jako lib*.so (libllama_server.so, librpc_server.so)
	return strings.Contains(cl, exe) || strings.Contains(cl, strings.ReplaceAll(exe, "-", "_"))
}
