#!/usr/bin/env bash
# Synthetic signer; never reads or generates a genuine signing key.
set -euo pipefail
helper=$(cd "$(dirname "$0")/.." && pwd)/sign-release-assets.sh
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
cd "$work"
cat > signer <<'SIGNER'
#!/usr/bin/env bash
set -euo pipefail
[[ "$1" == -sign && -f "$2" && -n "${SWARM_SIGN_KEY:-}" ]]
case "${SIGNER_RESULT:-ok}" in
    ok) head -c 64 /dev/zero | base64 -w0 ;;
    fail) printf 'partial'; exit 7 ;;
    empty) exit 0 ;;
    invalid) printf 'not-base64!' ;;
    short) printf 'YQ==' ;;
esac
SIGNER
printf 'synthetic artifact a' > 'first artifact.bin'
printf 'synthetic artifact b' > second.bin
# Reproduce the permissions of a downloaded artifact.
chmod 0644 signer

SWARM_SIGN_KEY=synthetic-fixture bash "$helper" ./signer 'first artifact.bin' second.bin
[[ -x signer && -f 'first artifact.bin.sig' && -f second.bin.sig ]]
[[ $(base64 --decode < 'first artifact.bin.sig' | wc -c) -eq 64 ]]
[[ $(base64 --decode < second.bin.sig | wc -c) -eq 64 ]]
rm -- 'first artifact.bin.sig' second.bin.sig

expect_failure() {
    if "$@" > result.log 2>&1; then
        echo "Expected signing gate to reject invalid configuration" >&2
        exit 1
    fi
    [[ ! -e 'first artifact.bin.sig' ]]
    shopt -s nullglob
    local remnants=( *.sig.tmp.* )
    [[ ${#remnants[@]} -eq 0 ]]
}
expect_failure env SWARM_SIGN_KEY= bash "$helper" ./signer 'first artifact.bin'
expect_failure env SWARM_SIGN_KEY=synthetic-fixture bash "$helper" ./missing-signer 'first artifact.bin'
for outcome in fail empty invalid short; do
    expect_failure env SWARM_SIGN_KEY=synthetic-fixture SIGNER_RESULT="$outcome" bash "$helper" ./signer 'first artifact.bin'
done
expect_failure env SWARM_SIGN_KEY=synthetic-fixture bash "$helper" ./signer missing.bin
echo "Signing gate: all synthetic checks passed."
