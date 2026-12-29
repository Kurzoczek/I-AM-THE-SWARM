#!/usr/bin/env bash
# Required release-signing gate on the Linux CI runner.
set -euo pipefail

fail() { printf '::error::%s\n' "$1" >&2; exit 1; }

[[ $# -ge 2 ]] || fail "No signing executable or release files"
[[ -n "${SWARM_SIGN_KEY:-}" ]] || fail "SWARM_SIGN_KEY is missing; publication blocked"
signer=$1
shift
[[ -f "$signer" && ! -L "$signer" ]] || fail "Release signer is missing or not a regular file"
# actions/download-artifact resets file modes (including Linux executables).
chmod u+x -- "$signer" || fail "Cannot restore signer executable permission"
[[ -x "$signer" ]] || fail "Release signer is not executable"

tmp=
trap 'if [[ -n "$tmp" ]]; then rm -f -- "$tmp"; fi' EXIT
for file in "$@"; do
    [[ -f "$file" && ! -L "$file" && "$file" != *.sig && "$file" != *.sig.tmp.* ]] \
        || fail "Invalid release file"
    tmp=$(mktemp -- "$file.sig.tmp.XXXXXX")
    if ! "$signer" -sign "$file" > "$tmp"; then
        fail "Release signer failed; publication blocked"
    fi
    # Ed25519 signatures are exactly 64 bytes, encoded as standard base64.
    if ! count=$(base64 --decode < "$tmp" | wc -c) || [[ "$count" -ne 64 ]]; then
        fail "Invalid or empty release signature; publication blocked"
    fi
    mv -f -- "$tmp" "$file.sig"
    tmp=
    printf 'Signed %s\n' "$(basename -- "$file")"
done
