package main

// Characterization ("golden") tests for the scheduler: thousands of random but reproducible
// swarm situations are fed to pick(), jobs() and planCluster(), and the decisions are compared
// with decisions recorded in testdata/scheduler_golden.json.
//
// Regenerate the file (only when a change of behaviour is intended):
//
//	UPDATE_GOLDEN=1 go test -run TestSchedulerGolden .
//
// Some situations have ties that the scheduler breaks by Go's random map order; such scenarios
// are detected by running them several times and are left out of the comparison; rare
// leftovers are tolerated by retrying a scenario a few times.

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math/rand"
	"os"
	"sort"
	"strings"
	"testing"
	"time"
)

const goldenFile = "testdata/scheduler_golden.json"
const goldenScenarios = 3000
const goldenRuns = 20

type gModel struct {
	name   string
	size   int64
	source string
}

var gModels = []gModel{
	{"qwen2.5-7b-instruct", 4400 << 20, "local"},
	{"llama-3-8b", 4900 << 20, "local"},
	{"gemma-3-4b-it", 2600 << 20, "local"},
	{"qwen2.5-coder-1.5b", 1100 << 20, "local"},
	{"bge-small-embed", 130 << 20, "local"},
	{"mistral-small-24b", 14 << 30, "local"},
	{"Qwen3-0.6B-Q8_0", 610 << 20, "local"},
	{"llama3.1:70b", 0, "ollama"},
}

var gTools = []ToolInfo{
	{Name: "whisper", MinRAMMB: 500, Purpose: "transcribe"},
	{Name: "whisper-large", MinRAMMB: 3000, Purpose: "transcribe"},
	{Name: "sd", MinRAMMB: 4000, Purpose: "image"},
	{Name: "piper", MinRAMMB: 0, Purpose: "tts"},
	{Name: "conv", MinRAMMB: 0, Purpose: "other"},
}

type gScenario struct {
	st        *State
	reports   map[string]*Report
	alive     map[string]bool
	job       *Job
	degradeOK bool
}

