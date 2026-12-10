# Symulacja awarii

`sim.py` uruchamia trzy urządzenia roju na jednym komputerze (porty 7960–7970, dane w `/tmp/sim/run`) i 50 scenariuszy awarii. Wymaga Pythona 3 i zbudowanego rdzenia:

```
cd core && go build -o /tmp/swarm-sim .
mkdir -p /tmp/sim && cp ../scripts/symulacja-awarii/{llama.py,tool.sh} /tmp/sim/
python3 -m http.server 7999 --bind 127.0.0.1 --directory /ścieżka/z/plikami/maly-model.gguf &   # dla scenariuszy pobierania
python3 ../scripts/symulacja-awarii/sim.py /tmp/swarm-sim          # wszystkie
python3 ../scripts/symulacja-awarii/sim.py /tmp/swarm-sim 2 7 21   # wybrane
```

`llama.py` – atrapa llama-server; tryb awarii w `/tmp/sim/mode` (normal, crash, http500, garbage, hugeline, exit, noready, slow). `tool.sh` – narzędzie testowe (ok, fail, slow, spam, weird, many). Wyniki: `/tmp/sim/results.json`. Opis wyników: [docs/SYMULACJA-AWARII.md](../../docs/SYMULACJA-AWARII.md).
