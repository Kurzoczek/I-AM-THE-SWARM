# Symulacja 50 awarii – grudzień 2026

Trzy urządzenia roju uruchomione na jednym komputerze (`SWARM_TEST=1`), atrapa silnika llama-server z trybami awarii i narzędzie testowe. Skrypt: [`scripts/symulacja-awarii/sim.py`](../scripts/symulacja-awarii/sim.py) – uruchomienie: `python3 sim.py ścieżka/do/swarm [numery scenariuszy]`.

## Błędy znalezione i naprawione

| Scenariusz | Co się działo | Poprawka |
|---|---|---|
| Silnik pada w trakcie odpowiedzi | Ucięta odpowiedź („Odpowiedz ”) była zwracana jako gotowa. | Strumień bez zakończenia to błąd – zadanie wznawia się (od miejsca przerwania) na tym samym albo innym urządzeniu. |
| Silnik zwraca śmieci | Pusta odpowiedź z kodem 200. | Brak poprawnych danych to błąd. |
| Nieznany model | Zapytanie wisiało (czekanie na „mocniejsze urządzenie”, którego nie ma). | Model, którego żadne urządzenie nie ma ani nie miało i nie ma źródła ani zapasu → od razu „auto” (w trybie ścisłym 404). |
| Uszkodzony `config.json` | Aplikacja nie startowała. | Każdy zapis tworzy `config.json.bak`; uszkodzony plik zostaje zachowany obok, start z kopii (albo z ustawień domyślnych). |
| Logowanie przez urządzenie, które nie jest koordynatorem | 7 na 10 logowań kończyło się od razu „Zaloguj się” – sesja nie zdążyła dotrzeć do urządzenia. | Odpowiedź czeka, aż sesja dotrze (do 3 s). Przy okazji: limit nieudanych prób liczy się dla prawdziwego adresu klienta, nie dla urządzenia pośredniego. |
| Usunięcie działającego urządzenia | Urządzenie tkwiło poza rojem (myślało, że jest w roju, rój go nie widział). | Koordynator odpowiada na raport „nie znam cię” – urządzenie dołącza ponownie (tak jak opisuje panel). |
| Ustawienia spoza zakresu | Zapisywało się RAM 500 %, −5 wątków. | Wartości są przycinane do zakresu, nieznany tryb → automatyczny. |
| Lista pobrań | Ten sam plik pobierany kilka razy naraz; dociąganie modelu czekało w nieskończoność, gdy wpis wypadł z listy (lista pokazuje 10 ostatnich). | Jedno pobieranie na plik; czekanie po identyfikatorze, z obsługą zniknięcia wpisu i anulowania. |

## Wszystkie scenariusze (po poprawkach)