// genScenario builds a reproducible swarm situation from a seed.
func genScenario(seed int64) gScenario {
	rng := rand.New(rand.NewSource(seed))
	st := newState("Test")
	st.Settings.EmergencyModel.Name = "Qwen3-0.6B-Q8_0"
	n := 1 + rng.Intn(5)
	reports := map[string]*Report{}
	alive := map[string]bool{}
	var ids []string
	reuseUsed := false
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("n%d", i+1)
		ids = append(ids, id)
		st.Nodes[id] = &NodeInfo{ID: id, Name: "N" + id[1:]}
		alive[id] = rng.Float64() < 0.85
		if rng.Float64() < 0.08 {
			continue // no report
		}
		r := &Report{ID: id, Name: "N" + id[1:], Accepting: rng.Float64() < 0.85, Slots: 1 + rng.Intn(2)}
		r.RAMBudget = uint64(1<<30) + uint64(i)*uint64(1370<<20) + uint64(rng.Intn(4000))<<20 + uint64(i+1)<<10
		if rng.Float64() < 0.4 {
			r.SwapBudget = uint64(1+rng.Intn(8))<<30 + uint64(i)<<12
		}
		if rng.Float64() < 0.85 {
			r.Bench = &BenchResult{Score: 10 + float64(i)*7.3 + rng.Float64()*20}
			if rng.Float64() < 0.7 {
				r.Bench.MemGBs = 3 + float64(i)*1.7 + rng.Float64()*10
			}
		}
		r.Suitability = rng.Float64()
		r.Metrics.CPUPercent = -1
		if rng.Float64() < 0.7 {
			r.Metrics.CPUPercent = rng.Float64() * 100
		}
		if rng.Float64() < 0.5 {
			r.Metrics.RAMAvail = r.RAMBudget - uint64(rng.Intn(800))<<20
		}
		if rng.Float64() < 0.5 {
			r.RPC = "10.0.0." + id[1:] + ":50052"
			r.RPCMemMB = 1000 + i*137 + rng.Intn(3000)
		}
		for _, m := range gModels {
			if rng.Float64() < 0.45 {
				mi := ModelInfo{Name: m.name, Size: m.size, Source: m.source}
				if strings.Contains(m.name, "gemma") {
					mi.Vision = rng.Float64() < 0.7
				}
				r.Models = append(r.Models, mi)
			}
		}
		if len(r.Models) > 0 && rng.Float64() < 0.4 {
			k := rng.Intn(len(r.Models))
			r.Models[k].Loaded = true
			r.LoadedModel = r.Models[k].Name
			if !reuseUsed && rng.Float64() < 0.3 {
				reuseUsed = true
				r.RPCUse = []string{"10.0.0.9:50052"}
			}
		} else if len(r.Models) > 0 && rng.Float64() < 0.15 {
			k := rng.Intn(len(r.Models))
			r.LoadingModel = r.Models[k].Name
			r.LoadingPct = rng.Intn(100)
		}
		for _, t := range gTools {
			if rng.Float64() < 0.4 {
				tt := t
				if rng.Float64() < 0.15 {
					tt.Missing = "whisper-cli"
				}
				r.Tools = append(r.Tools, tt)
			}
		}
		r.ReceivedAt = time.Now()
		reports[id] = r
	}
	// running jobs (busy devices)
	for k := 0; k < rng.Intn(4); k++ {
		jid := fmt.Sprintf("r%d", k)
		st.Jobs[jid] = &Job{ID: jid, Kind: "chat", Status: "running", Node: ids[rng.Intn(len(ids))], Created: time.Unix(int64(k), 0)}
		if rng.Float64() < 0.3 {
			st.Jobs[jid].RPC = []string{ids[rng.Intn(len(ids))]}
		}
	}
	s := &st.Settings
	if rng.Float64() < 0.7 {
		s.DefaultModel = gModels[rng.Intn(len(gModels))].name
	}
	s.AllowSharding = rng.Float64() < 0.6
	if rng.Float64() < 0.25 {
		s.ModelCluster = ModelCluster{Enabled: true, Model: gModels[rng.Intn(len(gModels))].name}
		if rng.Float64() < 0.5 {
			s.ModelCluster.Head = ids[rng.Intn(len(ids))]
		}
		if rng.Float64() < 0.4 {
			s.ModelCluster.Workers = []string{ids[rng.Intn(len(ids))]}
		}
	}
	if rng.Float64() < 0.4 {
		s.Fallbacks[gModels[rng.Intn(len(gModels))].name] = []string{gModels[rng.Intn(len(gModels))].name, gModels[rng.Intn(len(gModels))].name}
	}
	if rng.Float64() < 0.2 {
		s.ModelPurposes = map[string][]string{gModels[rng.Intn(len(gModels))].name: {"vision", "chat"}}
	}
	job := &Job{ID: "j", Kind: "chat", Status: "queued", Created: time.Unix(100, 0)}
	if rng.Float64() < 0.3 {
		job.Kind = "tool"
		names := []string{"whisper", "whisper-large", "sd", "piper", "conv", "nope"}
		job.Tool = names[rng.Intn(len(names))]
	} else {
		wants := []string{"auto", "", "swarm-vision", "swarm-code", "swarm-embedding", "auto:chat", "unknown-model"}
		for _, m := range gModels {
			wants = append(wants, m.name)
		}
		job.Model = wants[rng.Intn(len(wants))]
	}
	return gScenario{st: st, reports: reports, alive: alive, job: job, degradeOK: rng.Float64() < 0.5}
}

func (g gScenario) aliveFn() func(string) bool { return func(id string) bool { return g.alive[id] } }

// pickOutcome – the decision of pick() for both degrade modes as a comparable string.
func pickOutcome(seed int64) string {
	g := genScenario(seed)
	s := newScheduler(nil)
	res, why := s.pick(g.st, g.job, g.reports, g.aliveFn(), g.degradeOK)
	return fmt.Sprintf("%+v|%s", res, why)
}

// jobsOutcome – queue of several jobs handled in one scheduler round.
func jobsOutcome(seed int64) string {
	g := genScenario(seed)
	rng := rand.New(rand.NewSource(seed * 7))
	for k := 0; k < 1+rng.Intn(4); k++ {
		jid := fmt.Sprintf("q%d", k)
		j := *g.job
		j.ID, j.Created = jid, time.Unix(int64(200+k), 0)
		if k > 0 && j.Kind == "chat" {
			j.Model = []string{"auto", gModels[rng.Intn(len(gModels))].name}[rng.Intn(2)]
		}
		g.st.Jobs[jid] = &j
	}
	if rng.Float64() < 0.3 {
		// a running job on a device that has just disappeared
		for id, a := range g.alive {
			if !a {
				g.st.Jobs["lost"] = &Job{ID: "lost", Kind: "chat", Status: "running", Node: id, Title: "lost", Created: time.Unix(50, 0)}
				break
			}
		}
	}
	s := newScheduler(nil)
	acts := s.jobs(g.st, g.reports, g.aliveFn(), false)
	for _, a := range acts {
		a(g.st)
	}
	var ids []string
	for id := range g.st.Jobs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var b strings.Builder
	for _, id := range ids {
		x := g.st.Jobs[id]
		fmt.Fprintf(&b, "%s:%s/%s/%s/%s/%v/%v/%s;", id, x.Status, x.Node, x.RunModel, x.Tool, x.RPC, x.Split, x.Note)
	}
	return b.String()
}

