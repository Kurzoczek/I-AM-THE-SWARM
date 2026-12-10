# I am THE SWARM

[Polski](README.pl.md) | [English](README.en.md) | [中文](README.zh.md) | [हिन्दी](README.hi.md) | [Español](README.es.md) | [Français](README.fr.md) | [Українська](README.uk.md) · 📝 [Historia zmian](CHANGELOG.md)

Klaster obliczeniowy z Twoich urządzeń: komputerów z Windows, Linuksem i macOS oraz telefonów z Androidem. Wszystko działa po Wi‑Fi. Każde urządzenie jest jednocześnie **agentem** (liczy zadania) i **koordynatorem** (gdy trzeba, przejmuje dowodzenie). Panel jest po polsku.

| System | Plik | Co jest w środku |
|---|---|---|
| Android 10+ | **APK**: `arm64` (większość telefonów), `armv7` (starsze 32-bit), `x86_64` (Chromebooki, emulatory), `universal` | rdzeń roju + wbudowany llama.cpp; panel, praca w tle, powiadomienia, autostart |
| Windows 10/11 | **instalator `setup.exe`** albo ZIP: `x64`, `arm64`, `x86` | panel w przeglądarce, ikona w zasobniku, autostart, wbudowany llama.cpp (x64, ARM64) |
| Debian / Ubuntu / Raspberry Pi OS | **.deb**: `amd64`, `arm64`, `armhf`, `i386`, `riscv64` | usługa użytkownika systemd, ikona w zasobniku, skrót w menu, wbudowany llama.cpp (amd64, arm64) |
| Fedora / openSUSE | **.rpm**: `x86_64`, `aarch64` | jak .deb |
| Inny Linux | **.tar.gz** + `install.sh` (`amd64`, `arm64`) | instalacja w katalogu domowym, bez sudo |
| macOS 12+ | **.app w ZIP**: `arm64` (Apple Silicon), `x64` (Intel) | agent launchd, panel w przeglądarce, wbudowany llama.cpp; aplikacja bez podpisu Apple |
| FreeBSD | sam rdzeń `swarm-freebsd-*` | dla zaawansowanych |

Pełna pomoc i samouczki są w samej aplikacji: zakładki **Pomoc**, **Samouczki** i **Informacje** w panelu.

## Zmiany w kolejnej wersji

- **Rój skupia się na AI:** usunięte usługi w kontenerach (Jellyfin, torrenty, Home Assistant, AdGuard, Syncthing, Vaultwarden, Immich, tunel Cloudflare, własne programy) wraz z instalacją Podmana, Dockera i cloudflared oraz udziały plików (NAS). Zostają: czat, modele, klaster modeli, pamięć i douczanie, wyszukiwanie w internecie, API, narzędzia AI, pliki wyników, strona WWW z GitHuba, rutyny AI i narzędzia sieciowe.
- Kontenery uruchomione przez starsze wersje nie są zatrzymywane – zarządzasz nimi Podmanem/Dockerem; programy uruchomione jako usługi natywne zostają zamknięte po aktualizacji.

## Nowości w 0.7.1

- **Modele producentów:** Google, OpenAI, Meta, Mistral AI, Cohere, DeepSeek (oficjalne repozytoria + wyszukiwanie wersji GGUF). Anthropic, Skild AI i Safe Superintelligence nie udostępniają wag – panel to wyjaśnia i (dla SSI eksperymentalnie, na własną odpowiedzialność) pokazuje wyłącznie oznaczone repozytoria nieoficjalne.
- **Cenzura przy każdym modelu do pobrania:** 🔓 nieocenzurowany / 🔒 z filtrem bezpieczeństwa / ◐ bazowy / ❔ nieznane – z uzasadnieniem; filtr „Cenzura” w wyszukiwarce.
- **Modele aplikacji muzycznych:** ACE-Step, acestep.cpp, audio.cpp, HOT-Step, MiniMax Music 3, YuE (YuE2 Studio), HeartMuLa.
- **Aktualizacje:** pytanie o instalację na każdym urządzeniu (Android – powiadomienie z przyciskami, Windows – okno, Linux – powiadomienie, macOS – okno), potwierdzenie w panelu; przed instalacją urządzenie dokańcza bieżące zadania.
- **Ponowne uruchomienie bez przerywania modeli:** po aktualizacji albo restarcie z panelu załadowany model i rpc-server działają dalej; nowy rdzeń je przejmuje.
- **Poprawki:** Android rozwiązuje nazwy w internecie (DNS) – aktualizacje i pobieranie modeli z telefonu; załącznik czatu nie daje już „HTTP 404” zaraz po wgraniu i nie przerywa rozmowy.

## Nowości w 0.7

