# Audyt bezpieczeństwa – grudzień 2026

Test „jak atakujący” na kopii rdzenia uruchomionej w odizolowanym środowisku (wersja 0.7.1, po beta.51). Atakowane: API roju, panel w przeglądarce, uprawnienia ról, pliki, wejścia (fuzzing). Aplikacje Android i Windows – tylko przegląd kodu.

## Znalezione i naprawione

| # | Waga | Problem | Jak wywołać (przed poprawką) | Poprawka |
|---|------|---------|------------------------------|----------|
| 1 | **Krytyczna** | **CSRF → wykonanie dowolnego programu.** Urządzenie ufa samemu sobie (127.0.0.1 = administrator bez klucza), a rdzeń przyjmował żądania z dowolnej strony internetowej. | Strona otwarta w przeglądarce na urządzeniu roju wysyła `POST http://127.0.0.1:7700/api/local/config` (text/plain) z narzędziem `/bin/sh -c …`, potem `POST /api/jobs` – program się uruchamia (potwierdzone). Tą samą drogą: konto administratora, a przed konfiguracją – dołączenie urządzenia do obcego roju. | Żądania z innych stron (nagłówki `Origin`, `Sec-Fetch-Site`) są odrzucane przed obsługą (`security.go`). |
| 2 | **Krytyczna** | **DNS rebinding → kradzież klucza roju.** Strona kieruje swoją domenę na 127.0.0.1 i czyta panel jako „ta sama strona”. | `GET /api/hello` albo `/api/join-info` z nagłówkiem `Host: zla-strona.pl` zwracało klucz roju. | Prawa „tego urządzenia” tylko gdy panel otwarto jako `localhost`/`127.0.0.1`/`::1` i żądanie nie pochodzi z innej strony. |
| 3 | Wysoka | **XSS przez pliki** – plik HTML/SVG wgrany przez zwykłego użytkownika i otwarty w podglądzie działał w adresie panelu i mógł odczytać klucz administratora. | Użytkownik wgrywa `x.html` ze skryptem, administrator klika podgląd. | Pliki z aktywną treścią (HTML, SVG, XML…) w podglądzie dostają `Content-Security-Policy: sandbox` – osobny, pusty adres bez dostępu do panelu. |
| 4 | Wysoka | **Operator mógł uruchomić dowolny program** – zmiana polecenia narzędzia, folderów, programu silnika, folderu strony www. Rola operatora ma zarządzać urządzeniami, nie instalować programów. | Operator zapisuje narzędzie `/bin/sh` w ustawieniach urządzenia. | Zmiana programów i argumentów narzędzi, folderów urządzenia, ścieżek i argumentów llama.cpp, adaptera LoRA, folderu i repozytorium strony, serwerów zewnętrznych i adresu SearXNG – tylko administrator. |
| 5 | Średnia | Brak nagłówków ochronnych: panel można było osadzić w ramce (clickjacking), adres z `?key=` mógł wyciec w nagłówku Referer. | – | `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`. |
| 6 | Średnia | Logowanie: bez zalogowania można było wysłać 64 MB danych; po czasie odpowiedzi dało się odróżnić istniejące nazwy kont; lista nieudanych prób rosła bez końca. | – | Limit 16 KB, takie samo sprawdzenie hasła dla nieistniejących kont, czyszczenie starych wpisów. |
| 7 | Niska | Serwer zgodny z Ollamą i serwer strony www bez limitu czasu na nagłówki (Slowloris). | – | `ReadHeaderTimeout` 15 s. |
| 8 | Niska | Hostowana strona www udostępniała pliki ukryte (`.git`, `.env`). | `GET /.git/config` | Ścieżki z elementem zaczynającym się od kropki → 404. |
| 9 | Niska | Zepsuty albo wrogi serwer zewnętrzny mógł wysłać nieskończenie długi wiersz – rosnąca pamięć. | – | Limit 16 MB na wiersz strumienia. |
| 10 | Niska | Windows: ścieżka folderu wstawiana do skryptu PowerShell (typograficzne cudzysłowy ‘ ’ PowerShell traktuje jak `'`). | – | Teksty przez zmienne środowiskowe. |
| 11 | Niska | Klucze API porównywane nie w stałym czasie. | – | `subtle.ConstantTimeCompare`. |

