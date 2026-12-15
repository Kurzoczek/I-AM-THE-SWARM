//go:build !linux && !windows

package main

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"syscall"
	"time"
)

func swarmCPUSample(*Backend) (processSample, bool) {
	var usage syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &usage) != nil {
		return processSample{}, false
	}
	return processSample{at: time.Now(), clocks: map[string]time.Duration{"core": time.Duration(usage.Utime.Nano() + usage.Stime.Nano())}}, true
}

// top needs two reports to measure an interval. Keep the subprocess out of
// the heartbeat and reuse a recent result between successive UI requests.
var hostCPU struct {
	sync.Mutex
	started, received time.Time
	running           bool
	sample            cpuSample
}

func sysCPUSample() (cpuSample, bool) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "freebsd" {
		return cpuSample{}, false
	}
	hostCPU.Lock()
	defer hostCPU.Unlock()
	if !hostCPU.running && time.Since(hostCPU.started) >= 3*time.Second {
		hostCPU.started = time.Now()
		hostCPU.running = true
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			defer cancel()
			var cmd *exec.Cmd
			if runtime.GOOS == "darwin" {
				cmd = exec.CommandContext(ctx, "/usr/bin/top", "-l", "2", "-s", "1", "-n", "0")
			} else {
				cmd = exec.CommandContext(ctx, "/sbin/sysctl", "-n", "kern.cp_time")
			}
			cmd.Env = append(os.Environ(), "LC_ALL=C")
			buf, err := cmd.Output()
			sample, valid := parseHostCPU(string(buf), runtime.GOOS)
			hostCPU.Lock()
			defer hostCPU.Unlock()
			if err == nil && valid {
				hostCPU.sample = sample
				hostCPU.received = time.Now()
			}
			hostCPU.running = false
		}()
	}
	return hostCPU.sample, time.Since(hostCPU.received) < 12*time.Second
}
