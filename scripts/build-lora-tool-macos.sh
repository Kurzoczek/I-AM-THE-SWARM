#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="${1:-$ROOT/dist}"
ARCH="${2:-$(uname -m)}"
TAG="${LLAMA_TAG:-b12988}"
WORK="${RUNNER_TEMP:-/tmp}/llama-lora-macos-$ARCH"

mkdir -p "$OUT" "$WORK"
if [ ! -d "$WORK/src/.git" ]; then
  git clone --depth 1 --branch "$TAG" https://github.com/ggml-org/llama.cpp.git "$WORK/src"
fi
cmake -S "$WORK/src" -B "$WORK/build-$ARCH" \
  -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_OSX_ARCHITECTURES="$ARCH" \
  -DBUILD_SHARED_LIBS=OFF \
  -DLLAMA_BUILD_TESTS=OFF \
  -DLLAMA_BUILD_EXAMPLES=ON \
  -DLLAMA_CURL=OFF
cmake --build "$WORK/build-$ARCH" --config Release --target llama-finetune -j"$(sysctl -n hw.ncpu)"
SRC=$(find "$WORK/build-$ARCH" -type f -name llama-finetune -perm -111 | head -1)
[ -n "$SRC" ] && [ -f "$SRC" ]
cp "$SRC" "$OUT/llama-finetune-darwin-$ARCH"
