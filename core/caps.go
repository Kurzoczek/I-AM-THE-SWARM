package main

import (
	"os/exec"
	"sync"
	"time"
)

// Programs used by AI tools; their presence is reported to the coordinator.
var capBinaries = []string{"git", "ffmpeg", "python", "python3", "whisper-cli"}

func detectCaps() []string {
	var out []string
	for _, b := range capBinaries {
		if _, err := exec.LookPath(b); err == nil {
			out = append(out, b)
		}
	}
	return out
}

// capsCache – device capabilities refreshed at most once a minute.
type capsCache struct {
	mu   sync.Mutex
	caps []string
	at   time.Time
}

func (c *capsCache) Get() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Since(c.at) > time.Minute {
		c.caps, c.at = detectCaps(), time.Now()
	}
	return append([]string(nil), c.caps...)
}

// Invalidate – force a refresh on the next Get (e.g. after installing a program).
func (c *capsCache) Invalidate() {
	c.mu.Lock()
	c.at = time.Time{}
	c.mu.Unlock()
}
