# Podpisywanie aktualizacji SWARM

GitHub Actions wymaga podpisania wszystkich zasobów przed opublikowaniem wydania. Brak
`SWARM_SIGN_KEY`, brak programu podpisującego albo błąd podpisywania zatrzymuje publikację.
Istniejące opublikowane wydania nie są zmieniane przez tę kontrolę.

## Role kluczy

- **Klucz prywatny**: Ed25519, 64 bajty, base64. W trybie automatycznym przechowywany jako
  sekret repozytorium `SWARM_SIGN_KEY`. Nie commituj klucza, nie pokazuj go w logach ani w czacie.
  Zachowaj bezpieczną kopię poza GitHubem.
- **Klucz publiczny**: Ed25519, 32 bajty, base64. Ustaw w panelu roju (ustawienia, klucz aktualizacji,
  `Settings.UpdateKey`). Klucz publiczny nie umożliwia tworzenia podpisów.

Generuj parę kluczy na zaufanym komputerze za pomocą `./swarm -genkey`. Jeśli istnieje już
używany klucz, nie zastępuj go nowym bez zaplanowania migracji klucza publicznego w urządzeniach.

## Weryfikacja

Każdy zasób aplikacji dostaje plik `<plik>.sig`: base64 podpisu Ed25519 wykonanego nad SHA-256
pliku. Urządzenie z ustawionym kluczem publicznym odrzuca brakujący lub niepoprawny podpis.
Przy pustym kluczu publicznym autentyczność nie jest weryfikowana; pozostaje kontrola SHA-256.

Automatyczne podpisywanie daje wygodę, ale zaufanie obejmuje konto GitHub, uprawnienia do
repozytorium i CI. Przejęcie środowiska zdolnego do korzystania z sekretu może umożliwić
podpisanie zmodyfikowanego pliku. Zabezpiecz dostęp do repozytorium i klucza prywatnego.

## Podpisywanie offline

`scripts/podpisz-wydanie.sh` jest narzędziem do ręcznego podpisywania w odrębnym, wcześniej
zaplanowanym procesie. Bieżący workflow nie dopuszcza publikacji bez podpisów. Uzupełnianie
podpisów w opublikowanych wydaniach nie jest możliwe, gdy GitHub wymusza niezmienność wydań;
w takim przypadku przygotuj kolejne podpisane wydanie.

Akcja zatwierdzania bety wymaga kompletu plików podpisów dla wszystkich zasobów. Sprawdza
obecność podpisów i ich deklarowany rozmiar, a kryptograficzna weryfikacja pozostaje zadaniem
aktualizatora na urządzeniu.
