package main

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"
)

func TestAppCPUFallback(t *testing.T) {
	start, cpu, ok := processClock("1 (worker ) A) R 1 2 3 4 5 6 7 8 9 10 60 15 13 14 15 16 17 18 7812")
	if !ok || start != "7812" || cpu != 750*time.Millisecond {
		t.Fatalf("clock %s %v", start, cpu)
	}
	if _, _, ok := processClock("broken"); ok {
		t.Fatal("invalid stat")
	}
	var prev processSample
	base := time.Now()
	tick := func(sec int, pid string, worker time.Duration) float64 {
		return prev.percent(processSample{base.Add(time.Duration(sec) * time.Second), map[string]time.Duration{"core": time.Duration(sec) * 250 * time.Millisecond, pid: worker}}, 4, Metrics{}, "swarm")
	}
	if tick(0, "1-1", 0) != -1 || tick(1, "1-1", cpu) != 25 || tick(2, "1-2", cpu) != -1 || tick(40, "1-2", cpu) != -1 {
		t.Fatal("baseline, normalized total, reused pid or stale sample")
	}
}
func TestLocalLoRAPair(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "Base.gguf")
	adapter := filepath.Join(dir, "Tune.gguf")
	other := filepath.Join(dir, "Other.gguf")
	writeGGUF(t, base, llmKVs("llama", vocab(300, "")), 0)
	writeGGUF(t, other, llmKVs("qwen2", vocab(300, "")), 0)
	writeGGUF(t, adapter, []ggufKV{{"general.architecture", "llama"}, {"general.type", "adapter"}, {"adapter.type", "lora"}, {"general.base_model.0.repo_url", "https://huggingface.co/example/Base"}}, 0)
	h, err := adapterHeader(adapter)
	if err != nil || !h.Adapter || h.Base != "Base" {
		t.Fatalf("metadata %+v, %v", h, err)
	}
	if _, err := adapterHeader(base); err == nil {
		t.Fatal("accepted a model as an adapter")
	}
	if err := checkLoRAPair(other, adapter); err == nil {
		t.Fatal("ignored architecture conflict")
	}
	if err := checkLoRAPair(adapter, adapter); err == nil {
		t.Fatal("accepted adapter as base")
	}
	cfg := Config{LoRAEnabled: true, LoRAExact: true, LoRAModel: "Base", LoRAAdapter: adapter}
	cfg.Dirs.Models = dir
	if models := scanModels(dir); len(models) != 2 {
		t.Fatalf("expected 2 base models, got %+v", models)
	}
	if err := validateLoRA(&cfg, "Base", adapter); err != nil {
		t.Fatal(err)
	}
	if loraFor(cfg, "Base") != adapter || loraFor(cfg, "Base-pro") != "" {
		t.Fatal("exact adapter mapping")
	}
	if models := localGGUFs(context.Background(), &cfg); len(models) != 3 {
		t.Fatalf("expected 3 local candidates, got %+v", models)
	}
}

func TestHostCPUSources(t *testing.T) {
	if sample, ok := parseHostCPU("133 6 70 1 790", "freebsd"); !ok || sample.idle != 790 || sample.total != 1000 {
		t.Fatal(sample)
	}
	sample, ok := parseHostCPU("CPU usage: 8% user, 1% sys, 91% idle\nCPU usage: 12.5% user, 3% sys, 84.5% idle\n", "darwin")
	if !ok || !sample.direct || sample.percent != 15.5 {
		t.Fatal(sample)
	}
	if _, ok := parseHostCPU("CPU usage: 8% user, 1% sys, 91% idle", "darwin"); ok {
		t.Fatal("one top sample is insufficient")
	}
	if _, ok := parseHostCPU("1 2 3 ? 5", "freebsd"); ok {
		t.Fatal("accepted missing counter")
	}
	if sample, ok := swarmCPUSample(nil); !ok || sample.at.IsZero() || len(sample.clocks) == 0 {
		t.Fatal("no process fallback")
	}
}

func TestAndroidDeviceCPU(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		value string
		age   time.Duration
		want  float64
		scope string
	}{
		{"null", 0, 17, "swarm"}, {"0", 0, 0, ""}, {"44.5", time.Second, 44.5, ""},
		{"101", 0, 17, "swarm"}, {"42", 13 * time.Second, 17, "swarm"},
	} {
		var st androidStatus
		if err := json.Unmarshal([]byte("{\"deviceCpu\":"+tc.value+"}"), &st); err != nil {
			t.Fatal(err)
		}
		st.Time = now.Add(-tc.age).UnixMilli()
		m := Metrics{CPUScope: "swarm", CPUPercent: 17}
		st.applyCPU(&m, now)
		if m.CPUScope != tc.scope || m.CPUPercent != tc.want {
			t.Fatalf("%v: %+v", tc, m)
		}
	}
}
