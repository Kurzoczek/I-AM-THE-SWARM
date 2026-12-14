package main

import (
	"fmt"
	"math"
	"sort"
)

// ComputePolicy is cluster-wide. Manual shares apply to the model cluster;
// independent tasks always run on one capable client.
type ComputePolicy struct {
	Mode    string         `json:"mode,omitempty"`
	Percent map[string]int `json:"percent,omitempty"`
}

func (p ComputePolicy) validate() error {
	switch p.Mode {
	case "", "auto", "speed", "balanced", "eco":
		return nil
	case "manual":
		sum := 0
		for id, n := range p.Percent {
			if id == "" || n < 0 || n > 100 {
				return fmt.Errorf("Udział urządzenia musi wynosić od 0 do 100%%")
			}
			sum += n
		}
		if sum != 100 {
			return fmt.Errorf("Suma udziałów musi wynosić 100%%")
		}
		return nil
	}
	return fmt.Errorf("Nieznany tryb podziału obliczeń")
}

func performanceFactor(r *Report, mode string, busy int) float64 {
	m := r.Metrics
	factor := 1.0 / float64(1+busy)
	if m.CPUPercent > 0 {
		factor *= 1 - 0.8*min(100, m.CPUPercent)/100
	}
	if m.Thermal >= 2 {
		factor *= 0.6
	}
	if maxC := r.Limits.MaxTempC; maxC > 0 && m.TempC > 0 && m.TempC >= float64(maxC)-3 {
		factor *= 0.75
	}
	if m.Battery >= 0 && !m.Charging && !m.OnAC {
		if mode == "eco" {
			factor *= 0.2
		} else if m.Battery > 0 && m.Battery <= 25 && mode != "speed" {
			factor *= 0.7
		}
	}
	return factor
}

// Only learn per-client throughput from successful, non-trivial runs performed
// entirely by that client. A distributed run measures the whole chain.
type speedSample struct {
	sum   float64
	count int
}
type sampleKey struct{ node, model string }

func measuredSpeeds(st *State, reports map[string]*Report) map[sampleKey]speedSample {
	out := map[sampleKey]speedSample{}
	for _, j := range st.Jobs {
		if j.Status != "done" || j.Kind != "chat" || j.Warmup || j.Attempts != 0 || j.RunModel == "" || j.Speed == nil || j.Speed.Tokens < 16 || j.Speed.Estimated || !(j.Speed.TokS > 0 && j.Speed.TokS < 1e6) {
			continue
		}
		if len(j.RPC) > 0 {
			if len(j.RPC) != 1 || rpcOwners(j, reports)[0] != j.Node {
				continue
			}
		}
		k := sampleKey{j.Node, j.RunModel}
		v := out[k]
		v.sum += j.Speed.TokS
		v.count++
		out[k] = v
	}
	return out
}

func effectiveBandwidth(r *Report, size int64, sample speedSample) float64 {
	speed := float64(clusterDefaultSpeed)
	if r.Bench != nil && r.Bench.MemGBs > 0 {
		speed = r.Bench.MemGBs
	}
	if sample.count > 0 && size > 0 {
		// Smooth first readings against the memory benchmark. Clamp outliers.
		observed := sample.sum / float64(sample.count) * float64(size) / (clusterSpeedUse * 1e9)
		n := float64(min(sample.count, 6))
		speed = (speed + n*max(0.25*speed, min(observed, 4*speed))) / (1 + n)
	}
	return speed
}

func (c *pickCtx) score(id string, model ModelInfo, loaded bool) float64 {
	r := c.reports[id]
	mode := c.st.Settings.Compute.Mode
	score := float64(clusterDefaultSpeed)
	if model.Name == "" { // tool: CPU arithmetic throughput, fallback for older clients
		if r.Bench != nil && r.Bench.GFLOPS > 0 {
			score = r.Bench.GFLOPS
		} else if r.Bench != nil && r.Bench.Score > 0 {
			score = r.Bench.Score / 10
		}
	} else {
		if c.samples == nil {
			c.samples = measuredSpeeds(c.st, c.reports)
		}
		score = effectiveBandwidth(r, model.Size, c.samples[sampleKey{id, model.Name}])
		if loaded {
			score *= 2
		}
	}
	if mode == "balanced" {
		score = math.Sqrt(score)
	}
	return score * performanceFactor(r, mode, c.busy[id])
}

func prepareRates(st *State, reports map[string]*Report, head, model string, size int64, devs []PlanDev) {
	samples := measuredSpeeds(st, reports)
	busy := busyCounts(st, reports)
	for i := range devs {
		d := &devs[i]
		r := reports[d.Node]
		sample := samples[sampleKey{d.Node, model}]
		d.Samples = sample.count
		d.Rate = effectiveBandwidth(r, size, sample) * performanceFactor(r, st.Settings.Compute.Mode, busy[d.Node])
		d.Weight = d.Rate
		if d.Node != head {
			d.Latency = max(reports[head].RTT[d.Node], r.RTT[head])
			if !(d.Latency > 0) {
				d.Latency = 1000 * clusterHopDelay
			}
			// Give distant helpers less of a distributed task. The cost is
			// paid on every token, even when only one layer crosses the link.
			d.Weight /= 1 + d.Latency/50
		}
	}
}