Testy regresji: `core/security_test.go` (CSRF, rebinding, uprawnienia operatora, piaskownica plików, pliki ukryte), `core/fuzz_sec_test.go` (czytnik GGUF, strumień odpowiedzi).

## Do decyzji (nie zmienione)

1. ~~**Wersja Go w CI: 1.22**~~ – **zrobione:** CI buduje na Go 1.26 (wspierane, z poprawkami bezpieczeństwa); minimalny macOS podniesiony do 12. Go 1.26 dostaje poprawki do wydania Go 1.28 (luty 2027); Go 1.27 wymaga już macOS 13.
2. **Panel przez zwykłe HTTP w sieci** – hasło i sesja idą jawnym tekstem przez Wi‑Fi. Zalecenie: panel także po HTTPS (rdzeń ma już własny urząd certyfikacji dla połączeń między urządzeniami).
3. **Klucz w adresie** (`?key=`) przy pobieraniu i podglądzie plików – zostaje w historii przeglądarki.
4. **Zaufanie do 127.0.0.1** – inne programy na tym samym urządzeniu (np. aplikacje na telefonie) mają prawa administratora bez klucza. Odznaczenie „Panel na samym urządzeniu (aplikacja, 127.0.0.1) bez logowania” to wyłącza; można rozważyć to jako domyślne.
5. **Argumenty narzędzi** – wartość parametru zaczynająca się od `-` program może odczytać jako opcję (rola użytkownika). Zależy od narzędzia.
6. `/api/hello` bez logowania pokazuje wersje aplikacji, Go i llama.cpp (potrzebne do wykrywania urządzeń).

## Sprawdzone, bez problemów

- Hasła: PBKDF2‑SHA256, 210 000 iteracji, losowa sól; klucz roju i hasła porównywane w stałym czasie; tokeny sesji z `crypto/rand`; limit 8 nieudanych logowań na 5 minut.
- Wszystkie trasy API bez klucza z sieci → 401/403 (poza informacjami publicznymi i stroną panelu).
- Ścieżki: nazwy wgrywanych i pobieranych plików, modele, `../` – oczyszczane i sprawdzane względem folderu.
- Panel: złośliwe nazwy urządzenia, modelu, zadania, pliku, narzędzia i treść odpowiedzi modelu nie wykonują skryptu (sprawdzone w przeglądarce na wszystkich zakładkach).
- rpc-server domyślnie słucha tylko lokalnie, z sieci przez tunel TLS z kluczem roju.
- Wyścigi wątków (`go test -race`), fuzzing czytnika GGUF i parsera strumienia – bez błędów.
- Android: WebView bez dostępu do plików, most JS tylko dla panelu z 127.0.0.1, link `iamtheswarm://join` tylko wypełnia kreator (dołączenie wymaga kliknięcia).

## Ograniczenia testu

Narzędzia gosec, staticcheck i govulncheck nie były dostępne (zablokowany serwer modułów Go) – użyto `go vet`, `-race`, fuzzingu i ręcznego przeglądu. Aplikacji Android i Windows nie uruchamiano.

## Druga runda – Claude-BugHunter (grudzień 2026)

Przejście zestawem Claude-BugHunter (metodyka bug bounty / red team) pod kątem klas, których pierwsza runda nie drążyła: SSRF, przejścia po ścieżkach, IDOR między rolami, open redirect, wyścigi. Dwa nowe błędy – naprawione.

