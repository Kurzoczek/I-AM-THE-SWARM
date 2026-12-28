# Historia zmian – I am THE SWARM

🇬🇧 [English](CHANGELOG.en.md) · 🇨🇳 [中文](CHANGELOG.zh.md) · 🇮🇳 [हिन्दी](CHANGELOG.hi.md) · 🇪🇸 [Español](CHANGELOG.es.md) · 🇫🇷 [Français](CHANGELOG.fr.md) · 🇺🇦 [Українська](CHANGELOG.uk.md)

Najnowsze zmiany są na górze. Pierwsza sekcja trafia automatycznie do opisu każdego wydania na GitHubie, więc przed wypchnięciem warto ją uzupełnić (we wszystkich plikach `CHANGELOG*.md`).

## 2026-12-28 – Prywatność danych w kodzie i wydaniach
- Usunięto identyfikatory kont osobistych z kodu, interfejsu i metadanych instalatorów. Aktualizator rozpoznaje projekt po stałym identyfikatorze repozytorium i nadal weryfikuje źródło oraz SHA-256 pobieranych plików.
- Dodano kontrolę kodu i plików dystrybucyjnych przed publikacją. Historyczne opisy wydań znajdują się w [archiwum](docs/RELEASE-HISTORY.md).

## 2026-12-19 – Foldery modeli i import narzędzi
- Zakładki „Modele” i „Urządzenia” korzystają ze wspólnego domyślnego magazynu. Zmiana folderu nie przenosi plików. Ustawienia wyszukiwania i pobierania pozostają niezależne.
- Poprawiono obsługę ścieżek Unicode i walidację paczek ZIP/JSON. Dodano weryfikację kopiowania, wskazanie konfliktów nazw i przenoszenie pojedynczych modeli Whisper GGML z poprzedniego magazynu.
- **Po imporcie lub przeniesieniu sprawdź poprzedni folder każdego modelu.** Import tworzy kopię i zachowuje oryginał. Po próbie przeniesienia plik może pozostać w poprzednim folderze, np. przy konflikcie nazw. Przed usunięciem czegokolwiek sprawdź kompletność i działanie modelu w nowej lokalizacji. **Do poprawy w kolejnych wersjach:** automatyczne sprawdzanie i wyraźne wskazanie plików pozostawionych w poprzednim folderze.

## 2026-12-10 – Jakość, aktualizacje, dziennik (przegląd seniora)
- **Testy pilnują wydań:** CI uruchamia `go vet` i testy (z wykrywaniem wyścigów) przed budowaniem – zepsuty test nie trafi już na urządzenia. Doszedł też skan bezpieczeństwa (govulncheck, staticcheck, gosec).
- **Bezpieczniejsze aktualizacje:** podpis ed25519 niezależny od GitHuba (weryfikowany przed instalacją; włączany kluczem – patrz docs/AKTUALIZACJE.md), etapowe wdrożenie z „kanarkiem” (jeden zły build nie rozejdzie się na cały rój) i powrót do poprzedniej wersji, gdy nowa wpadnie w pętlę restartów.
- **Precyzyjny dziennik:** poziom „wszystko” zapisuje każde żądanie (kto, wynik, rozmiar, czas) i pełny ślad po awarii; sekrety (klucze, hasła) są maskowane. Poziom ustawiasz w ustawieniach urządzenia.
- **Wersja formatu danych:** konfiguracja i stan roju mają numer formatu i migracje – różne wersje w roju nie pomieszają sobie danych.
- **Porządki w kodzie:** model uwierzytelniania spisany i otestowany; skrypt panelu wyniesiony z `index.html` do osobnego pliku (2745 → 190 wierszy), bez zmiany działania. Notatki: docs/UWIERZYTELNIANIE.md, docs/ZAKRES.md.