| # | Scenariusz | Wynik | Szczegóły |
|---|---|---|---|
| 1 | Czat w normalnych warunkach | ✅ | odpowiedź poprawna |
| 2 | Silnik pada w trakcie odpowiedzi (crash) | ✅ | 500 |
| 3 | Silnik zwraca HTTP 500 | ✅ | 500 |
| 4 | Silnik zwraca śmieci zamiast strumienia | ✅ | 500 |
| 5 | Silnik wysyła 20 MB w jednym wierszu | ✅ | 500 |
| 6 | Silnik nie startuje (nieznana architektura) | ✅ | 500 |
| 7 | Nieznany model w zapytaniu | ✅ | 200 |
| 8 | Pusta lista wiadomości w czacie | ✅ | 200 |
| 9 | Uszkodzony JSON do wszystkich tras POST | ✅ | wszystkie 4xx |
| 10 | Bardzo duże zapytanie (20 MB) z kluczem | ✅ | 200 |
| 11 | 50 równoczesnych pytań do czatu | ✅ | 50/50 odpowiedzi |
| 12 | Narzędzie kończy się poprawnie | ✅ | done |
| 13 | Narzędzie kończy się kodem błędu | ✅ | failed program zakończył się błędem: exit status 7 |
| 14 | Narzędzie przekracza limit czasu (1 min) | ✅ | failed program zakończył się błędem: signal: killed |
| 15 | Narzędzie wypisuje 30 MB tekstu | ✅ | done, pamięć rdzenia 314 MB |
| 16 | Narzędzie zapisuje plik z nietypową nazwą (polskie znaki, nawiasy) | ✅ | done plików: 1 |
| 17 | Narzędzie tworzy 300 plików wynikowych | ✅ | done plików 300 |
| 18 | Anulowanie trwającego zadania zatrzymuje program | ✅ | cancelled proces został: False |
| 19 | Brak programu narzędzia na dysku | ✅ | done na 885809 |
| 20 | Wyłączenie urządzenia w trakcie zadania (przeniesienie) | ✅ | przeniesione: True z C na ['B'] |
| 21 | Awaria koordynatora | ✅ | wybór nowego – nowy koordynator: True, czat 200, stary wrócił: True |
| 22 | Odcięcie sieci jednego urządzenia i powrót | ✅ | czat podczas odcięcia 200, C po powrocie: True |
| 23 | Odcięcie koordynatora (podział sieci) | ✅ | bez dwóch koordynatorów – pozostali wybrali: 1 koordynatora, po powrocie zgodni: True |
| 24 | Restart wszystkich urządzeń | ✅ | stan zachowany – zadania przed 71 po 71, czat 200 |
| 25 | Twarde zabicie urządzenia (SIGKILL) i ponowny start | ✅ | wróciło: True |
| 26 | Uszkodzony plik konfiguracji przy starcie | ✅ | start: True, setupDone po awarii: True |
| 27 | Uszkodzony plik stanu roju przy starcie | ✅ | pliki: ['state.json'], wrócił do roju: True |
| 28 | Uszkodzona lista pobrań (downloads.json) | ✅ | 200 null |
| 29 | Port panelu zajęty przy starcie | ✅ | kod 1: ['04:02:40 Nie można otworzyć portu 7989: listen tcp :7989: bind: address already in use'] |
| 30 | Folder danych tylko do odczytu | ✅ | 1: ['04:02:40 Błąd konfiguracji: open /tmp/sim/run/ro/config.json.tmp: permission denied'] |
| 31 | Pobieranie: serwer zwraca 404 | ✅ | błąd HTTP 404 |
| 32 | Pobieranie przerwane w połowie i wznowione | ✅ | gotowe, rozmiar 8000000 |
| 33 | Ten sam plik zlecony do pobrania 5 razy naraz | ✅ | 1 osobnych pobierań |
| 34 | Usunięcie wpisu pobierania w trakcie czekania rdzenia na plik | ✅ | odpowiedź poprawna |
| 35 | Usunięcie pobranego modelu razem z plikiem | ✅ | odpowiedź poprawna |
| 36 | Wgranie pliku: pusty, bez nazwy, z ../, 300 znaków | ✅ | [(200, 'plik'), (200, '.._.._etc_passwd'), (200, 'aaaaaaaaaaaaaaaaaaaa'), (200, 'plik'), (200, 'zero.bin')] |
| 37 | Pobranie pliku, którego kopia zniknęła z dysku | ✅ | 404 |
| 38 | Usunięcie pliku z roju w trakcie pobierania przez innego | ✅ | oba działają |
| 39 | Konto usunięte w trakcie sesji | ✅ | przed 200, po usunięciu 401 |
| 40 | Dołączenie z błędnym kluczem | ✅ | 400 |
| 41 | Zniekształcony kod dołączenia | ✅ | [400, 400, 400, 400] |
| 42 | Ustawienia: ujemne wątki, RAM 500 %, port 0 | ✅ | 200 → RAM 100 %, wątki 0 |
| 43 | Równoczesny zapis ustawień 30 razy | ✅ | ostatnia nazwa C23 |
| 44 | Sprawdzenie aktualizacji bez dostępu do GitHuba | ✅ | 200 |
| 45 | Wyszukiwarka internetowa niedostępna | ✅ | 502 |
| 46 | Pamięć roju: 5 MB tekstu | ✅ | 200 |
| 47 | Usunięcie urządzenia z roju (wróci samo, bo działa) | ✅ | usunięcie 200, zniknęło: True, wróciło samo: True |
| 48 | Opuszczenie roju i ponowne dołączenie | ✅ | opuszczenie 200, osobny rój po restarcie: True, ubyło z roju: False, ponowne dołączenie 200 |
| 49 | Panel: 200 równoczesnych odczytów stanu | ✅ | 200/200 |
| 50 | Model usunięty z dysku w trakcie, gdy jest wczytany | ✅ | 200 |

## Uwagi

- Scenariusz 48: „Odłącz od roju → działaj dalej” uruchamia aplikację ponownie (robi to usługa systemu / Androida); po restarcie urządzenie jest w osobnym roju i można je dołączyć kodem.
- Pamięć rdzenia po 50 równoczesnych pytaniach, zapytaniu 20 MB i 30 MB wyjścia narzędzia: ok. 310 MB – bez wycieku w kolejnych scenariuszach.
- Testy regresji w Go: `core/resilience_test.go`, `core/downloader_test.go`.