| # | Waga | Problem | Jak wywołać (przed poprawką) | Poprawka |
|---|------|---------|------------------------------|----------|
| 12 | Średnia | **Otwarte API w sieci LAN odsłaniało pliki roju.** Ustawienie „API bez klucza z sieci domowej” (`apiOpenLan`, domyślnie wyłączone) miało udostępniać tylko model AI, ale `/api/files/<id>/download` i `/view` przechodziły tą samą ścieżką – więc każdy w sieci LAN mógł bez klucza pobrać wgrane pliki i wyniki zadań całego roju (znając 48‑bitowy identyfikator pliku). | Włącz „API bez klucza z sieci”, potem `GET /api/files/<id>/download` bez klucza z adresu w sieci lokalnej. | Podgląd i pobieranie plików wymagają klucza API albo zalogowanej sesji nawet przy otwartym API; czat zostaje otwarty jak dotąd (`aiAuthKeyed`). |
| 13 | Średnia–niska | **SSRF przy pobieraniu modelu** (rola operatora). `/api/local/download` sprawdzało tylko schemat adresu – operator mógł zmusić urządzenie do połączenia z `169.254.169.254` (metadane chmury), `127.0.0.1` czy `::1`; żądanie szło też za przekierowaniami. | `POST /api/local/download {"url":"http://169.254.169.254/latest/meta-data/"}`. | Pobieranie odmawia połączenia z adresami loopback i link‑local (w tym metadanymi chmury) – sprawdzane przy łączeniu, więc działa też po przekierowaniu i przy DNS rebinding. Adresy LAN zostają dozwolone (hostowanie modelu na własnym serwerze w sieci to normalne użycie). |

Testy regresji: `TestFilesKeylessOpenLAN` (w zachowaniu serwera), `TestDownloadSSRFGuard`.

**Sprawdzone, bez problemów (druga runda):** przejścia po ścieżkach w `/internal/model-file`, pobieraniu i wgrywaniu (oczyszczanie nazw + kontrola prefiksu folderu); `/internal/file/<id>` używa identyfikatora tylko jako klucza mapy; host Hugging Face i adres wyszukiwarki są stałe albo zarezerwowane dla administratora; dostęp do plików i narzędzi sieciowych w granicach ról ustalonych w pierwszej rundzie.

## Trzecia runda – atak ofensywny na żywy rój (grudzień 2026)

Atak „czym się da” na uruchomiony rój 3 węzłów (harness symulacji): windykacja uprawnień między rolami, wyścigi, wstrzykiwanie do logów, nadużycie zasobów. **Nie znaleziono nowej luki.** Jedno zgłoszenie okazało się fałszywym trafieniem testu, dołożono jedno utwardzenie.

**Fałszywy alarm (zweryfikowany, nie jest luką).** Sonda „zwykły użytkownik → akcje admina” pokazała 200 na `PUT /api/settings`, `DELETE /api/nodes`, `POST /api/wake`. Przyczyną była wada samej sondy: nazwa konta `"u"` (1 znak) jest odrzucana (min. 2 znaki), logowanie się nie udawało, token był pusty, a żądania z `127.0.0.1` bez tokenu to z założenia administrator („panel na tym urządzeniu bez logowania”). Po powtórzeniu z poprawną nazwą i trybem „wymagaj logowania” prawdziwy użytkownik (poziom 2) dostaje **403** na wszystkich akcjach operatora/admina, a żądanie bez tokenu – **401**. Bramki ról działają poprawnie (operator też dostaje 403 na akcje admina).

**Utwardzenie – limit zadań w toku na konto.** Atak pokazał, że jedno konto przyjmowało bez ograniczeń kolejne zadania (300/300). Przejęte lub złośliwe konto mogło zapchać kolejkę roju. Dołożono limit: nie‑admin ma najwyżej `maxUserPendingJobs` (100) zadań w stanie *w kolejce / w toku / wstrzymane*; nadmiar → `429`. Admin bez limitu. Zadania zapisują teraz konto właściciela (pole `by`) – także do audytu. Test regresji: `TestPerUserJobCap`.

