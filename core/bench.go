package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// BenchResult – wynik testu wydajności urządzenia.
type BenchResult struct {
	GFLOPS     float64   `json:"gflops"`     // obliczenia (float32, wszystkie rdzenie)
	MemGBs     float64   `json:"memGBs"`     // przepustowość pamięci
	Threads    int       `json:"threads"`
	Score      float64   `json:"score"`      // syntetyczna ocena do porównywania urządzeń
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
	// 1) obliczenia: iloczyny skalarne float32 przez ~2 s
	const n = 4096
	var wg sync.WaitGroup
	ops := make([]float64, threads)
	deadline := time.Now().Add(2 * time.Second)
	start := time.Now()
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
			for time.Now().Before(deadline) {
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
	gflops := total / el / 1e9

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
