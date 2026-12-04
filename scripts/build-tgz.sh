#!/usr/bin/env bash
# Użycie: scripts/build-tgz.sh <swarm-core dla Linuksa> <amd64|arm64|…> [folder z llama.cpp]
# Archiwum dla dowolnej dystrybucji Linuksa: instalacja w katalogu domowym, bez uprawnień roota.
set -euo pipefail
BIN="$1"; ARCH="$2"; LLAMA="${3:-}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
D="$(mktemp -d)/IamTheSwarm"
mkdir -p "$D"
install -m755 "$BIN" "$D/swarm-core"
if [ -n "$LLAMA" ] && [ -f "$LLAMA/llama-server" ]; then mkdir -p "$D/llama"; cp -a "$LLAMA"/. "$D/llama/"; fi
install -m755 "$ROOT/linux/iamtheswarm-tray" "$D/"
install -m644 "$ROOT/linux/iamtheswarm.png" "$D/"
install -m755 "$ROOT/linux/install-home.sh" "$D/install.sh"
mkdir -p "$ROOT/dist"
tar -C "$(dirname "$D")" -czf "$ROOT/dist/IamTheSwarm-linux-$ARCH.tar.gz" IamTheSwarm
