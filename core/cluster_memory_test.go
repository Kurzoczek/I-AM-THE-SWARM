package main

import (
	"math"
	"strings"
	"testing"
	"time"
)

func ramScenario(size int64) (*State, map[string]*Report) {
	s := newState("RAM")
	rr := map[string]*Report{}
	for _, id := range []string{"phone", "pc"} {
		s.Nodes[id] = &NodeInfo{ID: id, Name: id}
		rr[id] = &Report{ID: id, Name: id, Accepting: true, RAMBudget: 10 << 30,
			Metrics: Metrics{RAMTotal: 12 << 30, RAMAvail: 7 << 30}, RPC: id + ":50052", Slots: 1, Bench: &BenchResult{MemGBs: 8}}
	}
	rr["phone"].Metrics.Platform = "android"
	rr["phone"].Bench.MemGBs = 12
	rr["phone"].Models = []ModelInfo{{Name: "large", Source: "local", Size: size}}
	rr["pc"].Metrics.RAMAvail = 2400 << 20
	rr["pc"].RAMBudget = 2400 << 20
	return s, rr
}
func ramPlan(s *State, rr map[string]*Report) ClusterPlan {
	return planCluster(s, rr, func(string) bool { return true }, "large", "", nil)
}
func TestLargeModelSplit(t *testing.T) {
	for _, size := range []int64{5027784896, 6 << 30, 8 << 30} {
		s, rr := ramScenario(size)
		if size == 8<<30 {
			rr["pc"].RAMBudget = 4 << 30
			rr["pc"].Metrics.RAMAvail = 4 << 30
		}
		p := ramPlan(s, rr)
		if !p.OK || len(p.Devices) != 2 || p.Total < p.Need {
			t.Fatalf("%d: %+v", size, p)
		}
		var sum uint64
		for _, d := range p.Devices {
			if d.Bytes+clusterPerDevice > d.Mem || d.Share <= 0 || d.Share >= 1 {
				t.Fatalf("invalid allocation %+v", d)
			}
			sum += d.Bytes + clusterPerDevice
		}
		if sum != p.Need {
			t.Fatal(sum, p.Need)
		}
	}
}
func TestClusterReuseAndRecovery(t *testing.T) {
	s, rr := ramScenario(6 << 30)
	h, w := rr["phone"], rr["pc"]
	h.Metrics.RAMAvail = 178 << 20
	w.Metrics.RAMAvail = 0
	h.RPCUse = []string{w.RPC, h.RPC}
	h.RPCSplit = []float64{0.35, 0.65}
	h.LoadingModel = "large"
	p := ramPlan(s, rr)
	if !p.OK || p.Reuse != "loading" || p.Endpoints[0] != w.RPC || p.Split[1] != 0.65 || p.Need != 0 {
		t.Fatalf("%+v", p)
	}
	h.LoadingModel = ""
	h.LoadedModel = "large"
	if p = ramPlan(s, rr); !p.OK || p.Reuse != "loaded" {
		t.Fatal(p)
	}
	if planCluster(s, rr, func(id string) bool { return id == "phone" }, "large", "", nil).OK {
		t.Fatal("offline RPC reused")
	}
	if planCluster(s, rr, func(string) bool { return true }, "large", "", []string{"phone"}).OK {
		t.Fatal("excluded helper reused")
	}
	w.Accepting = false
	if ramPlan(s, rr).OK {
		t.Fatal("unavailable helper reused")
	}
	w.Accepting = true
	h.LoadedModel = "different"
	if ramPlan(s, rr).OK {
		t.Fatal("credited another model")
	}
	h.LoadedModel = "large"
	h.RPCSplit = []float64{0.5}
	if ramPlan(s, rr).OK {
		t.Fatal("reused invalid split")
	}
	h.LoadedModel = ""
	h.RPCUse = nil
	h.RPCSplit = nil
	if p = ramPlan(s, rr); p.OK || p.Total != 0 {
		t.Fatal("counted forced budget or reserve", p)
	}
	h.Metrics.RAMAvail = 7 << 30
	w.Metrics.RAMAvail = 2300 << 20
	if !ramPlan(s, rr).OK {
		t.Fatal("failed to notice recovered RAM")
	}
	h.Accepting = false
	h.Reason = "bateria"
	if p = ramPlan(s, rr); p.OK || !strings.Contains(p.Reason, "bateria") {
		t.Fatal(p)
	}
}
func TestClusterNoChargeForIdleHelper(t *testing.T) {
	s, rr := ramScenario(6 << 30)
	h, w := rr["phone"], rr["pc"]
	h.Metrics.Platform = "windows"
	w.Metrics.RAMAvail = 64 << 20
	weights := uint64(float64(h.Models[0].Size) * clusterSizeFactor)
	h.Metrics.RAMAvail = weights + clusterHeadReserve + clusterPerDevice
	p := ramPlan(s, rr)
	if !p.OK || len(p.Devices) != 1 || p.Total != p.Need || p.Need != weights+clusterPerDevice {
		t.Fatal(p)
	}
	h.Metrics.RAMAvail--
	if ramPlan(s, rr).OK {
		t.Fatal("insufficient memory")
	}
	w.Metrics.RAMAvail = 2 << 30
	w.RPCMemMB = 256
	p = ramPlan(s, rr)
	if !p.OK || len(p.Devices) != 2 || p.Devices[1].Bytes < clusterMinShare || p.Devices[1].Mem > 256<<20 {
		t.Fatal(p)
	}
}
func TestContextBudgetForRPC(t *testing.T) {
	const size = 5027784896
	rpc := []string{"phone"}
	if n := localModelBytes(size, rpc, []float64{1}, "phone"); n != size {
		t.Fatal(n)
	}
	if n := localModelBytes(size, []string{"pc", "phone"}, []float64{0.25, 0.75}, "phone"); n != size*3/4 {
		t.Fatal(n)
	}
	info := ggufInfo{Layers: 36, Heads: 32, KVHeads: 8, KeyLen: 128, ValLen: 128, CtxTrain: 262144}
	for _, want := range []int{2048, 8192, 65536, math.MaxInt} {
		ctx := fitModelContext(want, info, kvBytesFactor("q8_0"), size, 7<<30, true)
		if ctx > 8192 || ctx < 2048 || ctx > want {
			t.Fatalf("%d -> %d", want, ctx)
		}
	}
	if n := fitModelContext(math.MaxInt, ggufInfo{}, 1, 0, 1<<30, false); n > defaultCtx() {
		t.Fatal(n)
	}
	if n := fitModelContext(65536, info, 1, size, 32<<30, false); n != 65536 {
		t.Fatal("limited a desktop with enough RAM", n)
	}
	if n := fitModelContext(65536, info, 1, 6<<30, 7<<30, false); n > 4096 {
		t.Fatal(n)
	}
}
func TestWarmupLease(t *testing.T) {
	for _, warm := range []bool{false, true} {
		st := newState("test")
		st.Nodes["phone"] = &NodeInfo{ID: "phone", Name: "Motorola"}
		j := &Job{ID: "j", Kind: "chat", Warmup: warm, Model: "large", Status: "running", Node: "phone"}
		st.Jobs[j.ID] = j
		sched := newScheduler(nil)
		sched.checkLease(st, j, func(string) bool { return false }, false, time.Now())(st)
		if warm && (j.Status != "failed" || j.Finished.IsZero()) || !warm && j.Status != "queued" {
			t.Fatal(j.Status)
		}
	}
}
