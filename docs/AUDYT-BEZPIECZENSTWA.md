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

1. **Wersja Go w CI: 1.22** – nie dostaje już poprawek bezpieczeństwa biblioteki standardowej (m.in. `net/http`, `crypto/x509`), a panel jest dostępny w sieci lokalnej. Obsługiwane wersje Go wymagają macOS 12 lub nowszego (README podaje macOS 11+). Zalecenie: podnieść Go i wymaganie macOS.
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
