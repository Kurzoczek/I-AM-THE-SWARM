# Plan pracy – kontynuacja (dla GitHub Copilot i innych asystentów)

Stan na: 2026-12-05. Gałąź z pracą w toku: `praca-w-toku` (zmiany jeszcze NIE są na `main`).
Ostatnie wydanie na GitHubie: `v0.7.1-beta.38`.

> Czytaj najpierw sekcję „Zasady”. Każdy punkt ma kryterium „Gotowe, gdy…”. Odhaczaj `[x]` w tym pliku po zakończeniu.

---

## Zasady (obowiązkowe)

1. **Z użytkownikiem rozmawiaj wyłącznie po polsku.**
2. **Nie używaj i nie proponuj sterowania komputerem użytkownika** (computer use).
3. **Nazwę nowej aplikacji zawsze ustala użytkownik** – zapytaj, nie wymyślaj.
4. **Zmiany interfejsu:** zanim wprowadzisz zmianę UI, pokaż użytkownikowi kilka wariantów w **formularzu wielokrotnego wyboru** (z podglądem / zrzutem ekranu) i poczekaj na wybór. Bez odpowiedzi → wariant A (pierwszy).
5. **Budowanie i wypychanie tylko na sygnał** użytkownika („buduj”, „budujemy”, „wypchnij”). Każde wypchnięcie na `main`/`master` (i tag `v*`) uruchamia `.github/workflows/build.yml` i tworzy wydanie beta. Inne gałęzie NIE uruchamiają budowania.
6. **Nie commituj sekretów:** `*.jks`, `keystore.properties`, `sekrety-github.txt`, tokeny, klucze roju.
7. Przed budowaniem: `cd core && gofmt -l . && go vet . && go test ./...` – wszystko czyste.
8. GitHub: wydania są **niezmienne** (immutable releases) – tagu opublikowanego wydania nie da się przesunąć ani usunąć. Z `gh` używaj REST API (`gh api ...`), GraphQL bywa zablokowany.
9. Teksty źródłowe aplikacji są po **polsku**; tłumaczenia trzyma katalog `core/web/i18n/<język>.json` (patrz punkt 1). **Nowe komentarze w kodzie pisz po angielsku.**
10. Polecenia (prompty) wysyłane do modeli AI pisz **po angielsku**, z prośbą o odpowiedź w języku użytkownika.

## Budowa projektu (skrót)

- `core/` – rdzeń w Go 1.22 (bez zależności), wbudowany panel WWW (`core/web/index.html`, `help.js`, `i18n.js`, `i18n/*.json` przez `go:embed`).
- `android/` – aplikacja Kotlin (usługa pierwszoplanowa uruchamia rdzeń; `Updater.kt` instaluje aktualizacje).
- `windows/IamTheSwarm/` – aplikacja C# (zasobnik, `CoreHost.cs` uruchamia rdzeń, `MainForm.cs` aktualizuje).
- `linux/`, `macos/`, `scripts/` – paczki i skrypty (w tym `scripts/build-llama-android.sh`).
- llama.cpp: tag `b12988` (gemma4 wymaga ≥ b8637); `rpc-server` jest dołączany jako `ggml-rpc-server`.
- Test lokalny panelu: `cd core && go build -o /tmp/swt . && /tmp/swt -data /tmp/d -port 7802 -name Test`, potem
  `curl localhost:7802/api/setup/create -d '{"clusterName":"T"}'`. Atrapa wolno wczytującego się silnika: `SWARM_LLAMA_SERVER=scripts/test/fake-llama-server.py` (plik modelu .gguf może być losowy).

---

## 0. Zrobione w gałęzi `praca-w-toku` (do sprawdzenia, nie wydane)

- [x] Wolne wczytywanie modelu (np. z USB): zadanie czeka na wczytanie zamiast pętli „brak postępu → przeniesione” (`backend.go` EnsureFull/waitReady/Loading, `agent.go` heartbeat co 10 s, `scheduler.go` ponowne użycie urządzenia, które już wczytuje model).
- [x] Wczytywanie widoczne: Pulpit (pasek), Zdarzenia (start / co 25% / koniec), Zadania (pasek), Czat (stan pod odpowiedzią).
- [x] Czat: opcja „Pokazuj przebieg pracy i myślenie modelu” (`reasoning_content` z llama-server → `Job.Thinking`, blok 💭).
- [x] Aktualizacje bez pytania dla wybranych urządzeń (`Settings.UpdateSilent`), Android: `UPDATE_PACKAGES_WITHOUT_USER_ACTION`, `ENFORCE_UPDATE_OWNERSHIP`, `caps.json`, jednorazowa prośba o zgodę.
- [x] Poprawka skakania zwijanych sekcji w panelu.
- [x] Mechanizm języków (punkt 1, część pierwsza): `core/i18n.go`, `core/i18n_windows.go`, `core/i18n_other.go`, `core/web/i18n.js`, wybór języka w nagłówku panelu i w ustawieniach urządzenia (`Config.Lang`), logi i powiadomienia w języku urządzenia, polecenia dla modeli po angielsku.
- [x] Angielski katalog: ~2080 z 2145 tekstów.

