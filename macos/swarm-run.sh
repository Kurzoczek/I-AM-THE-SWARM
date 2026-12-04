#!/bin/sh
# Pętla rdzenia: 64 = zakończ (odłączenie od roju), 75/76 = uruchom ponownie (zmiana roju, aktualizacja).
DIR="$(cd "$(dirname "$0")" && pwd)"
xattr -dr com.apple.quarantine "$DIR" 2>/dev/null
while true; do
  "$DIR/swarm-core" -autostart
  code=$?
  case $code in
    0|64) exit 0 ;;
    75|76) sleep 1 ;;
    *) sleep 3 ;;
  esac
done