## 2026-12-10 – Bezpieczeństwo, lista pobrań, postęp aktualizacji, odporność na awarie
- **Naprawiona krytyczna luka:** strona internetowa otwarta w przeglądarce na urządzeniu roju mogła wysłać polecenia do panelu (CSRF) i uruchomić dowolny program albo odczytać klucz roju (DNS rebinding). Żądania z innych stron są teraz blokowane, a prawa „tego urządzenia” działają tylko pod adresem 127.0.0.1/localhost.
- Pliki HTML/SVG otwierane w podglądzie działają w izolacji – nie mają dostępu do panelu.
- Zmiana programów narzędzi, folderów, ścieżek silnika i strony www wymaga roli administratora (operator nie może już uruchomić dowolnego programu).
- Nagłówki ochronne panelu, mocniejsze logowanie, limity czasu serwerów, ukryte pliki strony www niedostępne. Raport: [docs/AUDYT-BEZPIECZENSTWA.md](docs/AUDYT-BEZPIECZENSTWA.md).
- **Lista pobrań w zakładce Modele:** ✕ przy każdym zakończonym wpisie i „🧹 Wyczyść zakończone” – do wyboru usunięcie samego wpisu albo wpisu razem z pobranym plikiem. Gotowe wpisy chowają się same (ustawienie: po 1 h, 24 h, 7 dniach albo nigdy); nieudane zostają, aż je usuniesz.
- **Postęp aktualizacji urządzeń:** pasek całej kolejki, pasek przy każdym urządzeniu i etapy (pobieranie → zadania → instalacja → ponowne uruchomienie).
- **50 symulowanych awarii** (padający silnik, odcięta sieć, awaria koordynatora, uszkodzone pliki, przerwane pobieranie…) – naprawione błędy:
  - odpowiedź przerwana przez padający silnik albo bez poprawnych danych nie jest już podawana jako gotowa – zadanie wznawia się na innym urządzeniu;
  - nieznany model nie zawiesza zapytania – rój od razu używa modelu „auto” (w trybie ścisłym: błąd 404);
  - uszkodzony plik ustawień nie blokuje startu – aplikacja wraca do ostatniej dobrej kopii;
  - logowanie przez urządzenie, które nie jest koordynatorem, czasem od razu wylogowywało – teraz sesja działa od razu, a limit prób liczy się dla prawdziwego adresu klienta;
  - urządzenie usunięte z roju w trakcie pracy wraca samo zamiast tkwić poza rojem;
  - ten sam plik nie pobiera się już kilka razy naraz, a dociąganie modelu nie czeka w nieskończoność;
  - wartości spoza zakresu w ustawieniach (np. RAM 500 %, ujemna liczba wątków) są poprawiane.
- Kompilacja na Go 1.26 (poprawki bezpieczeństwa); **macOS 12 lub nowszy**.

## 2026-12-10 – Panel: zawijanie opisów
- Długie opisy, znaczki i etykiety stanu (np. „pauza: bateria…”, „wymuszone limity · złagodzone o…”) zawijają się do kolejnego wiersza zamiast wychodzić poza kartę; przyciski mieszczą się na wąskim ekranie.
- Znaczek „⚠ wymuszone limity” i dopisek o złagodzeniu są przetłumaczone na wszystkie języki panelu, z poprawną odmianą liczby kroków.

## 2026-12-10 – Szybsze generowanie odpowiedzi
- **Licznik tok/s**: pod każdą odpowiedzią i w szczegółach zadania widać, ile tokenów na sekundę wygenerował model (i jak szybko przeczytał pytanie).
- **Pamięć kontekstu w 8 bitach** (KV cache q8_0 z flash attention): o połowę mniej RAM na rozmowę, szybsze długie rozmowy i większy kontekst w tej samej pamięci. Do wyboru w ustawieniach urządzenia: 8 bitów (domyślnie), 16 albo 4 bity.
- **Kolejne pytanie nie czyta od nowa całej rozmowy** – silnik używa ponownie już przetworzonej części (prompt cache).
- **Dekodowanie spekulatywne**: gdy na urządzeniu jest mały model z tej samej rodziny (np. Qwen2.5 0.5B obok Qwen2.5 7B), podpowiada on kilka słów naprzód, a duży sprawdza je naraz. Rój dobiera go sam (zgodny słownik, wystarczająca pamięć); pod odpowiedzią widać, ile podpowiedzi trafiło. Można wyłączyć w ustawieniach.
- **Bezpieczny powrót**: jeśli silnik nie przyjmie któregoś przyspieszenia, model uruchamia się jeszcze raz bez niego.
- **Wątki tylko na szybkich rdzeniach** na telefonach i procesorach z rdzeniami wydajnymi i oszczędnymi.
- **Modele MoE** w katalogu: Qwen3 30B A3B Instruct 2507, gpt-oss 20B, LFM2.5 8B A1B – wiedza dużego modelu przy szybkości małego. Oznaczenie „MoE” na liście modeli.
- **Modele pomocnicze** w katalogu: Qwen2.5 0.5B i Llama 3.2 1B.
- **„auto” omija za wolne modele**: gdy jest szybszy wybór, rój nie wybiera modelu, który na danym urządzeniu dawałby poniżej 2 tok/s (np. wybierze MoE zamiast dużego gęstego modelu).

