//go:build linux

package main

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

var awakeCmd *exec.Cmd

func startAwake() error {
	if os.Getenv("SWARM_SHELL") == "android" {
		return nil // Android: the app's foreground service holds the wake lock
	}
	inhibit, err := exec.LookPath("systemd-inhibit")
	if err != nil {
		return errors.New("brak systemd-inhibit")
	}
	cmd := exec.Command(inhibit, "--what=sleep:idle", "--who=I am THE SWARM", "--why=Swarm jobs and models", "--mode=block", "sleep", "infinity")
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL} // ends with the app
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	awakeCmd = cmd
	return nil
}

func stopAwake() {
	if awakeCmd != nil && awakeCmd.Process != nil {
		awakeCmd.Process.Kill()
	}
	awakeCmd = nil
}
