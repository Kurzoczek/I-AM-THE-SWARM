# Kontrola obliczeń i raportów CPU

## Niezależne porównanie na Windows

W katalogu repozytorium uruchom w PowerShell poniższe polecenia. Potrzebne są Go, Python 3.10+, curl i rozpakowany katalog `llama` z wydania SWARM. Powinien zawierać `llama-server.exe`, `ggml-rpc-server.exe` lub `rpc-server.exe` oraz biblioteki tej samej wersji.

```powershell
$testRoot = Join-Path $env:TEMP ('swarm-check-' + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $testRoot | Out-Null
$llama = Read-Host 'Pełna ścieżka do katalogu llama'
Push-Location .\core
try {
    go build -o "$testRoot\swarm.exe" .
    if ($LASTEXITCODE) { throw 'Błąd kompilacji' }
} finally { Pop-Location }
python .\scripts\test\verify_swarm.py --core "$testRoot\swarm.exe" --llama $llama --out "$testRoot\wynik"
if ($LASTEXITCODE) { throw 'Weryfikacja nie powiodła się' }
Get-Content "$testRoot\wynik\results.json"
```

Skrypt tworzy model GGUF o sztucznych wagach. Teksty wynikowe są bez znaczenia. Trzy wejścia trafiają do samodzielnego llama.cpp, a następnie przez curl do dwóch lokalnych instancji SWARM połączonych przez TLS. Test nie korzysta z konfiguracji użytkownika ani modeli z jego urządzeń. Wymaga różnych wyników wzorcowych, identyczności każdej pary odpowiedzi oraz zarejestrowania obu węzłów w planie 50/50.

Windows wyszukuje procesy RPC po identyfikatorze rodzica i mierzy przyrost czasu CPU przez GetProcessTimes. Pierwsze zapytanie rozgrzewa model. Oba procesy muszą zużyć czas CPU również podczas kolejnych zapytań. Podział danych 50/50 nie oznacza równego czasu CPU ani równej liczby operacji. Skrypt porównuje także trzy pary próbek całego komputera z GetSystemTimes. Co najmniej dwie muszą się mieścić w granicy pięciu punktów procentowych. Okna systemu i agenta mogą się nieznacznie różnić. Pola `host_percent_window` i `reported_percent_latest` mają różne okresy obserwacji. Porównuj `paired_cpu`.

Wynik ma znaczenie tylko przy kodzie zakończenia 0. Plik `results.json` zawiera także surowe dane nieudanych prób, jeżeli test dotarł do porównania. Plik `trace.json` można otworzyć w Perfetto. Przed przekazaniem logów innej osobie sprawdź, czy nie zawierają prywatnych ścieżek. Wszystkie węzły działają na jednym komputerze. Test nie potwierdza wydajności konkretnego telefonu ani jakości odpowiedzi dużego modelu.

## Widoki i awarie

- `node scripts/test/check-fleet.cjs` wymaga jsdom. Weryfikuje renderowanie 1000 wpisów, przypisania, wybór urządzenia, anulowanie, wyszukiwarkę i monitor pobierania na symulowanych danych.
- [Test 10 i 100 węzłów](swarm-scale-sources/README.md) sprawdza harmonogram, połączenie RPC/TLS, awarię procesu i powrót klienta. Uruchom go osobno na komputerze z zapasem RAM.
- W katalogu `core` polecenia `go test -count=1 ./...` oraz `go vet ./...` sprawdzają logikę i analizują kod. Testy LoRA korzystają z lokalnych nagłówków GGUF. Dopasowanie nazwy i wymiarów nie potwierdza pochodzenia wag modelu.

## Odczyty urządzeń

W panelu **Moc obliczeniowa** można filtrować urządzenia bez świeżego odczytu, rozłączone, obciążone oraz wykonujące zadania. **Urządzenia** pokazują CPU na liście i w szczegółach.

- **CPU** obejmuje całe urządzenie, gdy system udostępnia licznik.
- **CPU SWARM** oznacza rdzeń Go oraz mierzalne procesy silnika i RPC. Wynik jest odniesiony do liczby procesorów logicznych dostępnych dla procesu.
- **CPU SWARM Core** obejmuje tylko rdzeń usługi. Pierwsza próbka, ponowne uruchomienie i utrata odczytu mogą wymagać kolejnego cyklu. Brak danych nie jest zerem.
- APK na Androidzie próbuje odczytu HardwarePropertiesManager bez zmiany uprawnień. Gdy system nie udostępnia licznika, działają pomiary procesów. Aktualizacji wymaga również urządzenie wysyłające dane.
