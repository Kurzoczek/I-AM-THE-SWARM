#!/usr/bin/env bash
# Użycie: scripts/stage-linux.sh <swarm-core dla Linuksa> <folder docelowy> [folder z llama.cpp]
# Układa pliki aplikacji tak, jak trafią do systemu (wspólne dla .deb i .rpm).
set -euo pipefail
BIN="$1"; PKG="$2"; LLAMA="${3:-}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
mkdir -p "$PKG/usr/lib/iamtheswarm" "$PKG/usr/bin" "$PKG/usr/share/applications" "$PKG/etc/xdg/autostart" \
         "$PKG/usr/lib/systemd/user" "$PKG/usr/lib/systemd/system" "$PKG/usr/share/icons/hicolor/256x256/apps"
install -m755 "$BIN" "$PKG/usr/lib/iamtheswarm/swarm-core"
# wbudowany silnik: aplikacja sama jest serwerem modeli (bez instalowania llama.cpp osobno)
if [ -n "$LLAMA" ] && [ -f "$LLAMA/llama-server" ]; then
  mkdir -p "$PKG/usr/lib/iamtheswarm/llama"
  cp -a "$LLAMA"/. "$PKG/usr/lib/iamtheswarm/llama/"
  chmod 755 "$PKG/usr/lib/iamtheswarm/llama/"llama-* "$PKG/usr/lib/iamtheswarm/llama/"*rpc-server 2>/dev/null || true
fi
install -m755 "$ROOT/linux/iamtheswarm" "$PKG/usr/bin/iamtheswarm"
install -m755 "$ROOT/linux/iamtheswarm-tray" "$PKG/usr/bin/iamtheswarm-tray"
install -m644 "$ROOT/linux/iamtheswarm-tray.desktop" "$PKG/etc/xdg/autostart/"
install -m644 "$ROOT/linux/iamtheswarm.desktop" "$PKG/usr/share/applications/"
install -m644 "$ROOT/linux/iamtheswarm.service" "$PKG/usr/lib/systemd/user/"
install -m644 "$ROOT/linux/iamtheswarm-update.path" "$ROOT/linux/iamtheswarm-update.service" "$PKG/usr/lib/systemd/system/"
install -m644 "$ROOT/linux/iamtheswarm.png" "$PKG/usr/share/icons/hicolor/256x256/apps/iamtheswarm.png"