func manualBytes(devs []PlanDev, weights uint64, p ComputePolicy) ([]PlanDev, uint64, string) {
	if err := p.validate(); err != nil {
		return nil, 0, err.Error()
	}
	remaining := weights
	total := 0
	var used []PlanDev
	for _, d := range devs {
		n := p.Percent[d.Node]
		if n == 0 {
			continue
		}
		total += n
		d.Bytes = weights/100*uint64(n) + weights%100*uint64(n)/100
		if total == 100 {
			d.Bytes = remaining
		}
		if d.Bytes < clusterMinShare && n < 100 {
			return nil, 0, "Zbyt mały fragment modelu"
		}
		if d.Bytes+clusterPerDevice > d.Mem {
			return nil, 0, "Za mało RAM na urządzeniu " + d.Name
		}
		remaining -= d.Bytes
		used = append(used, d)
	}
	if total != 100 {
		return nil, 0, "Brakuje urządzenia z ręcznego podziału"
	}
	return used, weights + uint64(len(used))*clusterPerDevice, ""
}

// Weighted allocation with RAM ceilings. Fill constrained devices first,
// then redistribute the remainder in proportion to effective throughput.
func assignClusterBytes(devs []PlanDev, weights uint64, mobile bool, p ComputePolicy) ([]PlanDev, uint64, string) {
	if p.Mode == "manual" {
		return manualBytes(devs, weights, p)
	}
	var order []int
	var capacity, headRoom uint64
	var totalRate float64
	for i, d := range devs {
		if d.Mem < clusterPerDevice+clusterMinShare {
			continue
		}
		room := d.Mem - clusterPerDevice
		capacity += room
		if d.Head {
			headRoom = room
		}
		totalRate += d.Weight
		order = append(order, i)
	}
	if capacity < weights || weights == 0 {
		return nil, weights + uint64(len(order))*clusterPerDevice, ""
	}
	balance := p.Mode == "balanced" || ((p.Mode == "" || p.Mode == "auto") && mobile && headRoom > 0 && weights > headRoom/2 && capacity > headRoom)
	sort.SliceStable(order, func(i, j int) bool {
		a, b := devs[order[i]], devs[order[j]]
		if balance {
			return float64(a.Mem-clusterPerDevice)/a.Weight < float64(b.Mem-clusterPerDevice)/b.Weight
		}
		return a.Weight > b.Weight
	})
	rest := weights
	for _, i := range order {
		if rest == 0 {
			break
		}
		d := &devs[i]
		room := d.Mem - clusterPerDevice
		capacity -= room
		take := min(rest, room)
		if balance && capacity > 0 && totalRate > 0 {
			take = min(take, uint64(math.Round(float64(rest)*d.Weight/totalRate)))
			if take < clusterMinShare && rest <= capacity {
				take = 0
			}
			if rest > capacity {
				take = max(take, rest-capacity)
			}
		}
		totalRate -= d.Weight
		d.Bytes = take
		rest -= take
	}
	// A tiny last shard would round away. Move bytes from larger shards
	// without violating their minimum, or consolidate onto a single device.
	for i, d := range devs {
		if d.Bytes == 0 || d.Bytes >= clusterMinShare || d.Bytes == weights {
			continue
		}
		for _, k := range order {
			if k != i && devs[k].Bytes > 0 && devs[k].Mem-clusterPerDevice-devs[k].Bytes >= devs[i].Bytes {
				devs[k].Bytes += devs[i].Bytes
				devs[i].Bytes = 0
				break
			}
		}
		if devs[i].Bytes == 0 {
			continue
		}
		for _, k := range order {
			if devs[k].Bytes <= clusterMinShare {
				continue
			}
			shift := min(clusterMinShare-devs[i].Bytes, devs[k].Bytes-clusterMinShare)
			devs[k].Bytes -= shift
			devs[i].Bytes += shift
		}
	}
	var used []PlanDev
	for _, d := range devs {
		if d.Bytes > 0 {
			used = append(used, d)
		}
	}
	if !balance && p.Mode != "eco" {
		// Layers execute serially. Avoid a remote hop if a single capable
		// machine can complete a token faster than the proposed chain.
		best := tokenTime(used)
		for _, i := range order {
			d := devs[i]
			if d.Mem-clusterPerDevice < weights {
				continue
			}
			d.Bytes = weights
			if t := tokenTime([]PlanDev{d}); t < best {
				best = t
				used = []PlanDev{d}
			}
		}
	}
	return used, weights + uint64(len(used))*clusterPerDevice, ""
}

func tokenTime(devs []PlanDev) float64 {
	var seconds float64
	for _, d := range devs {
		seconds += float64(d.Bytes)/(d.Rate*clusterSpeedUse*1e9) + d.Latency/1000
	}
	return seconds
}

// A reserved RPC slot cannot simultaneously take a new independent job.
func availableReports(reports map[string]*Report, busy map[string]int) map[string]*Report {
	out := reports
	copied := false
	for id, n := range busy {
		if r := reports[id]; r != nil && n >= max(1, r.Slots) {
			if !copied {
				out = cloneReportMap(reports)
				copied = true
			}
			blocked := *r
			blocked.Accepting = false
			blocked.Reason = "urządzenie zajęte"
			out[id] = &blocked
		}
	}
	return out
}
