# Instrukcje dla GitHub Copilot – I am THE SWARM

- Plan pracy i stan projektu: **`docs/PLAN-PRACY.md`** – czytaj go na początku każdej sesji i odhaczaj zrobione punkty.
- Z użytkownikiem rozmawiaj **po polsku**. Nowe komentarze w kodzie i wiadomości commitów pisz **po angielsku**.
- Nie używaj ani nie proponuj sterowania komputerem użytkownika.
- Nazwę każdej nowej aplikacji ustala użytkownik.
- Przed zmianą interfejsu pokaż kilka wariantów do wyboru (formularz wielokrotnego wyboru) i poczekaj na wybór.
- Buduj i wypychaj na `main` tylko na wyraźny sygnał użytkownika – każde wypchnięcie na `main` tworzy wydanie beta.
- Nie commituj sekretów (`*.jks`, `keystore.properties`, `sekrety-github.txt`, tokeny).
- Przed commitem: `cd core && gofmt -l . && go vet . && go test ./...`.
- Teksty interfejsu powstają po polsku; tłumaczenia w `core/web/i18n/<język>.json` przez narzędzia w `scripts/i18n/`.
