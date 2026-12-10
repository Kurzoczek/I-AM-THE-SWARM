# Aktualizacje – bezpieczeństwo i odporność

Auto-aktualizacja to jedyny komponent, którego błąd jest nieodwracalny (po złej aktualizacji nie ma jak wysłać poprawki), więc ma osobne zabezpieczenia.

## 1. Podpisywanie (autentyczność, niezależnie od GitHuba)

Suma SHA-256 chroni tylko przed uszkodzeniem w transporcie – pochodzi z API GitHuba, więc kto podmieni wydanie, podmieni i sumę. Podpis kluczem, który istnieje tylko na maszynie wydającej, dowodzi, że build naprawdę jest nasz.

Domyślnie **wyłączone** (puste `updatePubKey` w `core/signing.go`) – aktualizacje działają na samej sumie SHA-256. Włączenie:

1. `swarm -genkey` — wypisze parę kluczy ed25519.
2. Klucz **prywatny** → sekret GitHub `SWARM_SIGN_KEY` (Ustawienia repo → Secrets → Actions). Nie commituj go.
3. Klucz **publiczny** → wklej do `updatePubKey` w `core/signing.go`, zbuduj i wydaj jeden build.

Od tej pory CI podpisuje każdy plik wydania (`<plik>.sig`), a urządzenia z wbudowanym kluczem publicznym instalują tylko podpisane. Plik bez poprawnego podpisu jest odrzucany (instalacja przerwana, plik usuwany).

## 2. Etapowe wdrożenie z kanarkiem

„Aktualizuj wszystkie” aktualizuje urządzenia **po kolei**, koordynator na końcu. Po każdym urządzeniu rój czeka, aż zgłosi się zdrowe na nowej wersji, zanim ruszy następne. Jeśli urządzenie **nie wstanie** (błąd albo brak odpowiedzi), wdrożenie się **zatrzymuje** – pozostałe urządzenia są pomijane, a w zdarzeniach pojawia się ostrzeżenie. Dzięki temu jeden zły build nie kładzie całego roju: sprawdzasz pierwszego „kanarka” i dopiero wtedy wznawiasz.

## 3. Powrót do poprzedniej wersji (rollback)

Przy wymianie samego pliku wykonywalnego (Linux/macOS/BSD bez usługi .deb) przed podmianą zapisujemy poprzedni plik jako `<exe>.prev` i znacznik. Jeśli nowa wersja wpada w pętlę restartów (nie wstanie zdrowo 3 razy z rzędu), aplikacja sama przywraca poprzedni plik i uruchamia się ponownie. Po 90 s stabilnego działania nowej wersji znacznik i kopia są kasowane. Windows i Android mają własne instalatory z danymi zachowanymi; .deb instaluje usługa systemowa.
