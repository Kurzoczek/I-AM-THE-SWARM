//go:build windows

package main

import (
	"os/exec"
	"syscall"
)

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

// detach – Windows: procesy zostają w obiekcie zadania aplikacji (zamykane razem z aplikacją),
// ale nie giną, gdy sam rdzeń uruchamia się ponownie.
func detach(cmd *exec.Cmd) {}

func processAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	h, err := syscall.OpenProcess(0x1000, false, uint32(pid)) // PROCESS_QUERY_LIMITED_INFORMATION
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(h)
	var code uint32
	if syscall.GetExitCodeProcess(h, &code) != nil {
		return false
	}
	return code == 259 // STILL_ACTIVE
}

func procIs(pid int, exe string) bool { return true }

// killedBySystem – proces zakończony z powodu braku pamięci (STATUS_NO_MEMORY, przekroczony limit pamięci).
func killedBySystem(err error) bool {
	ee, ok := err.(*exec.ExitError)
	if !ok {
		return false
	}
	switch uint32(ee.ExitCode()) {
	case 0xC0000017, 0xC000012D, 0xC000009A:
		return true
	}
	return false
}

// procReadBytes – Windows: nie liczymy (czas wczytywania jest pokazywany bez procentów).
func procReadBytes(pid int) int64 { return 0 }
