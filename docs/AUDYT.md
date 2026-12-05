# Audyt bezpieczeństwa

## Zakres

Audyt obejmuje klucz roju, aktualizacje, role API, transport TLS, ścieżki plików, instalację programów, dane pamięci RAG i uprawnienia Androida.

## Istotne mechanizmy

- Klucz roju jest wymagany do większości ruchu wewnętrznego i API AI; interfejs lokalny ma dodatkową ochronę `localOnly`.
- Komunikacja między urządzeniami używa TLS/mTLS z certyfikatami podpisanymi przez klucz roju.
- Aktualizacje pobieranych paczek weryfikują skrót SHA-256 przed instalacją.
- Ścieżki modeli i udostępnianych folderów są porządkowane przez `filepath.Clean`; kod ogranicza wyjście poza wskazany katalog.
- Instalacja narzędzi korzysta z listy dozwolonych programów i sum kontrolnych.
- Pamięć RAG zapisuje dane lokalnie z uprawnieniami pliku ograniczającymi dostęp do właściciela.
- Włączenie aktualizacji bez pytania jest wyrażone przez mapę `UpdateSilent` przypisaną do konkretnego urządzenia i pozostaje widoczne w API ustawień.

## Zagadnienia do kontroli

1. **Klucz roju ma pełną władzę.** Klucz powinien zostać rozdzielony na osobne poświadczenia: administratora, operatora i API, zamiast jednego współdzielonego sekretu dla całego roju.
2. **`rpc-server` nie ma osobnego hasła.** Jego dostęp powinien pozostać ograniczony do tunelu TLS i sieci zaufanej; brakowało jawnego oznaczenia tej konfiguracji w każdej platformie.
3. **Rola operatora i API musi być stale audytowana.** Logowanie przez bezpośredni klucz roju nadal powinno być traktowane jako najwyższy poziom uprawnień.
4. **Ścieżki plików nadal wymagają testów fuzzujących.** Istnieją testy i mechanizmy ograniczające podmiankę katalogów, ale nie wszystkie endpointy mają identyczne testy pochodzenia ścieżki.
5. **Aktualizacje Androida mogą korzystać z podwyższonego trybu.** Włączenie ich nadal musi być jawnie potwierdzane i śledzone w zdarzeniach.
6. **Dane RAG i LoRA wymagają życia danych.** Dodano filtrowanie przed RAG i tryb prywatny; potrzebne są jeszcze zasady retencji, eksportu i trwałego usuwania.
7. **Android powinien okresowo ponawiać zgodę na optymalizację baterii i instalację.** Uprawnienia nie są gwarantowane na wszystkich wersjach systemu i producentach.

## Poprawki w tym zakresie

- Dodano filtrowanie haseł, kluczy API, numerów kart, PESEL, e-maili, telefonów i adresów IP przed zapisem RAG.
- Dodano tryb `Ta rozmowa jest prywatna`, który blokuje zapis do pamięci roju.
- Dodano lokalną listę zapisanych wpisów RAG i endpoint usuwania pojedynczego wpisu lub całej pamięci.
- Dodano przełącznik pracy przy wyłączonym ekranie na Pulpicie i w ustawieniach urządzenia.
- Android przekazuje `SWARM_LANG` do rdzenia i ma zasoby językowe dla wszystkich siedmiu języków.

## Pozostające prace

- Mechanizmy LoRA i okresowego treningu wymagają osobnego projektu, izolacji danych i kontroli zasobów. Dodano budowę narzędzi dla Linuxa, Windows, macOS i Androida w GitHub Actions; pełny test treningu i adaptera pozostaje po przygotowaniu zasobów.
- Dodano test replikacji i trwałego usunięcia wpisów RAG; należy go uruchomić z pełnym testem scalania klastra.
- Lista uprawnień ról API oraz testy endpointów ścieżek wymagają osobnego przeglądu przed wydaniem.
- Android i Windows wymagają pełnego końcowego builda na właściwych SDK/hostach.

## Poprawki po przeglądzie (05.12)

- **Usunięto wykonywanie dowolnego programu przez rolę operator** (`/api/local/lora` przyjmował ścieżkę „trenera” i ją uruchamiał).
- **Zapis ustawień z panelu nie nadpisuje już całej konfiguracji urządzenia** (wcześniej puste pola kasowały ustawienia silnika, serwery zewnętrzne i stronę WWW).
- **Nakładka LoRA ładowana tylko do modelu, dla którego powstała.**
- **Niezasypianie bez ponownego uruchamiania procesu** – wcześniejsze rozwiązanie mogło uruchomić aplikację podwójnie.
- **Filtr danych wrażliwych**: słowa „hasło/пароль/contraseña/密码…”, mniej fałszywych trafień przy zwykłych liczbach.
- Pamięć roju i wyszukiwanie dostępne dla roli „użytkownik” (osobne trasy z kontrolą roli), reszta `/api/local/*` nadal wymaga operatora.
- Do decyzji: wektory pamięci są replikowane w stanie klastra – przy tysiącach wpisów stan urośnie; rozważyć przechowywanie wektorów tylko lokalnie.
