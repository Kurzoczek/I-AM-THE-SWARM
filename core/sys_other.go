//go:build !linux && !windows

package main

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

// macOS i inne – podstawowe odczyty (pełne wsparcie macOS w kolejnym etapie).

func sysMemory() (uint64, uint64) {
	out, err := exec.Command("sysctl", "-n", "hw.memsize").Output()
	if err != nil {
		return 0, 0
	}
	total, _ := strconv.ParseUint(strings.TrimSpace(string(out)), 10, 64)
	vm, err := exec.Command("vm_stat").Output()
	if err != nil {
		return total, total / 2
	}
	var free uint64
	page := uint64(4096)
	for _, l := range strings.Split(string(vm), "\n") {
		if strings.Contains(l, "page size of") {
			f := strings.Fields(l)
			for i, x := range f {
				if x == "of" && i+1 < len(f) {
					page, _ = strconv.ParseUint(f[i+1], 10, 64)
				}
			}
		}
		for _, k := range []string{"Pages free:", "Pages inactive:", "Pages speculative:"} {
			if strings.HasPrefix(l, k) {
				v, _ := strconv.ParseUint(strings.Trim(strings.TrimPrefix(l, k), " ."), 10, 64)
				free += v * page
			}
		}
	}
	return total, free
}

func sysCPUSample() (cpuSample, bool)  { return cpuSample{}, false }
func sysBattery() (int, bool, float64) { return -1, true, -1 }
func sysTemp() float64                 { return -1 }
func sysWifi() (int, int)              { return -1, 0 }

func sysDiskFree(path string) uint64 {
	os.MkdirAll(path, 0o755)
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0
	}
	return uint64(st.Bavail) * uint64(st.Bsize)
}

func sysDiskTotal(path string) uint64 {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0
	}
	return uint64(st.Blocks) * uint64(st.Bsize)
}

// sysSwap – macOS: sysctl vm.swapusage („total = 2048.00M  used = 1024.00M  free = 1024.00M”).
func sysSwap() (free, total uint64) {
	out, err := exec.Command("sysctl", "-n", "vm.swapusage").Output()
	if err != nil {
		return 0, 0
	}
	f := strings.Fields(string(out))
	val := func(key string) uint64 {
		for i := 0; i+2 < len(f); i++ {
			if f[i] == key && f[i+1] == "=" {
				s := f[i+2]
				mul := float64(1)
				switch {
				case strings.HasSuffix(s, "G"):
					mul = 1 << 30
				case strings.HasSuffix(s, "M"):
					mul = 1 << 20
				case strings.HasSuffix(s, "K"):
					mul = 1 << 10
				}
				v, _ := strconv.ParseFloat(strings.TrimRight(s, "GMK"), 64)
				return uint64(v * mul)
			}
		}
		return 0
	}
	return val("free"), val("total")
}
