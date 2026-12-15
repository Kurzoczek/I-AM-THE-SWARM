package main

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"sync"
	"time"
)

// BenchResult – wynik testu wydajności urządzenia.
type BenchResult struct {
	GFLOPS     float64   `json:"gflops"` // obliczenia (float32, wszystkie rdzenie)
	MemGBs     float64   `json:"memGBs"` // przepustowość pamięci
	Threads    int       `json:"threads"`
	Score      float64   `json:"score"` // syntetyczna ocena do porównywania urządzeń
	RAMTotal   uint64    `json:"ramTotal"`
	RecModelGB float64   `json:"recModelGB"` // zalecany maks. rozmiar pliku modelu
	RecTokS    float64   `json:"recTokS"`    // szacowane tok/s dla takiego modelu
	RecText    string    `json:"recText"`
	At         time.Time `json:"at"`
}

func runBenchmark(threads int, ramBudget uint64) *BenchResult {
	if threads <= 0 {
		threads = runtime.NumCPU()
	}
	gflops := measureCPU(context.Background(), threads, 100, 2*time.Second)

	// 2) pamięć: kopiowanie bufora (64 MB lub mniej przy małym RAM)
	size := 64 << 20
	if ramBudget > 0 && uint64(size*3) > ramBudget/4 {
		size = 16 << 20
	}
	src := make([]byte, size)
	dst := make([]byte, size)
	for i := range src {
		src[i] = byte(i)
	}
	copied := 0
	mstart := time.Now()
	for time.Since(mstart) < 1500*time.Millisecond {
		copy(dst, src)
		copied += size * 2 // odczyt + zapis
	}
	memGBs := float64(copied) / time.Since(mstart).Seconds() / 1e9

	res := &BenchResult{GFLOPS: gflops, MemGBs: memGBs, Threads: threads, At: time.Now()}
	// wynik łączny: generowanie tokenów LLM jest ograniczone głównie pamięcią
	res.Score = memGBs*10 + gflops
	res.RAMTotal, _ = sysMemory()
	recommend(res, ramBudget)
	return res
}

// recommend – dobór wielkości modelu do urządzenia.
// Przy generowaniu każdy token czyta cały model z pamięci → tok/s ≈ przepustowość / rozmiar.
func recommend(r *BenchResult, ramBudget uint64) {
	budgetGB := float64(ramBudget) / 1e9 * 0.85
	effBW := r.MemGBs * 0.6 // realna efektywność w llama.cpp
	if effBW <= 0 {
		effBW = 1
	}
	// celujemy w ≥ 4 tok/s
	speedLimitGB := effBW / 4
	rec := budgetGB
	if speedLimitGB < rec {
		rec = speedLimitGB
	}
	if rec < 0.3 {
		rec = 0.3
	}
	r.RecModelGB = rec
	r.RecTokS = effBW / rec
	var cls string
	switch {
	case rec < 0.8:
		cls = "małe modele 0,5–1B (np. Qwen3‑0.6B, Llama‑3.2‑1B w Q4_K_M) albo zadania pomocnicze (embeddingi, Whisper tiny/base)"
	case rec < 1.6:
		cls = "modele 1–2B w Q4_K_M (np. Qwen3‑1.7B, Llama‑3.2‑1B Q8)"
	case rec < 3:
		cls = "modele 3–4B w Q4_K_M (np. Qwen3‑4B, Llama‑3.2‑3B)"
	case rec < 6:
		cls = "modele 7–8B w Q4_K_M (np. Qwen3‑8B, Llama‑3.1‑8B)"
	case rec < 10:
		cls = "modele 12–14B w Q4_K_M (np. Qwen3‑14B)"
	default:
		cls = "modele 30B+ w Q4 (lub dzielenie większych modeli z innymi)"
	}
	r.RecText = fmt.Sprintf("Polecane: plik modelu do ~%.1f GB → %s. Szacowana szybkość: ~%.0f tok/s.", rec, cls, r.RecTokS)
}

// The interactive test never changes the full CPU + memory calibration.
func measureCPU(ctx context.Context, threads, load int, duration time.Duration) float64 {
	// CPU: iloczyny skalarne float32. Obciążenie oznacza udział czasu pracy w cyklu.
	const n = 4096
	var wg sync.WaitGroup
	ops := make([]float64, threads)
	start := time.Now()
	deadline := start.Add(duration)
	for t := 0; t < threads; t++ {
		wg.Add(1)
		go func(t int) {
			defer wg.Done()
			a := make([]float32, n)
			b := make([]float32, n)
			for i := range a {
				a[i] = float32(i%7) * 0.5
				b[i] = float32(i%5) * 0.25
			}
			var acc float32
			cnt := 0.0
			for ctx.Err() == nil && time.Now().Before(deadline) {
				cycle := time.Now()
				const window = 50 * time.Millisecond
				busy := cycle.Add(window * time.Duration(load) / 100)
				for ctx.Err() == nil && time.Now().Before(busy) && time.Now().Before(deadline) {
					for r := 0; r < 64; r++ {
						var s0, s1, s2, s3 float32
						for i := 0; i < n; i += 4 {
							s0 += a[i] * b[i]
							s1 += a[i+1] * b[i+1]
							s2 += a[i+2] * b[i+2]
							s3 += a[i+3] * b[i+3]
						}
						acc += s0 + s1 + s2 + s3
						cnt += 2 * n
					}
				}
				if load < 100 {
					next := cycle.Add(window)
					if next.After(deadline) {
						next = deadline
					}
					timer := time.NewTimer(time.Until(next))
					select {
					case <-ctx.Done():
						timer.Stop()
					case <-timer.C:
					}
				}
			}
			if acc == 42 {
				fmt.Print("")
			}
			ops[t] = cnt
		}(t)
	}
	wg.Wait()
	el := time.Since(start).Seconds()
	total := 0.0
	for _, o := range ops {
		total += o
	}
	return total / el / 1e9
}

func (a *App) handleCPUTest(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		httpErr(w, 405, "POST")
		return
	}
	var q struct{ Threads, Load, Seconds int }
	if readJSON(r, &q) != nil || q.Threads < 1 || q.Threads > runtime.NumCPU() || q.Load < 10 || q.Load > 100 || q.Seconds < 1 || q.Seconds > 30 {
		httpErr(w, 400, "Nieprawidłowa liczba wątków, obciążenie lub czas")
		return
	}
	if !a.testingCPU.CompareAndSwap(false, true) {
		httpErr(w, 409, "Test już trwa")
		return
	}
	defer a.testingCPU.Store(false)
	limit := a.cfg.Snapshot().Limits.MaxTempC
	hot := func() bool {
		a.ag.mu.Lock()
		defer a.ag.mu.Unlock()
		m := a.ag.lastM
		return m.Thermal >= 3 || (limit > 0 && m.TempC >= float64(limit))
	}
	if hot() {
		httpErr(w, 409, "Przekroczony limit temperatury")
		return
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	done := make(chan float64, 1)
	go func() { done <- measureCPU(ctx, q.Threads, q.Load, time.Duration(q.Seconds)*time.Second) }()
	tick := time.NewTicker(400 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			<-done
			return
		case <-tick.C:
			if hot() {
				cancel()
				<-done
				httpErr(w, 409, "Przekroczony limit temperatury")
				return
			}
		case result := <-done:
			if ctx.Err() != nil {
				return
			}
			logf("Test CPU: %d wątków, %d%%, %d s, %.2f GFLOPS", q.Threads, q.Load, q.Seconds, result)
			writeJSON(w, 200, map[string]any{"gflops": result, "threads": q.Threads})
			return
		}
	}
}
