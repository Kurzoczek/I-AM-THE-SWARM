#!/usr/bin/env bash
# Offline signing of a swarm release. Run this on YOUR OWN trusted machine — never in CI, so the
# private key never touches GitHub. GitHub stays a dumb file host; the swarm installs a release only
# if it carries a signature made with the private key matching the public key configured in the swarm
# (Settings.UpdateKey). A compromised GitHub account can swap a binary but cannot sign it.
#
# One-time setup:
#   1. Generate a key pair on this machine:   ./swarm -genkey
#   2. Keep the PRIVATE key secret here (e.g. a password manager). NEVER commit it, never put it in
#      a GitHub secret. Export it before running this script:   export SWARM_SIGN_KEY='<private b64>'
#   3. Set the PUBLIC key in the swarm: panel → ustawienia → klucz aktualizacji (Settings.UpdateKey),
#      once, at setup. From then on every device verifies updates against it.
#
# Per release:
#   SWARM_SIGN_KEY='<private b64>' scripts/podpisz-wydanie.sh <tag> [ścieżka-do-swarm]
# e.g.
#   SWARM_SIGN_KEY='...' scripts/podpisz-wydanie.sh v1.2.3-beta.60 ./swarm-linux-amd64
#
# Requires: gh (zalogowane do repo), oraz binarka swarm z opcją -sign (dowolna platforma).
set -euo pipefail

TAG="${1:-}"
SWARM_BIN="${2:-./swarm}"

if [ -z "$TAG" ]; then
  echo "Użycie: SWARM_SIGN_KEY='<klucz prywatny b64>' $0 <tag> [ścieżka-do-swarm]" >&2
  exit 2
fi
if [ -z "${SWARM_SIGN_KEY:-}" ]; then
  echo "Brak SWARM_SIGN_KEY w środowisku. Ustaw klucz PRYWATNY (base64) tylko lokalnie:" >&2
  echo "  export SWARM_SIGN_KEY='<klucz prywatny z ./swarm -genkey>'" >&2
  exit 2
fi
if [ ! -x "$SWARM_BIN" ]; then
  echo "Nie znaleziono wykonywalnej binarki swarm pod: $SWARM_BIN (podaj ścieżkę drugim argumentem)" >&2
  exit 2
fi
command -v gh >/dev/null || { echo "Brak 'gh' (GitHub CLI). Zainstaluj i zaloguj: gh auth login" >&2; exit 2; }

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
echo "Pobieram pliki wydania $TAG..."
gh release download "$TAG" --dir "$WORK" --pattern '*' || { echo "Nie udało się pobrać wydania $TAG" >&2; exit 1; }

shopt -s nullglob
signed=0
for f in "$WORK"/*; do
  base="$(basename "$f")"
  case "$base" in
    *.sig) continue ;;            # nie podpisujemy podpisów
  esac
  echo "Podpisuję $base..."
  SWARM_SIGN_KEY="$SWARM_SIGN_KEY" "$SWARM_BIN" -sign "$f" > "$f.sig"
  signed=$((signed + 1))
done

if [ "$signed" -eq 0 ]; then
  echo "Brak plików do podpisania w wydaniu $TAG." >&2
  exit 1
fi

echo "Wysyłam $signed podpis(ów) do wydania $TAG..."
gh release upload "$TAG" "$WORK"/*.sig --clobber

echo "Gotowe. Wydanie $TAG ma teraz podpisy .sig. Urządzenia z ustawionym kluczem publicznym"
echo "zainstalują wyłącznie te podpisane pliki."