**Sprawdzone, bez problemów (trzecia runda):** trasy wewnętrzne (`/internal/*`) bez klucza → 401/403; 80 równoległych zadań – stabilnie; 20 równoczesnych zapisów ustawień – wersja rośnie spójnie, węzły żyją; znaki sterujące / CRLF w ścieżce nie rozbijają linii logu (maskowane); wgranie 50 MB i zła nazwa pliku – obsłużone; windykacja operator→admin i user→admin – zablokowana.

## Czwarta runda – intensywny atak + 1000 symulacji użycia (grudzień 2026)

Godzinna seria ataków rundami na żywy rój 3 węzłów (harness `attack2.py`, każda próba maksymalnie różna) oraz 1000 losowych, w miarę możliwości unikalnych symulacji użycia (`usage1000.py`). **Nie znaleziono żadnej nowej luki ani błędu.**

**Atak — ~75 000 prób, ~33 000 unikalnych scenariuszy, 0 realnych luk.** Pokryto: macierz kontroli dostępu (każda trasa × każda tożsamość: none/viewer/user/operator/admin/sfałszowana sesja/klucz roju – 0 obejść w każdej rundzie), path traversal, DNS-rebinding/obcy Host (0 trafień – obcy Host nieprzyjmowany jako lokalny admin), złośliwe pliki GGUF, sfałszowane tokeny sesji, bomby JSON, trasy wewnętrzne bez klucza, SSRF pobierania, cykl życia zadań (anuluj/ponów/pauza/wznów/usuń, także równolegle), nadużycie sesji (reuse po wylogowaniu/zmianie hasła/resecie przez admina – sesje poprawnie unieważniane przez `logoutUser`), uploady, fuzzing metod HTTP i nagłówków (w tym podrabianie `X-Swarm-User/Role` z zewnątrz – ignorowane bez klucza roju), zatruwanie RAG, proxy węzłów, warianty nazw logowania (homoglify/zero-width odrzucane; wielkość liter nierozróżniana to to samo konto, hasło nadal wymagane), burza prób dołączenia.

Kilka trafień „HIGH" po drodze okazało się **artefaktami samego harnessu** (destrukcyjny `PUT /api/settings {}` kluczem roju resetował `localAccess` do „otwarte", przez co localhost znów stawał się adminem) albo **zachowaniem z założenia** (logowanie bez rozróżniania wielkości liter). Każde potwierdzono deterministycznie: przy `localAccess='login'` sfałszowany token, długi bogus-bearer, podrobione nagłówki `X-Swarm-*` i homoglify nazw dają **401**. Harness uszczelniono, aby nie zgłaszał fałszywych trafień.

**1000 symulacji użycia – 0 błędów, 0 panik, 0 niespójności stanu.** Losowe sekwencje operacji (czat, zadania i akcje na nich, ustawienia, konta, RAG, uploady, modele, aktualizacje, odczyty stanu) na losowych węzłach, czasem równolegle, w ~22% z iniekcją awarii (zabicie obserwatora/koordynatora, awaryjne tryby narzędzia). Po każdej serii sprawdzano: brak paniki w logach, obecność koordynatora po ustaniu, poprawny typ wersji stanu, prawidłowe statusy zadań. Rój ani razu nie wymagał wymuszonego rebootu.

**Wniosek:** warstwa kontroli dostępu i odporność na nadużycia są solidne. Realne pozostają wyłącznie wcześniej zidentyfikowane punkty architektoniczne/konfiguracyjne: klucz roju przesyłany otwartym tekstem w LAN na trasach `/internal/*` (płaszczyzna sterowania nasłuchuje na wszystkich interfejsach) oraz uśpiona weryfikacja podpisu aktualizacji (`updatePubKey=""`). Dodano też limit zadań w toku na konto (commit `3abef63`).
