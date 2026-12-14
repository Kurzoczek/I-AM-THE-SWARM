package main

import (
	"math"
	"math/rand"
	"testing"
)

func TestPerformancePolicies(t *testing.T) {
	st, rr := ramScenario(2 << 30)
	h, w := rr["phone"], rr["pc"]
	h.Bench.GFLOPS = 14.26
	w.Bench.GFLOPS = 17.06
	h.Metrics.Battery = 40
	w.Metrics.Battery = -1
	h.Tools = []ToolInfo{{Name: "cpu"}}
	w.Tools = h.Tools
	w.Models = h.Models
	w.Metrics.RAMAvail = 6 << 30
	w.RAMBudget = 6 << 30
	st.Settings.Compute.Mode = "balanced"
	p := ramPlan(st, rr)
	if !p.OK || len(p.Split) != 2 || p.Split[0] <= 0.5 || p.Split[0] >= 0.8 {
		t.Fatal(p)
	}
	h.Metrics.CPUPercent = 90
	if q := ramPlan(st, rr); q.Split[0] >= p.Split[0] {
		t.Fatal(q)
	}
	h.Metrics.CPUPercent = -1
	h.RTT = map[string]float64{"pc": 160}
	if q := ramPlan(st, rr); q.Split[1] >= p.Split[1] {
		t.Fatal(q)
	}
	h.RTT = nil
	pick := func(j *Job) string {
		p, _ := newScheduler(nil).pick(st, j, rr, func(id string) bool { return true }, false)
		return p.node
	}
	tool := &Job{Kind: "tool", Tool: "cpu"}
	chat := &Job{Kind: "chat", Model: "large"}
	if pick(tool) != "pc" || pick(chat) != "phone" {
		t.Fatal("CPU and memory-bound tasks need distinct rankings")
	}
	st.Settings.Compute.Mode = "speed"
	if p := ramPlan(st, rr); !p.OK || len(p.Split) != 1 || p.Devices[0].Node != "phone" {
		t.Fatal(p)
	}
	st.Settings.Compute.Mode = "eco"
	if pick(chat) != "pc" || ramPlan(st, rr).Devices[0].Node != "pc" {
		t.Fatal("battery preference ignored")
	}
	st.Settings.Compute.Mode = "auto"
	j := &Job{Status: "done", Node: "pc", RunModel: "large", Kind: "chat", Speed: &genSpeed{TokS: 11, Tokens: 70}}
	st.Jobs["history"] = j
	if pick(chat) != "pc" {
		t.Fatal("successful local sample ignored")
	}
	j.RPC = []string{h.RPC, w.RPC}
	if pick(chat) != "phone" {
		t.Fatal("distributed sample attributed to single worker")
	}
	j.RPC = nil
	j.Warmup = true
	if pick(chat) != "phone" {
		t.Fatal("learned from synthetic warmup")
	}
}
func TestManualAllocation(t *testing.T) {
	st, rr := ramScenario(6 << 30)
	p := ComputePolicy{Mode: "manual", Percent: map[string]int{"phone": 70, "pc": 30}}
	st.Settings.Compute = p
	if q := ramPlan(st, rr); !q.OK || math.Abs(q.Split[0]-0.7) > 1e-6 {
		t.Fatal(q)
	}
	p.Percent["pc"] = 29
	if p.validate() == nil || ramPlan(st, rr).OK {
		t.Fatal("accepted invalid sum")
	}
	p.Percent["phone"] = 30
	p.Percent["pc"] = 70
	if ramPlan(st, rr).OK {
		t.Fatal("ignored RAM cap")
	}
	rr["pc"].Accepting = false
	if ramPlan(st, rr).OK {
		t.Fatal("ignored unavailable helper")
	}
	if (ComputePolicy{Mode: "invalid"}).validate() == nil {
		t.Fatal("invalid mode")
	}
}
func TestAllocationInvariants(t *testing.T) {
	rng := rand.New(rand.NewSource(20261214))
	for n := 0; n < 2500; n++ {
		count := rng.Intn(10) + 1
		ds := make([]PlanDev, count)
		var capacity uint64
		for i := range ds {
			mem := uint64(rng.Intn(5000)) << 20
			speed := 0.1 + rng.Float64()*35
			ds[i] = PlanDev{Mem: mem, Rate: speed, Weight: speed, Head: i == 0}
			if mem >= clusterMinShare+clusterPerDevice {
				capacity += mem - clusterPerDevice
			}
		}
		weights := uint64(1 + rng.Int63n(int64(capacity+512<<20)))
		result, need, why := assignClusterBytes(ds, weights, true, ComputePolicy{Mode: []string{"balanced", "auto", "speed", "eco"}[n%4]})
		if why != "" || (len(result) > 0) != (weights <= capacity) {
			t.Fatal(n, why)
		}
		if len(result) == 0 {
			continue
		}
		var sum uint64
		for _, d := range result {
			if d.Bytes+clusterPerDevice > d.Mem || d.Bytes == 0 || d.Bytes < clusterMinShare && len(result) > 1 {
				t.Fatal(n, weights, result)
			}
			sum += d.Bytes
		}
		if sum != weights || need != weights+uint64(len(result))*clusterPerDevice {
			t.Fatal(n, sum, weights, need)
		}
	}
}
func TestSlotReservationsAndRecovery(t *testing.T) {
	st, rr := ramScenario(6 << 30)
	st.Settings.ModelCluster = ModelCluster{Enabled: true, Model: "large"}
	rr["pc"].Tools = []ToolInfo{{Name: "cpu"}}
	s := newScheduler(nil)
	st.Jobs["a"] = &Job{ID: "a", Model: "large", Kind: "chat", Status: "queued", Strict: true}
	st.Jobs["b"] = &Job{ID: "b", Kind: "tool", Tool: "cpu", Status: "queued", Strict: true, Created: rr["pc"].ReceivedAt.Add(1)}
	for _, a := range s.jobs(st, rr, func(string) bool { return true }, false) {
		a(st)
	}
	if st.Jobs["a"].Status != "running" || st.Jobs["b"].Status != "paused" {
		t.Fatal("RPC worker double booked")
	}
	b := &Backend{model: "large", ready: true, rpcKey: "phone,pc|ts=0.700,0.300"}
	b.dropSplit("large", []string{"phone", "other"})
	if !b.ready {
		t.Fatal("different split invalidated")
	}
	b.dropSplit("large", []string{"phone", "pc"})
	if b.ready || b.model != "" {
		t.Fatal("stale allocation retained")
	}
}
