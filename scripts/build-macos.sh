#!/usr/bin/env bash
# Użycie: scripts/build-macos.sh <swarm-core dla macOS> <arm64|x64> <wersja> <kompilacja> [folder z llama.cpp]
# Tworzy „I am THE SWARM.app” (bez podpisu Apple) spakowaną do IamTheSwarm-macos-<arch>.zip.
set -euo pipefail
BIN="$1"; ARCH="$2"; VER="${3:-0.0.0}"; BUILD="${4:-0}"; LLAMA="${5:-}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
W="$(mktemp -d)"; APP="$W/I am THE SWARM.app"
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
sed -e "s/@VER@/${VER%%~*}/" -e "s/@BUILD@/$BUILD/" "$ROOT/macos/Info.plist" > "$APP/Contents/Info.plist"
install -m755 "$ROOT/macos/iamtheswarm-launcher.sh" "$APP/Contents/MacOS/iamtheswarm"
install -m755 "$ROOT/macos/swarm-run.sh" "$APP/Contents/Resources/swarm-run.sh"
install -m755 "$BIN" "$APP/Contents/Resources/swarm-core"
if [ -n "$LLAMA" ] && [ -f "$LLAMA/llama-server" ]; then
  mkdir -p "$APP/Contents/Resources/llama"; cp -a "$LLAMA"/. "$APP/Contents/Resources/llama/"
fi
# ikona .icns z obrazka PNG 256×256 (format ICNS pozwala osadzić PNG jako „ic08”)
python3 - "$ROOT/linux/iamtheswarm.png" "$APP/Contents/Resources/iamtheswarm.icns" <<'PY'
import struct, sys
png = open(sys.argv[1], "rb").read()
chunk = b"ic08" + struct.pack(">I", 8 + len(png)) + png
open(sys.argv[2], "wb").write(b"icns" + struct.pack(">I", 8 + len(chunk)) + chunk)
PY
mkdir -p "$ROOT/dist"
(cd "$W" && zip -qry "$ROOT/dist/IamTheSwarm-macos-$ARCH.zip" "I am THE SWARM.app")
echo "OK IamTheSwarm-macos-$ARCH.zip"
