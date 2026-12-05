//go:build linux

package main

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func keepScreenAwake(cfg Config) {
	if !cfg.KeepScreenOn || os.Getenv("SWARM_KEEP_AWAKE") == "1" || os.Getenv("SWARM_SHELL") == "android" {
		return
	}
	inhibit, err := exec.LookPath("systemd-inhibit")
	if err != nil {
		return
	}
	args := append([]string{"--what=sleep", "--who=I am THE SWARM", "--why=Swarm workloads and model tasks", "--", os.Args[0]}, os.Args[1:]...)
	cmd := exec.Command(inhibit, args...)
	cmd.Env = append(os.Environ(), "SWARM_KEEP_AWAKE=1")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if cmd.Run() == nil {
		os.Exit(0)
	}
}

func sysMemory() (total, avail uint64) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 2 {
			continue
		}
		v, _ := strconv.ParseUint(fields[1], 10, 64)
		switch fields[0] {
		case "MemTotal:":
			total = v * 1024
		case "MemAvailable:":
			avail = v * 1024
		}
	}
	return
}

func sysCPUSample() (cpuSample, bool) {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return cpuSample{}, false // Android 8+ często blokuje /proc/stat
	}
	line := strings.SplitN(string(b), "\n", 2)[0]
	f := strings.Fields(line)
	if len(f) < 5 || f[0] != "cpu" {
		return cpuSample{}, false
	}
	var s cpuSample
	for i, x := range f[1:] {
		v, _ := strconv.ParseUint(x, 10, 64)
		s.total += v
		if i == 3 || i == 4 { // idle + iowait
			s.idle += v
		}
	}
	return s, true
}

func sysBattery() (int, bool, float64) {
	// 1) sysfs (Linux, część Androidów)
	matches, _ := filepath.Glob("/sys/class/power_supply/*")
	for _, m := range matches {
		t, _ := os.ReadFile(filepath.Join(m, "type"))
		if strings.TrimSpace(string(t)) != "Battery" {
			continue
		}
		c, err := os.ReadFile(filepath.Join(m, "capacity"))
		if err != nil {
			continue
		}
		st, _ := os.ReadFile(filepath.Join(m, "status"))
		s := strings.TrimSpace(string(st))
		temp := -1.0
		if tb, err := os.ReadFile(filepath.Join(m, "temp")); err == nil {
			temp = float64(atoiSafe(string(tb))) / 10
		}
		charging := s == "Charging" || s == "Full"
		if !charging {
			// zasilacz podłączony, ale bateria nie ładuje (np. limit 80%)
			acs, _ := filepath.Glob("/sys/class/power_supply/*/online")
			for _, a := range acs {
				if strings.TrimSpace(readStr(a)) == "1" && !strings.Contains(a, filepath.Base(m)) {
					charging = true
				}
			}
		}
		return atoiSafe(string(c)), charging, temp
	}
	// 2) Termux:API
	if isAndroid() {
		if p, ch, t, ok := termuxBattery(); ok {
			return p, ch, t
		}
		return 50, false, -1 // telefon bez dostępu do danych baterii – zakładamy „na baterii”
	}
	return -1, true, -1
}

func readStr(p string) string { b, _ := os.ReadFile(p); return string(b) }

func sysTemp() float64 {
	max := -1.0
	zones, _ := filepath.Glob("/sys/class/thermal/thermal_zone*/temp")
	for _, z := range zones {
		v := float64(atoiSafe(readStr(z))) / 1000
		if v > max && v < 150 {
			max = v
		}
	}
	return max
}

func sysWifi() (int, int) {
	b, err := os.ReadFile("/proc/net/wireless")
	if err == nil {
		lines := strings.Split(string(b), "\n")
		for _, l := range lines[2:] {
			f := strings.Fields(l)
			if len(f) >= 4 {
				lvl := strings.TrimSuffix(f[3], ".")
				if v, err := strconv.ParseFloat(lvl, 64); err == nil && v < 0 {
					return rssiToPercent(int(v)), 0
				}
				q := strings.TrimSuffix(f[2], ".")
				if v, err := strconv.ParseFloat(q, 64); err == nil {
					return int(v * 100 / 70), 0
				}
			}
		}
	}
	if isAndroid() {
		if p, mbps, ok := termuxWifi(); ok {
			return p, mbps
		}
	}
	return -1, 0
}

func sysDiskFree(path string) uint64 {
	os.MkdirAll(path, 0o755)
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0
	}
	return st.Bavail * uint64(st.Bsize)
}

func sysDiskTotal(path string) uint64 {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0
	}
	return st.Blocks * uint64(st.Bsize)
}

// sysSwap – wolny i całkowity swap (Linux, Android: także zram).
func sysSwap() (free, total uint64) {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, 0
	}
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) < 2 {
			continue
		}
		v, _ := strconv.ParseUint(f[1], 10, 64)
		switch f[0] {
		case "SwapTotal:":
			total = v * 1024
		case "SwapFree:":
			free = v * 1024
		}
	}
	return
}
