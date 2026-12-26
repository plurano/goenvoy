#!/usr/bin/env bash
# Exercise tools/tool-pins.sh against a local curl stub and isolated pin files.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=/dev/null
. "$HERE/testlib.sh"
WORK="$(mktemp -d)"
trap 'rm -rf -- "$WORK"' EXIT

GITLEAKS_ASSET="$WORK/gitleaks.asset"
OSV_ASSET="$WORK/osv.asset"
TRIVY_ASSET="$WORK/trivy.asset"
printf 'fake gitleaks archive\n' > "$GITLEAKS_ASSET"
printf 'fake osv scanner\n' > "$OSV_ASSET"
printf 'fake trivy archive\n' > "$TRIVY_ASSET"
GITLEAKS_SUM="$(sha256sum "$GITLEAKS_ASSET")"
GITLEAKS_SUM="${GITLEAKS_SUM%% *}"
OSV_SUM="$(sha256sum "$OSV_ASSET")"
OSV_SUM="${OSV_SUM%% *}"
TRIVY_SUM="$(sha256sum "$TRIVY_ASSET")"
TRIVY_SUM="${TRIVY_SUM%% *}"

# Why: serve deterministic release assets and checksum lists without network access.
write_curl_stub() {
  cat > "$WORK/curl" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
out=""
url=""
while [ "$#" -gt 0 ]; do
  if [ "$1" = '-o' ]; then
    out="$2"
    shift 2
  else
    url="$1"
    shift
  fi
done
[ -n "$out" ] && [ -n "$url" ] || exit 64
if [[ "$url" == *osv-scanner_linux_amd64 ]] && [ "${STUB_FAIL_OSV:-0}" = 1 ]; then
  exit 7
fi
if [[ "$url" == *trivy_*_Linux-64bit.tar.gz ]] && [ "${STUB_FAIL_TRIVY:-0}" = 1 ]; then
  exit 7
fi
case "$url" in
  *gitleaks_*_linux_x64.tar.gz) cp "$STUB_GITLEAKS_ASSET" "$out" ;;
  *gitleaks_*_checksums.txt)
    case "${STUB_GITLEAKS_MODE:-valid}" in
      valid) printf '%s  gitleaks_1.2.3_linux_x64.tar.gz\n' "$STUB_GITLEAKS_SUM" > "$out" ;;
      mismatch) printf '%064d  gitleaks_1.2.3_linux_x64.tar.gz\n' 0 > "$out" ;;
      absent) printf '%s  other.tar.gz\n' "$STUB_GITLEAKS_SUM" > "$out" ;;
      suffix) printf '%s  othergitleaks_1.2.3_linux_x64.tar.gz\n' "$STUB_GITLEAKS_SUM" > "$out" ;;
      prefix) printf '%s  gitleaks_1.2.3_linux_x64.tar.gz.other\n' "$STUB_GITLEAKS_SUM" > "$out" ;;
      duplicate) printf '%s  gitleaks_1.2.3_linux_x64.tar.gz\n%s  gitleaks_1.2.3_linux_x64.tar.gz\n' "$STUB_GITLEAKS_SUM" "$STUB_GITLEAKS_SUM" > "$out" ;;
      invalid) printf 'abc123  gitleaks_1.2.3_linux_x64.tar.gz\n' > "$out" ;;
      *) exit 64 ;;
    esac
    ;;
  *osv-scanner_linux_amd64) cp "$STUB_OSV_ASSET" "$out" ;;
  *osv-scanner_SHA256SUMS) printf '%s  osv-scanner_linux_amd64\n' "$STUB_OSV_SUM" > "$out" ;;
  *trivy_*_Linux-64bit.tar.gz) cp "$STUB_TRIVY_ASSET" "$out" ;;
  *trivy_*_checksums.txt)
    case "${STUB_TRIVY_MODE:-valid}" in
      valid) printf '%s  trivy_7.8.9_Linux-64bit.tar.gz\n' "$STUB_TRIVY_SUM" > "$out" ;;
      mismatch) printf '%064d  trivy_7.8.9_Linux-64bit.tar.gz\n' 0 > "$out" ;;
      *) exit 64 ;;
    esac
    ;;
  *) exit 64 ;;
esac
STUB
  chmod 0755 "$WORK/curl"
}

# Why: create a pin fixture with stale values and bytes unrelated to regeneration.
make_pin_file() {
  local path="$1"
  cat > "$path" <<'PINS'
# generated pin fixture
GITLEAKS_VERSION=1.2.3
GITLEAKS_LINUX_X64_SHA256=0000000000000000000000000000000000000000000000000000000000000000

# keep this unrelated pin byte-for-byte unchanged
OTHER_PIN=keep-this-byte
OSV_SCANNER_VERSION=4.5.6
OSV_SCANNER_LINUX_X64_SHA256=1111111111111111111111111111111111111111111111111111111111111111

TRIVY_VERSION=7.8.9
TRIVY_LINUX_X64_SHA256=2222222222222222222222222222222222222222222222222222222222222222
PINS
}

# Why: run the updater with only the fixture curl binary and fake release data.
run_updater() {
  CURL_BIN="$WORK/curl" \
    STUB_GITLEAKS_ASSET="$GITLEAKS_ASSET" STUB_GITLEAKS_SUM="$GITLEAKS_SUM" \
    STUB_OSV_ASSET="$OSV_ASSET" STUB_OSV_SUM="$OSV_SUM" \
    STUB_TRIVY_ASSET="$TRIVY_ASSET" STUB_TRIVY_SUM="$TRIVY_SUM" \
    bash "$HERE/tool-pins.sh" "$WORK/tool-versions.env"
}

