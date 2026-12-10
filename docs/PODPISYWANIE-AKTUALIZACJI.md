# Podpisywanie aktualizacji (model: własny klucz offline)

Rój instaluje nową binarkę tylko wtedy, gdy jest **podpisana Twoim kluczem prywatnym**, którego GitHub
nigdy nie widzi. Dzięki temu nie musisz ufać GitHubowi: przejęte konto może podmienić plik wydania,
ale nie potrafi go podpisać — a urządzenie sprawdza podpis **przed** instalacją i odrzuca wszystko bez
Twojego podpisu (zostaje przy obecnej, dobrej wersji).

## Role kluczy

- **Klucz prywatny** — sekret, trzymasz go tylko u siebie (menedżer haseł / klucz sprzętowy). Nigdy
  nie trafia do repozytorium ani do sekretów GitHub. Nim podpisujesz każde wydanie, lokalnie.
- **Klucz publiczny** — jawny, nie trzeba go szyfrować. Służy wyłącznie do *weryfikacji* podpisu.
  Ustawiasz go raz w konfiguracji roju (`Settings.UpdateKey`); zmiana tylko przez administratora i z
  wpisem w Zdarzeniach. Klucza publicznego nie da się użyć do podpisywania ani odtworzyć z niego
  klucza prywatnego.

Mechanizm: ed25519. Podpis jest nad SHA‑256 pliku. Plik podpisu to zasób wydania o nazwie
`<plik>.sig` (base64). Urządzenie weryfikuje: `ed25519.Verify(klucz_publiczny, sha256(plik), podpis)`.

## Jednorazowa konfiguracja

1. Wygeneruj parę kluczy na swojej maszynie:

   ```
   ./swarm -genkey
   ```

   Wypisze klucz **publiczny** i **prywatny** (base64).

2. Klucz **prywatny** zachowaj bezpiecznie u siebie. Nie commituj go, nie wrzucaj do sekretów GitHub.

3. Klucz **publiczny** ustaw w roju: panel → ustawienia → klucz aktualizacji (pole `updateKey`).
   Od tej chwili każde urządzenie weryfikuje aktualizacje tym kluczem. Puste pole = weryfikacja
   wyłączona (wraca sama kontrola SHA‑256).

## Przy każdym wydaniu

CI buduje pliki **bez podpisu** (sekret `SWARM_SIGN_KEY` celowo NIE jest ustawiony w repozytorium —
klucz zostaje offline). Po opublikowaniu wydania podpisujesz pliki lokalnie i dosyłasz `.sig`:

```
export SWARM_SIGN_KEY='<klucz prywatny base64>'
scripts/podpisz-wydanie.sh <tag> ./swarm-linux-amd64
```

Skrypt pobiera pliki wydania, podpisuje każdy z nich (`swarm -sign`) i wgrywa `<plik>.sig` z powrotem
do wydania. Urządzenia z ustawionym kluczem publicznym zainstalują wyłącznie te podpisane pliki.

> Jeśli zapomnisz podpisać wydania, urządzenia z ustawionym kluczem **odrzucą** je (bezpieczna
> odmowa) i zostaną przy obecnej wersji — nic złego się nie stanie, po prostu nie zaktualizują się do
> czasu dosłania podpisów.

## Co to chroni, a czego nie

- **Chroni** przed: przejęciem konta/CI GitHub, podmianą pliku w locie (MITM), zły/brak podpisu →
  odrzucenie. Klucz publiczny w konfiguracji jest korzeniem zaufania; jego zmiana wymaga admina i
  zostawia ślad w Zdarzeniach.
- **Nie chroni** przed: kradzieżą Twojego klucza **prywatnego**. Dlatego trzymaj go offline. Ryzyko
  przenosi się z „konta GitHub” (szeroka, trudna do upilnowania powierzchnia) na „Twój klucz
  prywatny” (wąska, kontrolowana). Opcjonalnie wymagaj ręcznego potwierdzenia każdej instalacji, aby
  nawet kradzież klucza nie wystarczyła bez człowieka przy przycisku.
