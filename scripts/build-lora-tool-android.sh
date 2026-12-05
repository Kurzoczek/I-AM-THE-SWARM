#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="${1:-$ROOT/dist}"
TAG="${LLAMA_TAG:-b12988}"
NDK="${ANDROID_NDK_HOME:-${ANDROID_NDK_ROOT:-}}"
WORK="${RUNNER_TEMP:-/tmp}/llama-lora-android"

if [ -z "$NDK" ] || [ ! -d "$NDK" ]; then
  echo "ANDROID_NDK_HOME is required" >&2
  exit 2
fi
mkdir -p "$OUT" "$WORK"
if [ ! -d "$WORK/src/.git" ]; then
  git clone --depth 1 --branch "$TAG" https://github.com/ggml-org/llama.cpp.git "$WORK/src"
fi
cmake -S "$WORK/src" -B "$WORK/build-arm64" \
  -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_TOOLCHAIN_FILE="$NDK/build/cmake/android.toolchain.cmake" \
  -DANDROID_ABI=arm64-v8a \
  -DANDROID_PLATFORM=android-24 \
  -DBUILD_SHARED_LIBS=OFF \
  -DLLAMA_BUILD_TESTS=OFF \
  -DLLAMA_BUILD_EXAMPLES=ON \
  -DLLAMA_CURL=OFF
cmake --build "$WORK/build-arm64" --config Release --target llama-finetune -j"$(nproc)"
SRC=$(find "$WORK/build-arm64" -type f -name llama-finetune -perm -111 | head -1)
[ -n "$SRC" ] && [ -f "$SRC" ]
cp "$SRC" "$OUT/llama-finetune-android-arm64"
