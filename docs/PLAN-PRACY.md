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
- [ ] 1a. Uzupełnij EN: uruchom `crawl.py en`, dopisz brakujące klucze (np. „Modele multimodalne”, „Modele zapasowe”, wiersze „Do: …”, „Wolne {0} z {1} na tym dysku · …”, nagłówki z „▾”). Gotowe, gdy `crawl.py en` nie zwraca polskich tekstów poza nazwami własnymi i ścieżkami.
- [ ] 1b. Przetłumacz katalog na **zh, hi, es, fr, uk** (te same pliki co w `tlumaczenia/en/`, ten sam podział indeksów). Gotowe, gdy `assemble.py` pokazuje ≥ 95% dla każdego języka i 0 błędów, a `crawl.py <lang>` jest czysty.
- [ ] 1c. Aplikacja **Android**: teksty z Kotlina do `res/values/strings.xml` + `values-en`, `values-zh`, `values-hi`, `values-es`, `values-fr`, `values-uk`; przekazuj `SWARM_LANG` (język z ustawień urządzenia w `config.json` rdzenia albo systemu) do rdzenia w `SwarmService.kt`. Gotowe, gdy telefon w języku X pokazuje powiadomienia i menu w języku X.
- [ ] 1d. Aplikacja **Windows**: klasa `Lang` ze słownikiem 7 języków dla tekstów z `MainForm.cs`, `WakeForm.cs`, `CoreHost.cs`; język = `Config.lang` albo `CultureInfo.CurrentUICulture`; przekazuj `SWARM_LANG` do rdzenia.
- [ ] 1e. Linie `STATUS …` w `wake.go` (czytane przez aplikacje) – tłumacz po stronie aplikacji albo dodaj kod stanu + tekst.
- [ ] 1f. Zasada: w wybranym języku **wszystko** ma być w tym języku; po angielsku wolno zostawić tylko to, czego wymaga model (np. nazwy modeli, polecenia dla modeli).

## 2. Komentarze w kodzie → angielski
- [ ] Go (`core/*.go`, ~730 linii komentarzy), JS (`index.html`, `help.js`), Kotlin, C#, skrypty `.sh`, workflow `.yml`. Nie zmieniaj logiki. Gotowe, gdy `grep -rnP '//.*[ąćęłńóśźż]' core android windows scripts` nie zwraca komentarzy (teksty dla użytkownika zostają po polsku – to źródło katalogu tłumaczeń).

## 3. Pliki .md w 7 językach
- [ ] `README.md` (angielski jako główny) + `README.pl.md`, `README.zh.md`, `README.hi.md`, `README.es.md`, `README.fr.md`, `README.uk.md`; to samo dla `SECURITY.md`. Na górze każdego pliku pasek odnośników do pozostałych wersji.

## 4. Historia Git po angielsku – TYLKO po potwierdzeniu użytkownika
- [ ] Użytkownik chce przetłumaczyć wiadomości starych commitów. Uwaga: wydania są niezmienne, więc tagi `v*` zostaną przy starych commitach, a przepisana `main` się od nich odłączy; wymaga `git push --force`. Przed wykonaniem pokaż użytkownikowi skutki i poczekaj na wyraźne „tak”. Od teraz nowe commity pisz po angielsku.

## 5. Praca przy wyłączonym ekranie
- [ ] Android: upewnij się, że usługa pierwszoplanowa trzyma `PARTIAL_WAKE_LOCK` przez cały czas pracy (nie tylko podczas zadania), `WifiLock` niskich opóźnień, prośba o wyłączenie optymalizacji baterii; sprawdź, czy nic nie pauzuje pracy po `ACTION_SCREEN_OFF`. Komputery: Windows `SetThreadExecutionState(ES_SYSTEM_REQUIRED)` w czasie zadań, Linux `systemd-inhibit --what=sleep`, macOS `caffeinate -i`. Dodaj przełącznik w ustawieniach urządzenia (UI – warianty do wyboru, zasada 4).

## 6. Uczenie modeli na danych użytkownika (obie opcje)
Ustawienia: zakładka **Ustawienia** (zbiorczo) oraz zakładka **Modele** – przy każdym modelu i „dla wszystkich”. Najpierw formularz wariantów UI (zasada 4).
- [ ] 6a. **Pamięć roju (RAG)**: rozmowy, pliki i notatki → lokalna baza wektorowa (embeddingi przez `/v1/embeddings` roju, model `swarm-embed`), wyszukiwanie przed odpowiedzią, podgląd i usuwanie wpisów, replikacja między urządzeniami.
- [ ] 6b. **Douczanie (LoRA)**: okresowy trening nakładki dla wybranych małych modeli (llama.cpp `llama-finetune`/narzędzie LoRA), uruchamiany jako zadanie roju w czasie bezczynności; wynik jako adapter `--lora` przy uruchamianiu modelu.
- [ ] 6c. **Filtr danych wrażliwych** (przed zapisem do RAG i do zbioru treningowego): hasła, klucze API, klucz roju, numery kart/kont/PESEL, e-maile, telefony, adresy IP, ścieżki systemowe; opcja „ta rozmowa jest prywatna”. Testy jednostkowe filtra.

## 7. Audyt bezpieczeństwa (po punktach 1–6)
- [ ] Przejrzyj: aktualizacje bez pytania (kto może włączyć, ślad w Zdarzeniach, podpis/skrót SHA-256 paczek), klucz roju = pełna władza (rozważ rozdzielenie), uprawnienia ról w API (`need(lvl…)`), `localOnly`, rpc-server bez hasła, TLS między urządzeniami, ścieżki plików (path traversal w udziałach i archiwach), instalacja programów (lista dozwolonych, sumy kontrolne), dane RAG/LoRA, uprawnienia Androida. Wynik: raport z listą problemów i poprawek (osobny plik `docs/AUDYT.md`), poprawki ważnych błędów.

## 8. Wypchnięcie i pełne wydanie (na końcu, na sygnał użytkownika)
- [ ] Scal `praca-w-toku` do `main`, wypchnij (zbuduje się beta). Po udanym budowaniu „pełne wydanie” = wydanie stabilne – użyj `.github/workflows/promote.yml` (sprawdź jego wejścia) albo opublikuj tag bez `-beta`. Sprawdź, że są pliki dla Androida, Windows (x64/ARM64), Linuksa (.deb/.rpm/.tar), macOS (.app zip) i FreeBSD.
- [ ] Zaktualizuj dokument projektu (claude.ai: `claude/i-am-the-swarm-v0.1.md`) – lista zmian wydania.

## 9. Po wydaniu: modele z dostępem do internetu
- [ ] Zbadaj i przedstaw użytkownikowi (bez wdrażania przed zgodą): wyszukiwanie w sieci dla modeli przez wywoływanie narzędzi (tool calling w llama-server, `--jinja`), źródła: SearXNG jako usługa roju, DuckDuckGo HTML, Brave Search API; pobieranie i streszczanie stron; filtr prywatności zapytań; przełącznik w czacie i API.

## Otwarte decyzje użytkownika
- Warianty UI dla: myślenia modelu w czacie, wczytywania w Zadaniach/Pulpicie, przełącznika „bez pytania” (domyślnie A – obecny stan).
- Miejsce wyboru języka w panelu (obecnie: lista w nagłówku + ustawienia urządzenia) – pokaż warianty.