- **Zakładka Narzędzia:** wszystkie narzędzia roju w jednym miejscu, edytor formularzowy zamiast JSON, szablony (obrazy i przeróbka obrazów – stable-diffusion.cpp, transkrypcja – whisper.cpp, czytanie tekstu – Piper, konwersja – FFmpeg, muzyka, wideo), kopiowanie narzędzi między urządzeniami, opcjonalne argumenty `[-i {image}]`, tekst na wejście programu.
- **Instalator programów:** rój sam instaluje programy potrzebne narzędziom i usługom – z wydań na GitHubie (bez uprawnień administratora, z kontrolą SHA-256), z menedżera pakietów Linuksa (apt/dnf/zypper/pacman przez usługę systemową), winget (Windows) albo Homebrew (macOS); także modele whisper i polskie głosy Piper.
- **Pomoc, Samouczki, Informacje:** opis każdej części aplikacji dopasowany do systemu, samouczki z przyciskami prowadzącymi w odpowiednie miejsce, wersje urządzeń i strona autora.
- **Dodawanie urządzenia:** drugi kod QR z adresem pobrania aplikacji dla wybranego systemu i architektury.
- **Czat:** brakujący załącznik ze starszej wiadomości nie blokuje rozmowy; obraz trafia tylko do modelu z plikiem mmproj, a gdy takiego nie ma – czytelny komunikat.

## Nowości w 0.3

- **Dodawanie urządzeń kodem QR:** Urządzenia → „+ Dodaj urządzenie” pokazuje kod QR. Telefon skanuje go zwykłym aparatem (otwiera się aplikacja i sama dołącza) albo przyciskiem w kreatorze; na komputerze wklejasz kod dołączenia albo klikasz link `iamtheswarm://…`.
- **Automatyczna rola:** przy pierwszym uruchomieniu aplikacja sama sprawdza, czy w sieci jest rój. Jeśli nie ma – zakłada nowy i zostaje koordynatorem; jeśli jest – dołącza jako element. Później rola koordynatora sama przechodzi na urządzenie, które najlepiej się do niej nadaje (np. PC na zasilaczu zamiast telefonu na baterii). Można to zmienić: Urządzenia → Ustawienia → Rola w roju.
- **Pula mocy:** każde urządzenie domyślnie udostępnia RAM i procesor (rpc-server ggml, w granicach limitów). Model, który nie mieści się na jednym urządzeniu, jest automatycznie dzielony między urządzenia. Narzędzia oparte na ggml dostają listę urządzeń puli w `{rpc}` / `SWARM_RPC`.
- **Własne API dla innych aplikacji AI** (zakładka API):
  - zgodne z OpenAI: `/v1/chat/completions`, `/v1/completions`, `/v1/embeddings`, `/v1/models`, `/v1/images/generations`, `/v1/audio/speech`, `/v1/audio/transcriptions`, `/v1/videos`;
  - muzyka: `/v1/music/generations`; dowolne zadania: `/v1/swarm/tasks`; możliwości roju: `/v1/swarm/capabilities`;
  - zgodne z Ollamą: `/api/chat`, `/api/generate`, `/api/tags`, `/api/embed`… (opcjonalnie na osobnym porcie, np. 11434);
  - wirtualne modele `swarm-chat`, `swarm-code`, `swarm-vision`, `swarm-embedding` – rój sam dobiera właściwy model;
  - osobne klucze API dla każdej aplikacji.
- **Funkcje dodatkowe** (zakładki Usługi i Sieć):
  - strona WWW z automatycznym wdrażaniem z GitHuba;
  - rutyny AI (zaplanowane zapytania, wynik jako plik);
  - narzędzia sieciowe: Wake on LAN, ping, DNS, trasa, skan portów, test prędkości Wi‑Fi między urządzeniami.

Na telefonie (APK) działają funkcje wbudowane (strona WWW, narzędzia, rutyny, API, pula mocy).

## Wersje beta
Każda zmiana wypchnięta na `main` jest automatycznie budowana i publikowana w Releases jako **beta** (przedpremierowa). Po przetestowaniu: zakładka **Actions → „Zatwierdź betę” → Run workflow** – beta staje się wersją stabilną.

## Struktura repozytorium

```
core/                    rdzeń roju (Go, bez zewnętrznych zależności) + panel WWW (core/web/index.html)
android/                 aplikacja Android (Kotlin, Gradle)
windows/IamTheSwarm/     aplikacja Windows (C#, .NET 8, WinForms – ikona w zasobniku, panel w przeglądarce)
windows/installer/       instalator Windows (Inno Setup)
linux/                   pliki paczki .deb (skrót, usługa systemd, ikona)
scripts/                 build-llama-android.sh (llama.cpp przez NDK), build-deb.sh
.github/workflows/       build.yml – GitHub Actions buduje wszystko
```

## Budowanie przez GitHub (zalecane)

1. Utwórz repozytorium na GitHubie i wgraj **całą zawartość** tego folderu („Add file → Upload files”, przeciągnij foldery).
   - **Uwaga:** przeglądarka może pominąć ukryty folder `.github`. Wtedy wybierz „Add file → Create new file”, wpisz nazwę `.github/workflows/build.yml` i wklej treść pliku.