# Why: assert every refusal leaves the input pin file byte-identical.
refuse_unchanged() {
  local name="$1" needle="$2" before="$WORK/before"
  cp "$WORK/tool-versions.env" "$before"
  expect_refusal "$name" "$needle" run_updater
  cmp -s "$before" "$WORK/tool-versions.env" || {
    printf 'FAIL %s: pin file changed after refusal\n' "$name" >&2
    exit 1
  }
}

write_curl_stub
make_pin_file "$WORK/tool-versions.env"
cp "$WORK/tool-versions.env" "$WORK/expected"
sed -i "s/^GITLEAKS_LINUX_X64_SHA256=.*/GITLEAKS_LINUX_X64_SHA256=$GITLEAKS_SUM/" "$WORK/expected"
sed -i "s/^OSV_SCANNER_LINUX_X64_SHA256=.*/OSV_SCANNER_LINUX_X64_SHA256=$OSV_SUM/" "$WORK/expected"
sed -i "s/^TRIVY_LINUX_X64_SHA256=.*/TRIVY_LINUX_X64_SHA256=$TRIVY_SUM/" "$WORK/expected"
expect_pass stale_all run_updater
cmp -s "$WORK/tool-versions.env" "$WORK/expected"
cp "$WORK/tool-versions.env" "$WORK/current"
expect_pass current run_updater
cmp -s "$WORK/tool-versions.env" "$WORK/current"

make_pin_file "$WORK/tool-versions.env"
for planted in 'mismatch:checksum mismatch' 'absent:no exact entry' 'suffix:no exact entry' \
  'prefix:no exact entry' 'duplicate:duplicate entries' 'invalid:non-64-hex value'; do
  export STUB_GITLEAKS_MODE="${planted%%:*}"
  refuse_unchanged "checksum_${planted%%:*}" "GITLEAKS_LINUX_X64_SHA256: ${planted#*:}"
done
unset STUB_GITLEAKS_MODE

make_pin_file "$WORK/tool-versions.env"
export STUB_FAIL_OSV=1
refuse_unchanged download_second 'OSV_SCANNER_LINUX_X64_SHA256: failed to download'
unset STUB_FAIL_OSV

make_pin_file "$WORK/tool-versions.env"
export STUB_FAIL_TRIVY=1
refuse_unchanged download_trivy 'TRIVY_LINUX_X64_SHA256: failed to download'
unset STUB_FAIL_TRIVY

make_pin_file "$WORK/tool-versions.env"
export STUB_TRIVY_MODE=mismatch
refuse_unchanged trivy_checksum_mismatch 'TRIVY_LINUX_X64_SHA256: checksum mismatch'
unset STUB_TRIVY_MODE

make_pin_file "$WORK/tool-versions.env"
sed -i 's/^GITLEAKS_VERSION=.*/GITLEAKS_VERSION=1.2/' "$WORK/tool-versions.env"
refuse_unchanged bad_version 'GITLEAKS_LINUX_X64_SHA256: invalid version 1.2'

make_pin_file "$WORK/tool-versions.env"
sed -i '/^OSV_SCANNER_VERSION=/d' "$WORK/tool-versions.env"
refuse_unchanged missing_pin 'OSV_SCANNER_VERSION: expected exactly one pin, found 0'

make_pin_file "$WORK/tool-versions.env"
sed -i '/^TRIVY_VERSION=/d' "$WORK/tool-versions.env"
refuse_unchanged missing_trivy_version 'TRIVY_VERSION: expected exactly one pin, found 0'

make_pin_file "$WORK/tool-versions.env"
sed -i '/^OSV_SCANNER_VERSION=/a OSV_SCANNER_VERSION=4.5.6' "$WORK/tool-versions.env"
refuse_unchanged duplicate_pin 'OSV_SCANNER_VERSION: expected exactly one pin, found 2'

make_pin_file "$WORK/tool-versions.env"
sed -i '/^TRIVY_LINUX_X64_SHA256=/d' "$WORK/tool-versions.env"
refuse_unchanged missing_trivy_sha256 'TRIVY_LINUX_X64_SHA256: expected exactly one pin, found 0'

make_pin_file "$WORK/tool-versions.env"
sed -i '/^TRIVY_LINUX_X64_SHA256=/a TRIVY_LINUX_X64_SHA256=2222222222222222222222222222222222222222222222222222222222222222' "$WORK/tool-versions.env"
refuse_unchanged duplicate_trivy_sha256 'TRIVY_LINUX_X64_SHA256: expected exactly one pin, found 2'

make_pin_file "$WORK/tool-versions.env"
sed -i '/^GITLEAKS_LINUX_X64_SHA256=/d' "$WORK/tool-versions.env"
refuse_unchanged missing_gitleaks_sha256 'GITLEAKS_LINUX_X64_SHA256: expected exactly one pin, found 0'

make_pin_file "$WORK/tool-versions.env"
sed -i '/^OSV_SCANNER_LINUX_X64_SHA256=/d' "$WORK/tool-versions.env"
refuse_unchanged missing_osv_scanner_sha256 'OSV_SCANNER_LINUX_X64_SHA256: expected exactly one pin, found 0'

echo 'tool-pins: all planted cases pass'
