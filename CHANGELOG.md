# Historia zmian – I am THE SWARM

🇬🇧 [English](CHANGELOG.en.md) · 🇨🇳 [中文](CHANGELOG.zh.md) · 🇮🇳 [हिन्दी](CHANGELOG.hi.md) · 🇪🇸 [Español](CHANGELOG.es.md) · 🇫🇷 [Français](CHANGELOG.fr.md) · 🇺🇦 [Українська](CHANGELOG.uk.md)

Najnowsze zmiany są na górze. Pierwsza sekcja trafia automatycznie do opisu każdego wydania na GitHubie, więc przed wypchnięciem warto ją uzupełnić (we wszystkich plikach `CHANGELOG*.md`).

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
