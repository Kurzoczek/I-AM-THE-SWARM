//go:build windows

package main

import (
	"runtime"
	"syscall"
)

const (
	esContinuous     = 0x80000000
	esSystemRequired = 0x00000001
)

var awakeStop chan struct{}

// The execution state belongs to a thread, so one locked thread sets it and clears it.
func startAwake() error {
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("SetThreadExecutionState")
	if err := proc.Find(); err != nil {
		return err
	}
	stop := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		proc.Call(uintptr(esContinuous | esSystemRequired))
		<-stop
		proc.Call(uintptr(esContinuous))
	}()
	awakeStop = stop
	return nil
}

func stopAwake() {
	if awakeStop != nil {
		close(awakeStop)
		awakeStop = nil
	}
}
