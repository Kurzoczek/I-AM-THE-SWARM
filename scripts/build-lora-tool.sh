#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="${1:-$ROOT/dist}"
ARCH="${2:-$(uname -m)}"
TAG="${LLAMA_TAG:-b12988}"
WORK="${RUNNER_TEMP:-/tmp}/llama-lora"

mkdir -p "$OUT" "$WORK"
if [ ! -d "$WORK/src/.git" ]; then
  git clone --depth 1 --branch "$TAG" https://github.com/ggml-org/llama.cpp.git "$WORK/src"
fi

case "$ARCH" in
  amd64|x86_64)
    CMAKE_EXTRA=()
    TARGET_ARCH="amd64"
    ;;
  arm64|aarch64)
    CMAKE_EXTRA=(-DCMAKE_SYSTEM_PROCESSOR=aarch64 -DCMAKE_C_COMPILER=aarch64-linux-gnu-gcc -DCMAKE_CXX_COMPILER=aarch64-linux-gnu-g++ -DCMAKE_C_FLAGS=-march=armv8-a -DCMAKE_CXX_FLAGS=-march=armv8-a)
    TARGET_ARCH="arm64"
    ;;
  *)
    echo "Unsupported architecture: $ARCH" >&2
    exit 2
    ;;
esac

cmake -S "$WORK/src" -B "$WORK/build-$TARGET_ARCH" \
  -DCMAKE_BUILD_TYPE=Release \
  -DBUILD_SHARED_LIBS=OFF \
  -DLLAMA_BUILD_TESTS=OFF \
  -DLLAMA_BUILD_EXAMPLES=ON \
  -DLLAMA_CURL=OFF \
  "${CMAKE_EXTRA[@]}"
cmake --build "$WORK/build-$TARGET_ARCH" --config Release --target llama-finetune -j"$(nproc)"

SRC="$WORK/build-$TARGET_ARCH/bin/llama-finetune"
if [ ! -f "$SRC" ]; then
  SRC=$(find "$WORK/build-$TARGET_ARCH" -type f -name llama-finetune -perm -111 | head -1)
fi
[ -n "$SRC" ] && [ -f "$SRC" ]
cp "$SRC" "$OUT/llama-finetune-linux-$TARGET_ARCH"
