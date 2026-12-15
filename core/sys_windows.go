//go:build windows

package main

import (
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	procGlobalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
	procGetSystemTimes       = kernel32.NewProc("GetSystemTimes")
	procGetSystemPowerStatus = kernel32.NewProc("GetSystemPowerStatus")
	procGetDiskFreeSpaceExW  = kernel32.NewProc("GetDiskFreeSpaceExW")
)

type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

func sysMemory() (uint64, uint64) {
	var m memoryStatusEx
	m.Length = uint32(unsafe.Sizeof(m))
	r, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&m)))
	if r == 0 {
		return 0, 0
	}
	return m.TotalPhys, m.AvailPhys
}

func ft(f syscall.Filetime) uint64 { return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime) }

func sysCPUSample() (cpuSample, bool) {
	var idle, kernel, user syscall.Filetime
	r, _, _ := procGetSystemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user)))
	if r == 0 {
		return cpuSample{}, false
	}
	// kernel zawiera idle
	return cpuSample{idle: ft(idle), total: ft(kernel) + ft(user)}, true
}

type systemPowerStatus struct {
	ACLineStatus        byte
	BatteryFlag         byte
	BatteryLifePercent  byte
	SystemStatusFlag    byte
	BatteryLifeTime     uint32
	BatteryFullLifeTime uint32
}

func sysBattery() (int, bool, float64) {
	var s systemPowerStatus
	r, _, _ := procGetSystemPowerStatus.Call(uintptr(unsafe.Pointer(&s)))
	if r == 0 || s.BatteryFlag == 128 || s.BatteryLifePercent == 255 {
		return -1, true, -1 // brak baterii (PC stacjonarny)
	}
	return int(s.BatteryLifePercent), s.ACLineStatus == 1, -1
}

func sysTemp() float64 { return -1 }

var reSignal = regexp.MustCompile(`(?i)^\s*(signal|sygna\S*)\s*:\s*(\d+)\s*%`)
var reRate = regexp.MustCompile(`(?i)^\s*(receive rate|szybko\S* odbierania)[^:]*:\s*([\d.,]+)`)

func sysWifi() (int, int) {
	cmd := exec.Command("netsh", "wlan", "show", "interfaces")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return -1, 0
	}
	sig, rate := -1, 0
	for _, l := range strings.Split(string(out), "\n") {
		if m := reSignal.FindStringSubmatch(l); m != nil {
			sig, _ = strconv.Atoi(m[2])
		}
		if m := reRate.FindStringSubmatch(l); m != nil {
			f, _ := strconv.ParseFloat(strings.ReplaceAll(m[2], ",", "."), 64)
			rate = int(f)
		}
	}
	return sig, rate
}

func sysDiskFree(path string) uint64 {
	os.MkdirAll(path, 0o755)
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0
	}
	var free uint64
	r, _, _ := procGetDiskFreeSpaceExW.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&free)), 0, 0)
	if r == 0 {
		return 0
	}
	return free
}

func sysDiskTotal(path string) uint64 {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0
	}
	var free, total uint64
	r, _, _ := procGetDiskFreeSpaceExW.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&free)), uintptr(unsafe.Pointer(&total)), 0)
	if r == 0 {
		return 0
	}
	return total
}

// sysSwap – plik stronicowania: wolne i całkowite miejsce ponad pamięć fizyczną.
func sysSwap() (free, total uint64) {
	var m memoryStatusEx
	m.Length = uint32(unsafe.Sizeof(m))
	if r, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&m))); r == 0 {
		return 0, 0
	}
	if m.TotalPageFile > m.TotalPhys {
		total = m.TotalPageFile - m.TotalPhys
	}
	if m.AvailPageFile > m.AvailPhys {
		free = m.AvailPageFile - m.AvailPhys
	}
	return
}

func swarmCPUSample(*Backend) (processSample, bool) {
	h, err := syscall.GetCurrentProcess()
	if err != nil {
		return processSample{}, false
	}
	var start, end, kernel, user syscall.Filetime
	if syscall.GetProcessTimes(h, &start, &end, &kernel, &user) != nil {
		return processSample{}, false
	}
	return processSample{at: time.Now(), clocks: map[string]time.Duration{"core": time.Duration(ft(kernel)+ft(user)) * 100 * time.Nanosecond}}, true
}
