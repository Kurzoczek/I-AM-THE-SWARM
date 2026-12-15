package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Metrics – bieżący stan urządzenia.
type Metrics struct {
	Platform     string            `json:"platform"`
	Arch         string            `json:"arch"`
	Cores        int               `json:"cores"`
	RAMTotal     uint64            `json:"ramTotal"`
	RAMAvail     uint64            `json:"ramAvail"`
	SwapFree     uint64            `json:"swapFree"`
	SwapTotal    uint64            `json:"swapTotal"`
	CPUScope     string            `json:"cpuScope,omitempty"` // empty = device, swarm = backend and workers, core = backend only
	CPUPercent   float64           `json:"cpuPercent"`         // -1 = nieznane
	Battery      int               `json:"battery"`            // -1 = brak baterii
	Charging     bool              `json:"charging"`
	OnAC         bool              `json:"onAC"`
	TempC        float64           `json:"tempC"`      // -1 = nieznane
	WifiSignal   int               `json:"wifiSignal"` // 0..100, -1 = nieznane
	WifiLinkMbps int               `json:"wifiLinkMbps"`
	DiskFree     map[string]uint64 `json:"diskFree"`
	Uptime       float64           `json:"uptime"`  // sekundy działania aplikacji
	Thermal      int               `json:"thermal"` // Android: 0 brak … 3 poważny … 6 wyłączenie
}

type metricsCollector struct {
	mu        sync.Mutex
	last      Metrics
	started   time.Time
	slowAt    time.Time
	slowCache struct {
		battery, wifi, wifiMbps int
		charging                bool
		temp                    float64
	}
	cpuPrev       cpuSample
	backend       *Backend
	processSample processSample
	coreSample    processSample
}

type cpuSample struct {
	idle, total uint64
	percent     float64
	direct      bool
}

func newMetricsCollector() *metricsCollector {
	m := &metricsCollector{started: time.Now()}
	m.slowCache.battery, m.slowCache.wifi, m.slowCache.temp = -1, -1, -1
	return m
}

func (m *metricsCollector) Collect(dirs Dirs) Metrics {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := Metrics{Platform: platformName(), Arch: runtime.GOARCH, Cores: runtime.NumCPU(), CPUPercent: -1, Battery: -1, TempC: -1, WifiSignal: -1}
	out.RAMTotal, out.RAMAvail = sysMemory()
	out.SwapFree, out.SwapTotal = sysSwap()
	if s, ok := sysCPUSample(); ok {
		if s.direct {
			out.CPUPercent = s.percent
		} else if m.cpuPrev.total > 0 && s.total > m.cpuPrev.total && s.idle >= m.cpuPrev.idle {
			dt, di := s.total-m.cpuPrev.total, s.idle-m.cpuPrev.idle
			if di <= dt {
				out.CPUPercent = 100 * float64(dt-di) / float64(dt)
			}
		} else if s == m.cpuPrev && m.last.Cores > 0 && m.last.CPUScope == "" {
			out.CPUPercent = m.last.CPUPercent
		}
		m.cpuPrev = s
	} else if sample, ok := swarmCPUSample(m.backend); ok {
		m.cpuPrev = cpuSample{}
		core := processSample{at: sample.at, clocks: map[string]time.Duration{"core": sample.clocks["core"]}}
		// Track the service independently. A worker restart or denied child read
		// must not erase the only counter available on a restricted device.
		out.CPUScope = "core"
		out.CPUPercent = m.coreSample.percent(core, out.Cores, m.last, "core")
		if len(sample.clocks) > 1 {
			if pct := m.processSample.percent(sample, out.Cores, m.last, "swarm"); pct >= 0 {
				out.CPUScope = "swarm"
				out.CPUPercent = pct
			}
		} else {
			m.processSample = processSample{}
		}
	}
	// wolniejsze odczyty (bateria, Wi‑Fi, temperatura) co 10 s
	if st, ok := appStatus(); ok {
		st.applyCPU(&out, time.Now())
		out.Battery, out.Charging, out.TempC = st.Battery, st.Charging, st.TempC
		out.WifiSignal, out.WifiLinkMbps, out.Thermal = rssiToPercent(st.WifiRSSI), st.WifiLinkMbps, st.Thermal
		if st.WifiRSSI == 0 {
			out.WifiSignal = -1
		}
		out.OnAC = out.Battery < 0 || out.Charging
		out.DiskFree = map[string]uint64{}
		for k, p := range map[string]string{"models": dirs.Models, "outputs": dirs.Outputs, "downloads": dirs.Downloads} {
			if p != "" {
				out.DiskFree[k] = sysDiskFree(p)
			}
		}
		out.Uptime = time.Since(m.started).Seconds()
		m.last = out
		return out
	}
	if time.Since(m.slowAt) > 10*time.Second {
		m.slowAt = time.Now()
		b, ch, t := sysBattery()
		w, mbps := sysWifi()
		if t < 0 {
			t = sysTemp()
		}
		m.slowCache.battery, m.slowCache.charging, m.slowCache.temp = b, ch, t
		m.slowCache.wifi, m.slowCache.wifiMbps = w, mbps
	}
	out.Battery, out.Charging, out.TempC = m.slowCache.battery, m.slowCache.charging, m.slowCache.temp
	out.WifiSignal, out.WifiLinkMbps = m.slowCache.wifi, m.slowCache.wifiMbps
	out.OnAC = out.Battery < 0 || out.Charging
	out.DiskFree = map[string]uint64{}
	for k, p := range map[string]string{"models": dirs.Models, "outputs": dirs.Outputs, "downloads": dirs.Downloads} {
		if p != "" {
			out.DiskFree[k] = sysDiskFree(p)
		}
	}
	out.Uptime = time.Since(m.started).Seconds()
	m.last = out
	return out
}

