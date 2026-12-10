# Uwierzytelnianie i uprawnienia

Jeden model, spisany w jednym miejscu, bo to na styku poświadczeń powstawały błędy krytyczne (patrz `docs/AUDYT-BEZPIECZENSTWA.md`). Zmiany w tym obszarze rób świadomie i z testami (`core/authn_test.go`, `core/security_test.go` + symulacja w `scripts/symulacja-awarii`).

## Role (poziomy)

`viewer < user < operator < admin` (`core/users.go`: `roleLevel`, stałe `lvl*`). Niższy poziom nigdy nie robi tego, co wyższy.

## Poświadczenia (kto pyta) — `a.identity(r)`

Jedna funkcja rozpoznaje tożsamość żądania, w kolejności:
1. **Klucz klastra** (`Authorization: Bearer <klucz>`, `X-Swarm-Key`, `?key=`) → poziom admina. Jeśli żądanie przyszło przez inne urządzenie roju w imieniu zalogowanego (`X-Swarm-User`/`X-Swarm-Role`), bierzemy tę tożsamość.
2. **Sesja** (`sess-…`) → użytkownik i jego rola (o ile sesja nie wygasła i konto nie jest wyłączone).
3. **To urządzenie** — gdy ustawienie „dostęp lokalny” nie wymaga logowania, a żądanie jest z pętli zwrotnej i nie z innej strony (`trustedLocal`) → admin bez klucza.

Porównania kluczy i haseł są w stałym czasie (`subtle.ConstantTimeCompare`).

## Bramki (czego wymaga trasa)

- `need(poziom, h)` — panel/API roli: wymaga tożsamości ≥ poziom; po sprawdzeniu dopisuje `X-Swarm-User/Role`, więc dalej (np. do koordynatora) żądanie idzie już w czyimś imieniu.
- `localOrKey(h)` — trasy `/api/local/*`: przed konfiguracją tylko „to urządzenie”, po konfiguracji wymaga operatora.
- `aiAuth`/`aiAuthKeyed` — API zgodne z Ollama/OpenAI: klucz klastra, sesja albo klucz API; `aiAuth` dodatkowo przepuszcza bez klucza z sieci LAN, gdy włączono „API bez klucza z sieci” — ale `aiAuthKeyed` (podgląd/pobieranie plików) **nigdy** tego nie przepuszcza, żeby otwarte API nie rozdawało plików roju.
- `auth(h)` — trasy `/internal/*` między urządzeniami: wymaga klucza klastra (i szyfrowania, gdy włączone).
- `browserGuard` — przed wszystkim: blokuje żądania z innych stron (CSRF) i ustawia nagłówki ochronne.

## Zasady

- Nowa trasa zmieniająca stan: `need(co najmniej lvlUser)` albo wyższy; nigdy „goły” handler.
- Rzeczy groźne (programy narzędzi, foldery, ścieżki silnika, strona www, serwery zewnętrzne) — tylko admin (patrz `adminChangeReason`).
- Nie loguj poświadczeń (maskowanie w `core/logging.go`), nie wstawiaj klucza do adresów w logach.
