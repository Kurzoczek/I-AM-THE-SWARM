package main

import (
	"strconv"
	"strings"
	"time"
)

// Linux /proc/<pid>/stat: utime and stime are fields 14/15, starttime is
// field 22. comm may contain spaces and closing parentheses.
func processClock(raw string) (string, time.Duration, bool) {
	end := strings.LastIndexByte(raw, ')')
	if end < 0 {
		return "", 0, false
	}
	fields := strings.Fields(raw[end+1:])
	if len(fields) < 20 {
		return "", 0, false
	}
	user, e1 := strconv.ParseUint(fields[11], 10, 64)
	system, e2 := strconv.ParseUint(fields[12], 10, 64)
	if e1 != nil || e2 != nil {
		return "", 0, false
	}
	return fields[19], time.Duration(user+system) * (time.Second / 100), true
}

func parseHostCPU(raw, platform string) (cpuSample, bool) {
	switch platform {
	case "freebsd":
		// user, nice, system, interrupt, idle (kern.cp_time)
		fields := strings.Fields(raw)
		if len(fields) != 5 {
			return cpuSample{}, false
		}
		var s cpuSample
		for i, field := range fields {
			n, err := strconv.ParseUint(field, 10, 64)
			if err != nil {
				return cpuSample{}, false
			}
			s.total += n
			if i == 4 {
				s.idle = n
			}
		}
		return s, s.total > 0
	case "darwin":
		var pct float64
		count := 0
		for _, line := range strings.Split(raw, "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), "CPU usage:") {
				continue
			}
			fields := strings.Fields(line)
			n := len(fields)
			if n < 4 || fields[n-1] != "idle" || !strings.HasSuffix(fields[n-2], "%") {
				continue
			}
			idle, err := strconv.ParseFloat(strings.TrimSuffix(fields[n-2], "%"), 64)
			if err == nil && idle >= 0 && idle <= 100 {
				pct = 100 - idle
				count++
			}
		}
		return cpuSample{direct: true, percent: pct}, count >= 2
	}
	return cpuSample{}, false
}
