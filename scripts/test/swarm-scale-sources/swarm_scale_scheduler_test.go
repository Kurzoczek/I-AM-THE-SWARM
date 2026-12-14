package main

import (
	"fmt"
	"math"
	"testing"
	"time"
)

// Synthetic inventory only. All decisions are made by the real production
// scheduler and model planner. No 16 GiB model or synthetic benchmark is allocated.
func scaleInventory(n int) (*State, map[string]*Report, map[string]bool) {
	st := newState("Scale test")
	reports := make(map[string]*Report, n)
	alive := make(map[string]bool, n)
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("scale-%03d", i)
		st.Nodes[id] = &NodeInfo{ID: id, Name: id}
		r := &Report{ID: id, Name: id, Accepting: true, Slots: 1, RAMBudget: 4 << 30, RPCMemMB: 4096,
			RPC:   fmt.Sprintf("127.0.0.1:%d", 20000+i*2),
			Bench: &BenchResult{Score: 20 + float64(i%10), MemGBs: 6 + float64(i%5), GFLOPS: 10 + float64(i%10)},
			Tools: []ToolInfo{{Name: "scale-cpu", MinRAMMB: 128, Purpose: "other"}}, ReceivedAt: time.Now(), LeaseAware: true}
		r.Metrics.CPUPercent = -1
		r.Metrics.Battery = -1
		r.Metrics.RAMAvail = 4 << 30
		if i == 0 {
			r.Models = []ModelInfo{{Name: "scale-model", Size: 16 << 30, Source: "local"}}
		}
		reports[id] = r
		alive[id] = true
	}
	return st, reports, alive
}

func scaleAssertPlan(t *testing.T, p ClusterPlan, rr map[string]*Report, alive map[string]bool) {
	t.Helper()
	if !p.OK {
		t.Fatalf("plan rejected: %s", p.Reason)
	}
	if len(p.Devices) == 0 || len(p.Devices) != len(p.Split) || len(p.Devices) != len(p.Endpoints) {
		t.Fatalf("invalid plan lengths: %d %d %d", len(p.Devices), len(p.Split), len(p.Endpoints))
	}
	seen := map[string]bool{}
	seenEP := map[string]bool{}
	var share float64
	var sum uint64
	for i, d := range p.Devices {
		r := rr[d.Node]
		if r == nil || !alive[d.Node] || !r.Accepting || seen[d.Node] || seenEP[d.Endpoint] || d.Endpoint != r.RPC || d.Endpoint != p.Endpoints[i] {
			t.Fatalf("invalid or duplicate device/endpoint: %+v", d)
		}
		seen[d.Node] = true
		seenEP[d.Endpoint] = true
		cap := r.RAMBudget
		if r.Metrics.RAMAvail < cap {
			cap = r.Metrics.RAMAvail
		}
		if d.Node == p.Head {
			if cap < uint64(clusterHeadReserve) {
				cap = 0
			} else {
				cap -= uint64(clusterHeadReserve)
			}
		}
		if r.RPCMemMB > 0 && uint64(r.RPCMemMB)<<20 < cap {
			cap = uint64(r.RPCMemMB) << 20
		}
		if d.Mem > cap || d.Bytes == 0 || d.Bytes+uint64(clusterPerDevice) > cap || d.Bytes+uint64(clusterPerDevice) > d.Mem {
			t.Fatalf("RAM cap violated: node=%s bytes=%d mem=%d cap=%d", d.Node, d.Bytes, d.Mem, cap)
		}
		if len(p.Devices) > 1 && d.Bytes < uint64(clusterMinShare) {
			t.Fatalf("undersized shard: %+v", d)
		}
		if !(p.Split[i] > 0 && p.Split[i] <= 1) || math.Abs(p.Split[i]-d.Share) > 1e-9 {
			t.Fatalf("invalid share: %v", p.Split[i])
		}
		share += p.Split[i]
		sum += d.Bytes
	}
	want := uint64(float64(p.ModelSize) * clusterSizeFactor)
	if sum != want || math.Abs(share-1) > 1e-6 || p.Need != want+uint64(len(p.Devices))*uint64(clusterPerDevice) {
		t.Fatalf("bad totals: bytes=%d want=%d share=%f need=%d", sum, want, share, p.Need)
	}
	if p.Devices[0].Node != p.Head && seen[p.Head] {
		t.Fatal("head not first in ordered RPC layout")
	}
	t.Logf("SCALE_PLAN mode=%s eligible=%d participants=%d weights_bytes=%d reserved_bytes=%d share_sum=%.9f", p.Mode, len(rr), len(p.Devices), sum, p.Need, share)
}

