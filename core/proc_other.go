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
	if err != nil && err != syscall.EPERM {
		return false
	}
	// proces-zombie (zakończony, czeka na odebranie przez rodzica) nie działa
	if b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat"); err == nil {
		if i := strings.LastIndexByte(string(b), ')'); i > 0 && i+2 < len(b) && b[i+2] == 'Z' {
			return false
		}
	}
	return true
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

// killedBySystem – proces zakończony sygnałem SIGKILL (Linux: brak pamięci – OOM killer;
// Android: zamykanie aplikacji w tle; macOS: jetsam), a nie zwykłym błędem programu.
func killedBySystem(err error) bool {
	ee, ok := err.(*exec.ExitError)
	if !ok {
		return false
	}
	ws, ok := ee.Sys().(syscall.WaitStatus)
	return ok && ws.Signaled() && ws.Signal() == syscall.SIGKILL
}

// procReadBytes – ile bajtów proces przeczytał (z dysku albo przez odczyt plików); 0 – nie wiadomo.
// Wczytywanie modelu przez mmap liczy się w read_bytes (odczyt z dysku), zwykły odczyt w rchar.
func procReadBytes(pid int) int64 {
	if pid <= 0 {
		return 0
	}
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/io")
	if err != nil {
		return 0
	}
	var rchar, rb int64
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) != 2 {
			continue
		}
		v, _ := strconv.ParseInt(f[1], 10, 64)
		switch f[0] {
		case "rchar:":
			rchar = v
		case "read_bytes:":
			rb = v
		}
	}
	if rb > rchar {
		return rb
	}
	return rchar
}