2. Zakładka **Actions** → „Zbuduj wszystko” rusza sama po każdej zmianie (albo ręcznie: „Run workflow”).
3. Po około 15–25 minutach pliki są w wyniku przebiegu, w sekcji **Artifacts**:
   - `android` → `IamTheSwarm-android-arm64.apk`
   - `windows` → `IamTheSwarm-windows-x64-setup.exe` (instalator) i `IamTheSwarm-windows-x64.zip` (wersja przenośna)
   - `linux` → `iamtheswarm_*_amd64.deb`, `iamtheswarm_*_arm64.deb`
4. **Wydanie z plikami do pobrania:** utwórz tag `v0.2.0` (Releases → „Draft a new release” → nowy tag). Wszystkie pliki trafią do wydania.

Pierwsze budowanie silnika llama.cpp dla Androida trwa najdłużej. Potem jest brane z pamięci podręcznej. Wersję llama.cpp zmienisz w `LLAMA_TAG` w `build.yml`.

### Podpis APK (żeby aktualizacje instalowały się bez odinstalowania)
Bez tego każde budowanie podpisuje APK innym kluczem debug, więc przed instalacją nowej wersji trzeba odinstalować starą. Jednorazowo, na komputerze z Javą:
```
keytool -genkeypair -v -keystore swarm.jks -alias swarm -keyalg RSA -keysize 4096 -validity 10000
```
Potem w repozytorium: Settings → Secrets and variables → Actions → „New repository secret”:
- `ANDROID_KEYSTORE_BASE64` – zawartość pliku w base64:
  - Windows (PowerShell): `[Convert]::ToBase64String([IO.File]::ReadAllBytes("swarm.jks"))`
  - Linux: `base64 -w0 swarm.jks`
- `ANDROID_KEYSTORE_PASSWORD` – hasło magazynu kluczy
- `ANDROID_KEY_ALIAS` – `swarm`
- `ANDROID_KEY_PASSWORD` – hasło klucza

Pliku `swarm.jks` nie wgrywaj do repozytorium.

## Instalacja

**Android:** zainstaluj APK (zezwól na instalację z nieznanych źródeł). Przy pierwszym uruchomieniu:
- zezwól na powiadomienia;
- wyłącz optymalizację baterii (aplikacja sama o to zapyta);
- opcjonalnie nadaj „dostęp do plików”, żeby wyniki i modele trafiały do folderu `Swarm` w pamięci telefonu.

Na Androidzie 12+ ustaw dodatkowo przez adb, żeby system nie zabijał silnika liczącego w tle:
```
adb shell settings put global settings_enable_monitor_phantom_procs false
```

**Windows:** uruchom instalator `IamTheSwarm-windows-x64-setup.exe` (bez uprawnień administratora; instaluje do `%LOCALAPPDATA%\Programs\IamTheSwarm`, dodaje menu Start i – do wyboru – autostart). Wersja przenośna: rozpakuj ZIP w stałym miejscu i uruchom `IamTheSwarm.exe`.
- Panel roju otwiera się w domyślnej przeglądarce; aplikacja działa w tle jako ikona w zasobniku (dwuklik – panel, prawy przycisk – menu).
- Gdy zapora zapyta o `swarm-core`, zezwól na **sieć prywatną**.
- Odinstalowanie: Ustawienia → Aplikacje. Dane roju (ustawienia, modele, wyniki) zostają w `%LOCALAPPDATA%\IamTheSwarm`.

**Linux:**
```
sudo apt install ./iamtheswarm_*_amd64.deb
sudo apt install llama.cpp      # silnik (jeśli dostępny w Twojej dystrybucji)
```
Potem uruchom „I am THE SWARM” z menu. Rój działa jako usługa użytkownika: `systemctl --user status iamtheswarm`.

## Pierwsze uruchomienie
Na pierwszym urządzeniu kreator → „Utwórz nowy rój”. Na kolejnych → „Dołącz do istniejącego roju”: rój w Wi‑Fi pojawi się sam, wystarczy wkleić klucz roju (Urządzenia → „+ Dodaj urządzenie” na pierwszym urządzeniu).

Router: **wyłącz izolację klientów** (AP isolation). Porty: 7700/TCP, 7701/UDP; przy dzieleniu modeli także 50052/TCP.

## Budowanie lokalne (opcjonalnie)
- Rdzeń: `cd core && go build .` (Go 1.22+).
- Android (Android Studio z NDK i CMake):
  1. W `core`: `GOOS=android GOARCH=arm64 CGO_ENABLED=0 go build -o ../android/app/src/main/jniLibs/arm64-v8a/libswarm.so .`
  2. `scripts/build-llama-android.sh` (Linux/WSL).
  3. Otwórz folder `android` w Android Studio.
- Windows:
  1. Skopiuj `swarm-windows-amd64.exe` jako `windows/IamTheSwarm/core/swarm-core.exe`.
  2. `dotnet publish windows/IamTheSwarm -c Release -o publish`.
  3. Pliki llama.cpp dla Windows wrzuć do `publish/llama/`.