## 1. Języki aplikacji (7): pl, en, zh, hi, es, fr, uk

Jak to działa: `core/web/i18n.js` tłumaczy wyrenderowaną stronę (węzły tekstowe + atrybuty title/placeholder/aria-label) według katalogu „polski tekst lub wzorzec → tłumaczenie”. Wzorce mają `{0}`, `{1}` w miejscu zmiennych. Elementy z `data-notr` (treść czatu, myślenie modelu) nie są tłumaczone. Rdzeń używa tego samego katalogu (`trText`, `trFormat`, `L()`), m.in. w `logf`.

Narzędzia: `scripts/i18n/`
- `extract.js` (node + `npm i acorn acorn-walk`) – teksty panelu → `web.json`;
- `gostr.go.txt` (zmień nazwę na `.go` w osobnym folderze, `go run gostr.go ../../core go.json`) – wzorce z rdzenia;
- `keys.json` – lista kluczy; **nowe klucze dopisuj na końcu** (indeksy nie mogą się przesuwać);
- `tlumaczenia/<lang>/*.txt` – linie `indeks<TAB>tłumaczenie` (`\n` jako `\\n`); brak linii = brak tłumaczenia;
- `assemble.py` – składa `core/web/i18n/<lang>.json` i sprawdza zgodność `{n}`;
- `crawl.py <lang>` – Playwright przechodzi przez zakładki i wypisuje teksty, które zostały po polsku.

Zadania:
- [~] 1a. Katalog angielski ma 2284 z 2355 wpisów; Playwright nie został dokończony na końcowym stanie repozytorium.
- [~] 1b. Catalogues pl/en są złożone; pozostałe języki mają po 840 z 2355 wpisów i 0 błędów placeholderów.
- [~] 1c. Android ma zasoby pl/en i zasoby pozostałych języków dla głównych powiadomień oraz przekazywanie `SWARM_LANG`; pełna lokalizacja całego interfejsu Androida pozostaje.
- [~] 1d. Windows ma klasę `Lang`, słownik języków i przekazywanie `SWARM_LANG`; pełna lokalizacja wszystkich okien pozostaje.
- [~] 1e. Linie `STATUS` pozostają kodami ze statycznym tekstem; Android odwzorowuje najważniejsze kody na zasoby językowe.
- [~] 1f. Domyślna odpowiedź modelu następuje w języku aplikacji, a jawna prośba użytkownika ma pierwszeństwo.

## 2. Komentarze w kodzie → angielski
- [ ] Go (`core/*.go`, ~730 linii komentarzy), JS (`index.html`, `help.js`), Kotlin, C#, skrypty `.sh`, workflow `.yml`. Nie zmieniaj logiki. Gotowe, gdy `grep -rnP '//.*[ąćęłńóśźż]' core android windows scripts` nie zwraca komentarzy (teksty dla użytkownika zostają po polsku – to źródło katalogu tłumaczeń).

## 3. Pliki .md w 7 językach
- [x] Dodano `README.*` i `SECURITY.*` dla pl/en/zh/hi/es/fr/uk z pasek odnośników.

## 4. Historia Git po angielsku – TYLKO po potwierdzeniu użytkownika
- [ ] Użytkownik chce przetłumaczyć wiadomości starych commitów. Uwaga: wydania są niezmienne, więc tagi `v*` zostaną przy starych commitach, a przepisana `main` się od nich odłączy; wymaga `git push --force`. Przed wykonaniem pokaż użytkownikowi skutki i poczekaj na wyraźne „tak”. Od teraz nowe commity pisz po angielsku.

## 5. Praca przy wyłączonym ekranie
- [~] Android ma `PARTIAL_WAKE_LOCK`, `WifiLock` i prośbę o optymalizację baterii; Windows ma `SetThreadExecutionState`, Linux `systemd-inhibit`, macOS `caffeinate`; przełączniki są na Pulpicie i w ustawieniach. Pełne testy na urządzeniach pozostają.

