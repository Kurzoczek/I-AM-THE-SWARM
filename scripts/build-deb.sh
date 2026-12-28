#!/usr/bin/env bash
# Użycie: scripts/build-deb.sh <swarm-core dla Linuksa> <amd64|arm64|armhf|i386|riscv64> <wersja> [folder z llama.cpp]
set -euo pipefail
BIN="$1"; ARCH="$2"; VER="${3:-0.0.0}"; LLAMA="${4:-}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
PKG="$(mktemp -d)/iamtheswarm_${VER}_${ARCH}"
"$ROOT/scripts/stage-linux.sh" "$BIN" "$PKG" "$LLAMA"
mkdir -p "$PKG/DEBIAN"
install -m755 "$ROOT/linux/postinst" "$ROOT/linux/prerm" "$PKG/DEBIAN/"
cat > "$PKG/DEBIAN/control" <<CTL
Package: iamtheswarm
Version: ${VER}
Architecture: ${ARCH}
Maintainer: I am THE SWARM <https://github.com/repositories/1481436638>
Homepage: https://github.com/repositories/1481436638
Section: net
Priority: optional
Recommends: python3-pyqt6
Suggests: llama.cpp
Description: I am THE SWARM – klaster obliczeniowy z Twoich urządzeń
 Łączy komputery i telefony w sieci Wi-Fi w jeden rój: rozdziela zadania
 (czat LLM, obrazy, mowa, muzyka, usługi), przenosi pracę przy awarii urządzenia.
CTL
mkdir -p "$ROOT/dist"
dpkg-deb --build --root-owner-group "$PKG" "$ROOT/dist/"
