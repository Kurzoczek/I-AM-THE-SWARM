#!/usr/bin/env bash
# Użycie: scripts/build-llama-android.sh [arm64-v8a|armeabi-v7a|x86_64]
# Buduje llama-server i rpc-server z llama.cpp dla Androida i kopiuje je
# do aplikacji jako lib*.so. Wymaga Android NDK (zmienna ANDROID_NDK_HOME lub
# ANDROID_NDK_LATEST_HOME – na GitHub Actions ustawiona automatycznie) oraz cmake.
set -euo pipefail
TAG="${LLAMA_TAG:-b12988}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
ABI="${1:-arm64-v8a}"
OUT="$ROOT/android/app/src/main/jniLibs/$ABI"
WORK="${WORK:-$ROOT/build/llama-android}"
NDK="${ANDROID_NDK_HOME:-${ANDROID_NDK_LATEST_HOME:-}}"
if [ -z "$NDK" ] && [ -n "${ANDROID_HOME:-}" ] && [ -d "$ANDROID_HOME/ndk" ]; then
  NDK="$(ls -d "$ANDROID_HOME"/ndk/* | sort -V | tail -1)"
fi
[ -d "$NDK" ] || { echo "Nie znaleziono Android NDK (ustaw ANDROID_NDK_HOME)"; exit 1; }
echo "llama.cpp $TAG, NDK: $NDK, ABI: $ABI"
mkdir -p "$WORK" "$OUT"
if [ ! -d "$WORK/src" ]; then
  curl -fsSL "https://github.com/ggml-org/llama.cpp/archive/refs/tags/$TAG.tar.gz" -o "$WORK/llama.tar.gz"
  mkdir -p "$WORK/src" && tar xzf "$WORK/llama.tar.gz" -C "$WORK/src" --strip-components=1
fi
case "$ABI" in
  # ARMv8.2 + dotprod + fp16 (Snapdragon 6xx/7xx/8xx z ostatnich lat)
  arm64-v8a)   EXTRA="-DGGML_CPU_ARM_ARCH=armv8.2-a+dotprod+fp16" ;;
  armeabi-v7a) EXTRA="-DANDROID_ARM_NEON=ON" ;;
  *)           EXTRA="" ;;
esac
# shellcheck disable=SC2086
cmake -S "$WORK/src" -B "$WORK/build-$ABI" \
  -DCMAKE_TOOLCHAIN_FILE="$NDK/build/cmake/android.toolchain.cmake" \
  -DANDROID_ABI="$ABI" -DANDROID_PLATFORM=android-29 \
  -DCMAKE_BUILD_TYPE=Release -DBUILD_SHARED_LIBS=OFF \
  -DGGML_NATIVE=OFF $EXTRA \
  -DGGML_OPENMP=OFF -DGGML_RPC=ON -DLLAMA_CURL=OFF -DLLAMA_OPENSSL=OFF \
  -DLLAMA_BUILD_UI=OFF -DLLAMA_USE_PREBUILT_UI=OFF \
  -DLLAMA_BUILD_TESTS=OFF -DLLAMA_BUILD_EXAMPLES=OFF
# nazwa celu rpc-servera bywała różna w kolejnych wersjach llama.cpp (rpc-server, ggml-rpc-server)
RPC_T=$(grep -ohP 'set\(TARGET \K[A-Za-z0-9_-]*rpc-server' "$WORK/src/tools/rpc/CMakeLists.txt" "$WORK/src/examples/rpc/CMakeLists.txt" 2>/dev/null | head -1 || true)
RPC_T=${RPC_T:-rpc-server}
cmake --build "$WORK/build-$ABI" --config Release -j"$(nproc 2>/dev/null || echo 4)" --target llama-server "$RPC_T"
cp "$WORK/build-$ABI/bin/llama-server" "$OUT/libllama_server.so"
cp "$WORK/build-$ABI/bin/$RPC_T" "$OUT/librpc_server.so"
"$NDK"/toolchains/llvm/prebuilt/*/bin/llvm-strip "$OUT/libllama_server.so" "$OUT/librpc_server.so" || true
ls -la "$OUT"