// clusterOutcome – the model-cluster plan for a scenario.
func clusterOutcome(seed int64) string {
	g := genScenario(seed)
	mc := g.st.Settings.ModelCluster
	model := mc.Model
	if model == "" {
		model = gModels[int(seed)%len(gModels)].name
	}
	p := planCluster(g.st, g.reports, g.aliveFn(), model, mc.Head, mc.Workers)
	b, _ := json.Marshal(p)
	return fmt.Sprintf("%s|%v", b, p.Endpoints)
}

// stableOutcome runs f several times and returns "" when the result depends on map order.
func stableOutcome(f func(int64) string, seed int64) string {
	first := f(seed)
	for i := 1; i < goldenRuns; i++ {
		if f(seed) != first {
			return ""
		}
	}
	return outcomeHash(first)
}

// outcomeHash keeps the golden file small: only a hash of each decision is stored.
func outcomeHash(s string) string {
	h := fnv.New64a()
	h.Write([]byte(s))
	return fmt.Sprintf("%016x", h.Sum64())
}

func TestSchedulerGolden(t *testing.T) {
	kinds := map[string]func(int64) string{"pick": pickOutcome, "jobs": jobsOutcome, "cluster": clusterOutcome}
	if os.Getenv("UPDATE_GOLDEN") != "" {
		out := map[string][]string{}
		for k, f := range kinds {
			for seed := int64(0); seed < goldenScenarios; seed++ {
				out[k] = append(out[k], stableOutcome(f, seed))
			}
		}
		b, _ := json.Marshal(out)
		os.MkdirAll("testdata", 0o755)
		if err := os.WriteFile(goldenFile, b, 0o644); err != nil {
			t.Fatal(err)
		}
		t.Skip("golden file written")
	}
	b, err := os.ReadFile(goldenFile)
	if err != nil {
		t.Fatal(err)
	}
	var want map[string][]string
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	for k, f := range kinds {
		checked, bad := 0, 0
		for seed, w := range want[k] {
			if w == "" {
				continue
			}
			checked++
			// a run may hit a tie broken by map order; accept the scenario if any run matches
			got := ""
			for i := 0; i < 10 && outcomeHash(got) != w; i++ {
				got = f(int64(seed))
			}
			if outcomeHash(got) != w {
				bad++
				if bad <= 5 {
					t.Errorf("%s seed %d differs, now: %s", k, seed, got)
				}
			}
		}
		if bad > 0 {
			t.Errorf("%s: %d of %d scenarios differ", k, bad, checked)
		}
		if checked < goldenScenarios/2 {
			t.Errorf("%s: only %d deterministic scenarios", k, checked)
		}
	}
}

// benchSwarm – a larger swarm with a long job history, for scheduler benchmarks.
func benchSwarm() (*State, map[string]*Report, func(string) bool) {
	st := newState("Bench")
	reports := map[string]*Report{}
	for i := 0; i < 8; i++ {
		id := fmt.Sprintf("b%d", i)
		st.Nodes[id] = &NodeInfo{ID: id, Name: id}
		r := &Report{ID: id, Name: id, Accepting: true, Slots: 2, RAMBudget: uint64(4+i) << 30, SwapBudget: 2 << 30,
			Bench: &BenchResult{Score: 20 + float64(i), MemGBs: 5 + float64(i)}, Suitability: 0.5, RPC: "10.0.1." + id + ":50052", RPCMemMB: 2000 + i}
		for _, m := range gModels {
			r.Models = append(r.Models, ModelInfo{Name: m.name, Size: m.size, Source: m.source})
		}
		r.Tools = gTools
		reports[id] = r
	}
	for k := 0; k < 400; k++ {
		id := fmt.Sprintf("h%d", k)
		status := []string{"done", "failed", "cancelled", "done"}[k%4]
		if k >= 300 && k < 316 {
			status = "running"
		}
		if k >= 340 {
			status = "queued"
		}
		j := &Job{ID: id, Kind: "chat", Model: []string{"auto", "mistral-small-24b", "llama-3-8b"}[k%3], Status: status, Node: fmt.Sprintf("b%d", k%8), Created: time.Unix(int64(k), 0)}
		if k%5 == 0 {
			j.Kind, j.Tool = "tool", []string{"whisper", "sd", "nope"}[k%3]
		}
		st.Jobs[id] = j
	}
	return st, reports, func(string) bool { return true }
}

func BenchmarkSchedulerJobs(b *testing.B) {
	st, reports, alive := benchSwarm()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		s := newScheduler(nil)
		s.jobs(st, reports, alive, false)
	}
}
