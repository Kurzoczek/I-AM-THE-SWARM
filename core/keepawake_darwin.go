//go:build darwin

package main

import (
	"os"
	"os/exec"
	"strconv"
)

var awakeCmd *exec.Cmd

func startAwake() error {
	// -i: no idle sleep; -w: caffeinate ends by itself when this process ends
	cmd := exec.Command("caffeinate", "-i", "-w", strconv.Itoa(os.Getpid()))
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