func scalePlan(t *testing.T, n int) {
	st, rr, alive := scaleInventory(n)
	isAlive := func(id string) bool { return alive[id] }
	head := "scale-000"
	// Equal percentages explicitly exercise every device, not just a fast subset.
	pct := map[string]int{}
	for id := range rr {
		pct[id] = 100 / n
	}
	st.Settings.Compute = ComputePolicy{Mode: "manual", Percent: pct}
	started := time.Now()
	p := planCluster(st, rr, isAlive, "scale-model", head, nil)
	scaleAssertPlan(t, p, rr, alive)
	if len(p.Devices) != n {
		t.Fatalf("manual plan used %d of %d nodes", len(p.Devices), n)
	}
	t.Logf("SCALE_PLAN_TIME mode=manual nodes=%d elapsed_us=%d", n, time.Since(started).Microseconds())
	for _, mode := range []string{"auto", "balanced", "speed", "eco"} {
		st.Settings.Compute = ComputePolicy{Mode: mode}
		started = time.Now()
		p = planCluster(st, rr, isAlive, "scale-model", head, nil)
		scaleAssertPlan(t, p, rr, alive)
		t.Logf("SCALE_PLAN_TIME mode=%s nodes=%d elapsed_us=%d", mode, n, time.Since(started).Microseconds())
	}
	// Kill the node with the last identity. Manual must fail rather than silently
	// redistribute a user's fixed percentage. Automatic must exclude it.
	victim := fmt.Sprintf("scale-%03d", n-1)
	alive[victim] = false
	st.Settings.Compute = ComputePolicy{Mode: "manual", Percent: pct}
	if p := planCluster(st, rr, isAlive, "scale-model", head, nil); p.OK {
		t.Fatal("manual planner accepted missing required device")
	}
	st.Settings.Compute = ComputePolicy{Mode: "balanced"}
	p = planCluster(st, rr, isAlive, "scale-model", head, nil)
	scaleAssertPlan(t, p, rr, alive)
	// No false capacity when all reported free RAM falls below overhead.
	for _, r := range rr {
		r.Metrics.RAMAvail = 32 << 20
	}
	if p := planCluster(st, rr, isAlive, "scale-model", head, nil); p.OK {
		t.Fatal("planner accepted insufficient RAM")
	}
}

func scaleQueue(t *testing.T, n int) {
	st, rr, alive := scaleInventory(n)
	st.Settings.Compute = ComputePolicy{Mode: "balanced"}
	s := newScheduler(nil)
	isAlive := func(id string) bool { return alive[id] }
	for i := 0; i < 2*n; i++ {
		id := fmt.Sprintf("job-%03d", i)
		st.Jobs[id] = &Job{ID: id, Kind: "tool", Tool: "scale-cpu", Status: "queued", Strict: true, Created: time.Unix(int64(i+1), 0)}
	}
	tick := func() {
		for _, a := range s.jobs(st, rr, isAlive, false) {
			a(st)
		}
	}
	counts := func() (running, done, waiting int) {
		used := map[string]int{}
		for _, j := range st.Jobs {
			switch j.Status {
			case "running":
				running++
				used[j.Node]++
				if !alive[j.Node] || rr[j.Node] == nil || !rr[j.Node].Accepting || used[j.Node] > rr[j.Node].Slots {
					t.Fatalf("offline, invalid or double-booked node: %s", j.Node)
				}
			case "done":
				done++
			case "queued", "paused":
				waiting++
			default:
				t.Fatalf("unexpected job status %s: %s", j.ID, j.Status)
			}
		}
		return
	}
	started := time.Now()
	tick()
	running, done, waiting := counts()
	if running != n || done != 0 || waiting != n {
		t.Fatalf("first tick: running=%d done=%d waiting=%d", running, done, waiting)
	}
	t.Logf("SCALE_QUEUE phase=initial nodes=%d running=%d waiting=%d elapsed_us=%d", n, running, waiting, time.Since(started).Microseconds())
	var victim *Job
	for _, j := range st.Jobs {
		if j.Status == "running" && j.Node == "scale-000" {
			victim = j
			break
		}
	}
	if victim == nil {
		t.Fatal("no job assigned to node to disconnect")
	}
	alive[victim.Node] = false
	oldLease := victim.Lease
	oldAttempts := victim.Attempts
	tick()
	if victim.Status != "queued" || victim.Node != "" || victim.Attempts != oldAttempts+1 {
		t.Fatalf("lost job not requeued: %+v", victim)
	}
	running, done, waiting = counts()
	if running != n-1 || waiting != n+1 {
		t.Fatalf("after disconnect: running=%d waiting=%d", running, waiting)
	}
	t.Logf("SCALE_QUEUE phase=after_disconnect nodes=%d running=%d waiting=%d retries=%d", n, running, waiting, victim.Attempts)
	// Simulate only completion reports, not the execution of the tool itself.
	for _, j := range st.Jobs {
		if j.Status == "running" {
			j.Status = "done"
		}
	}
	alive["scale-000"] = true
	tick()
	running, done, waiting = counts()
	if running != n || done != n-1 || waiting != 1 || victim.Status != "running" || victim.Lease == "" || victim.Lease == oldLease {
		t.Fatalf("recovery: running=%d done=%d waiting=%d job=%+v", running, done, waiting, victim)
	}
	for _, j := range st.Jobs {
		if j.Status == "running" {
			j.Status = "done"
		}
	}
	tick()
	running, done, waiting = counts()
	if running != 1 || done != 2*n-1 || waiting != 0 {
		t.Fatalf("last tick: running=%d done=%d waiting=%d", running, done, waiting)
	}
	t.Logf("SCALE_QUEUE phase=after_rejoin nodes=%d running=%d simulated_done=%d waiting=%d", n, running, done, waiting)
}

func TestSwarmScaleScheduler10(t *testing.T) {
	t.Run("RAMPlan", func(t *testing.T) { scalePlan(t, 10) })
	t.Run("QueueRecovery", func(t *testing.T) { scaleQueue(t, 10) })
}
func TestSwarmScaleScheduler100(t *testing.T) {
	t.Run("RAMPlan", func(t *testing.T) { scalePlan(t, 100) })
	t.Run("QueueRecovery", func(t *testing.T) { scaleQueue(t, 100) })
}