## 2026-12-10 – Windows: instalator i panel w przeglądarce
- **Instalator `setup.exe`** dla Windows (x64, ARM64, x86): bez uprawnień administratora, skrót w menu Start, do wyboru skrót na pulpicie i autostart, odinstalowanie w Ustawieniach → Aplikacje. Dane roju zostają na dysku. Wersja przenośna (ZIP) nadal jest dostępna.
- **Panel roju otwiera się w domyślnej przeglądarce** zamiast w osobnym oknie. Aplikacja działa w tle jako ikona w zasobniku: dwuklik otwiera panel, prawy przycisk – menu.
- Aplikacja Windows nie potrzebuje już Microsoft Edge WebView2.
- W Ustawieniach → Aplikacje widać aktualną wersję także po aktualizacji z roju.
- Opis każdego wydania zawiera historię zmian i listę commitów od poprzedniego wydania.

## 2026-12-10 – Szybszy rój (beta 48)
- Harmonogram przydziela zadania ok. 24× szybciej (0,07 ms zamiast 1,72 ms na rundę przy 8 urządzeniach i 400 zadaniach).
- Panel WWW przy odświeżaniu zmienia tylko to, co się zmieniło – tabele nie skaczą, rozwinięte elementy zostają rozwinięte.
- Szybsze składanie długich odpowiedzi czatu, ping sprawdza porty równolegle, mniej obliczeń przy kontach i statusie.
- Poprawki: pasek stanu nie zasłania już paska aktualizacji; usunięty błąd współbieżności w czacie.
- Nowe testy: 3000 zapisanych sytuacji harmonogramu i test wydajności.

## 2026-12-09 – Rój skupia się na AI (beta 47)
- Usunięte usługi w kontenerach (Jellyfin, torrenty, Home Assistant, AdGuard, Syncthing, Vaultwarden, Immich, tunel Cloudflare) z instalacją Podmana, Dockera i cloudflared oraz udziały plików (NAS).
- Zostały: czat, modele, klaster modeli, pamięć i douczanie, wyszukiwanie w internecie, API, narzędzia AI, pliki wyników, strona WWW z GitHuba, rutyny AI, narzędzia sieciowe.
- Panel w pełni przetłumaczony na angielski, hiszpański, francuski, ukraiński, chiński i hindi.

## 2026-12-05 – Wczytywanie modeli, języki, pamięć roju (beta 44)
- Wczytywanie dużego modelu (np. z pamięci USB) widać na Pulpicie, w Zdarzeniach, Zadaniach i Czacie; rój czeka na nie zamiast przenosić zadanie.
- Czat może pokazywać „myślenie” modelu.
- Aktualizacje „bez pytania” włączane z koordynatora dla każdego urządzenia.
- Wybór języka aplikacji (rozpoznaje język systemu): polski, angielski, chiński, hindi, hiszpański, francuski, ukraiński.
- Praca przy wyłączonym ekranie.
- Pamięć roju (RAG) i przygotowanie danych do douczania (LoRA) – bez danych wrażliwych; wyszukiwanie w internecie dla modeli.

Starsze zmiany: README.md → „Nowości w 0.7.1”.