// --- Termux:API (opcjonalnie) ---

func termuxJSON(cmd string, v any) bool {
	if _, err := exec.LookPath(cmd); err != nil {
		return false
	}
	c := exec.Command(cmd)
	done := make(chan []byte, 1)
	go func() {
		b, _ := c.Output()
		done <- b
	}()
	select {
	case b := <-done:
		return json.Unmarshal(b, v) == nil
	case <-time.After(6 * time.Second):
		if c.Process != nil {
			c.Process.Kill()
		}
		return false
	}
}

func termuxBattery() (int, bool, float64, bool) {
	var r struct {
		Percentage  int     `json:"percentage"`
		Status      string  `json:"status"`
		Plugged     string  `json:"plugged"`
		Temperature float64 `json:"temperature"`
	}
	if !termuxJSON("termux-battery-status", &r) {
		return -1, false, -1, false
	}
	ch := strings.EqualFold(r.Status, "CHARGING") || strings.EqualFold(r.Status, "FULL") || (r.Plugged != "" && r.Plugged != "UNPLUGGED")
	return r.Percentage, ch, r.Temperature, true
}

func termuxWifi() (int, int, bool) {
	var r struct {
		RSSI      int `json:"rssi"`
		LinkSpeed int `json:"link_speed_mbps"`
	}
	if !termuxJSON("termux-wifi-connectioninfo", &r) || r.RSSI == 0 {
		return -1, 0, false
	}
	return rssiToPercent(r.RSSI), r.LinkSpeed, true
}

func rssiToPercent(rssi int) int {
	// -90 dBm = 0%, -40 dBm = 100%
	p := (rssi + 90) * 2
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	return p
}

func atoiSafe(s string) int {
	v, _ := strconv.Atoi(strings.TrimSpace(s))
	return v
}

// appStatus – plik stanu zapisywany co kilka sekund przez aplikację Android (APK).
type androidStatus struct {
	DeviceCPU    *float64 `json:"deviceCpu"`
	Battery      int      `json:"battery"`
	Charging     bool     `json:"charging"`
	TempC        float64  `json:"tempC"`
	WifiRSSI     int      `json:"wifiRssi"`
	WifiLinkMbps int      `json:"wifiLinkMbps"`
	Thermal      int      `json:"thermal"`
	Time         int64    `json:"time"` // ms
}

func (st androidStatus) applyCPU(m *Metrics, now time.Time) {
	age := now.Sub(time.UnixMilli(st.Time))
	// An old APK has no deviceCpu field. A blocked Android service returns null.
	// Preserve the Go process measurement for both cases and stale samples.
	if p := st.DeviceCPU; p != nil && *p >= 0 && *p <= 100 && age >= 0 && age < 12*time.Second && (m.CPUScope != "" || m.CPUPercent < 0) {
		m.CPUPercent, m.CPUScope = *p, ""
	}
}

func appStatus() (androidStatus, bool) {
	p := os.Getenv("SWARM_STATUS_FILE")
	if p == "" {
		return androidStatus{}, false
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return androidStatus{}, false
	}
	var st androidStatus
	if json.Unmarshal(b, &st) != nil || time.Since(time.UnixMilli(st.Time)) > 2*time.Minute {
		return androidStatus{}, false
	}
	return st, true
}

// Process clocks are cumulative. A new process must first establish a baseline.
// The start time in the key avoids counting a reused PID as the same process.
type processSample struct {
	at     time.Time
	clocks map[string]time.Duration
}

func (prev *processSample) percent(next processSample, cores int, last Metrics, scope string) float64 {
	dt := next.at.Sub(prev.at)
	if prev.at.IsZero() || dt <= 0 || dt > 30*time.Second || cores < 1 || len(prev.clocks) != len(next.clocks) {
		*prev = next
		return -1
	}
	if dt < 250*time.Millisecond {
		if last.CPUScope == scope {
			return last.CPUPercent
		}
		return -1
	}
	var busy time.Duration
	for key, v := range next.clocks {
		old, ok := prev.clocks[key]
		if !ok || v < old {
			*prev = next
			return -1
		}
		busy += v - old
	}
	*prev = next
	return min(100.0, 100*float64(busy)/float64(dt)/float64(cores))
}
