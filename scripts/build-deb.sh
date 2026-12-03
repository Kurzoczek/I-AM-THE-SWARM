#!/usr/bin/env bash
# Użycie: scripts/build-deb.sh <ścieżka do swarm-core dla Linuksa> <amd64|arm64> <wersja> [folder z llama.cpp]
set -euo pipefail
BIN="$1"; ARCH="$2"; VER="${3:-0.2.0}"; LLAMA="${4:-}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PKG="$(mktemp -d)/iamtheswarm_${VER}_${ARCH}"
mkdir -p "$PKG/DEBIAN" "$PKG/usr/lib/iamtheswarm" "$PKG/usr/bin" "$PKG/usr/share/applications" \
         "$PKG/usr/lib/systemd/user" "$PKG/usr/lib/systemd/system" "$PKG/usr/share/icons/hicolor/256x256/apps"
install -m755 "$BIN" "$PKG/usr/lib/iamtheswarm/swarm-core"
# wbudowany silnik: aplikacja sama jest serwerem modeli (bez instalowania llama.cpp osobno)
if [ -n "$LLAMA" ] && [ -f "$LLAMA/llama-server" ]; then
  mkdir -p "$PKG/usr/lib/iamtheswarm/llama"
  cp -a "$LLAMA"/. "$PKG/usr/lib/iamtheswarm/llama/"
  chmod 755 "$PKG/usr/lib/iamtheswarm/llama/"llama-* "$PKG/usr/lib/iamtheswarm/llama/"rpc-server 2>/dev/null || true
fi
install -m755 "$ROOT/linux/iamtheswarm" "$PKG/usr/bin/iamtheswarm"
install -m755 "$ROOT/linux/iamtheswarm-tray" "$PKG/usr/bin/iamtheswarm-tray"
mkdir -p "$PKG/etc/xdg/autostart"
install -m644 "$ROOT/linux/iamtheswarm-tray.desktop" "$PKG/etc/xdg/autostart/"
install -m644 "$ROOT/linux/iamtheswarm.desktop" "$PKG/usr/share/applications/"
install -m644 "$ROOT/linux/iamtheswarm.service" "$PKG/usr/lib/systemd/user/"
install -m644 "$ROOT/linux/iamtheswarm-update.path" "$ROOT/linux/iamtheswarm-update.service" "$PKG/usr/lib/systemd/system/"
install -m755 "$ROOT/linux/postinst" "$ROOT/linux/prerm" "$PKG/DEBIAN/"
install -m644 "$ROOT/linux/iamtheswarm.png" "$PKG/usr/share/icons/hicolor/256x256/apps/iamtheswarm.png"
cat > "$PKG/DEBIAN/control" <<CTL
Package: iamtheswarm
Version: ${VER}
Architecture: ${ARCH}
Maintainer: I am THE SWARM
Section: net
Priority: optional
Recommends: python3-pyqt6
Suggests: llama.cpp
Description: I am THE SWARM – klaster obliczeniowy z Twoich urządzeń
 Łączy komputery i telefony w sieci Wi-Fi w jeden rój: rozdziela zadania
 (czat LLM, ACE-Step i inne narzędzia), przenosi pracę przy awarii urządzenia.
CTL
mkdir -p "$ROOT/dist"
dpkg-deb --build --root-owner-group "$PKG" "$ROOT/dist/"