## 6. Uczenie modeli na danych użytkownika (obie opcje)
Ustawienia: zakładka **Ustawienia** (zbiorczo) oraz zakładka **Modele** – przy każdym modelu i „dla wszystkich”. Najpierw formularz wariantów UI (zasada 4).
- [x] 6a. **Pamięć roju (RAG)** – (05.12 poprawki: panel wreszcie zapisuje rozmowy do pamięci i czyta ją przed odpowiedzią; zapis ustawień nie kasuje już konfiguracji urządzenia; podgląd i usuwanie pojedynczych wpisów; rola „użytkownik” wystarcza) – dodano embeddingi przez `/v1/embeddings`, wyszukiwanie kosinusowe i tekstowe, podgląd/usuwanie wpisów oraz replikację przez stan klastra.
- [~] 6b. **Douczanie (LoRA)** – llama.cpp b12988 nie ma trenera LoRA (`llama-finetune` douczania cały model i nie zna `--train-data`/`--lora-fout`), więc rój tylko eksportuje dane z pamięci (`lora/dataset.jsonl`) i wczytuje gotową nakładkę `.gguf` wyłącznie do modelu pasującego do `LoRAModel`. Zadania `lora*` usunięte z budowania (blokowały wydania). Do zrobienia: trener nakładek (np. narzędzie roju z PEFT/Unsloth na PC) – zapytać użytkownika.
- [x] 6c. **Filtr danych wrażliwych** – maskowanie haseł, kluczy, PESEL, e-maili, telefonów i adresów IP; prywatna rozmowa blokuje zapis; dodano test jednostkowy.

## 7. Audyt bezpieczeństwa (po punktach 1–6)
- [~] Dodano `docs/AUDYT.md`, testy RAG i replikacji oraz skan ścieżek/sektetów. Lista problemów i dalszych kontroli pozostaje do przeglądu przed wydaniem.

## 8. Wypchnięcie i pełne wydanie (na końcu, na sygnał użytkownika)
- [ ] Scal `praca-w-toku` do `main`, wypchnij (zbuduje się beta). Po udanym budowaniu „pełne wydanie” = wydanie stabilne – użyj `.github/workflows/promote.yml` (sprawdź jego wejścia) albo opublikuj tag bez `-beta`. Sprawdź, że są pliki dla Androida, Windows (x64/ARM64), Linuksa (.deb/.rpm/.tar), macOS (.app zip) i FreeBSD.
- [ ] Zaktualizuj dokument projektu (claude.ai: `claude/i-am-the-swarm-v0.1.md`) – lista zmian wydania.

## 9. Po wydaniu: modele z dostępem do internetu
- [x] Dodano wyszukiwanie DuckDuckGo, SearXNG i Brave; przełącznik działa w Czacie, Sieci i Zadaniach. Zapytania z danymi wrażliwymi są maskowane, Brave używa zmiennej środowiskowej, a źródła są pokazywane pod odpowiedzią.

## Otwarte decyzje użytkownika
- Warianty UI dla: myślenia modelu w czacie, wczytywania w Zadaniach/Pulpicie, przełącznika „bez pytania” (domyślnie A – obecny stan).
- Miejsce wyboru języka w panelu (obecnie: lista w nagłówku + ustawienia urządzenia) – pokaż warianty.

## 10. Poprawki 05.12 (gałąź `poprawki-0505`)
- [x] Zapis w zakładce „Pamięć i uczenie” nadpisywał konfigurację urządzenia (llama, serwery zewnętrzne, strona WWW, język) – teraz zawsze świeża konfiguracja + zmienione pola (`patchDevCfg`).
- [x] Panel nie znał konfiguracji urządzenia (`S.config` nie istniało) – nowe `DEVCFG`/`loadDevCfg`.
- [x] Zakładka `/pamiec` działa pod własnym adresem i nie kasuje pól przy odświeżaniu.
- [x] „Usuń całą pamięć” naprawione; lista wpisów pusta = `[]`.
- [x] Operator nie może już uruchomić dowolnego programu jako „trenera LoRA”.
- [x] Nakładka LoRA tylko dla pasującego modelu (wcześniej doklejana do każdego modelu → błąd llama-server).
- [x] Niezasypianie: zamiast ponownego uruchamiania całej aplikacji pomocnik (systemd-inhibit / caffeinate -w / SetThreadExecutionState), przełączany w locie.
- [x] Filtr danych: hasła w wielu językach, telefony bez wycinania zwykłych liczb (testy).
- [ ] Warianty miejsca ustawień pamięci/uczenia (Ustawienia + Modele przy każdym modelu) – formularz dla użytkownika.
