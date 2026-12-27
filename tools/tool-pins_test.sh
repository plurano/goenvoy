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

STALE_GITLEAKS='0000000000000000000000000000000000000000000000000000000000000000'
STALE_OSV='1111111111111111111111111111111111111111111111111111111111111111'
STALE_TRIVY='2222222222222222222222222222222222222222222222222222222222222222'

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
  *gitleaks_*_linux_x64.tar.gz)
    [ "${STUB_HANG_GITLEAKS:-0}" = 0 ] || exec sleep 30
    cp "$STUB_GITLEAKS_ASSET" "$out"
    ;;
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
  *trivy_*_Linux-64bit.tar.gz)
    [ "${STUB_HANG_TRIVY:-0}" = 0 ] || exec sleep 30
    cp "$STUB_TRIVY_ASSET" "$out"
    ;;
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

# Why: create a pin fixture with specific checksums while keeping unrelated lines intact.
make_pin_file_with() {
  local path="$1" gitleaks_sha="$2" osv_sha="$3" trivy_sha="$4"
  make_pin_file "$path"
  sed -i \
    -e "s/^GITLEAKS_LINUX_X64_SHA256=.*/GITLEAKS_LINUX_X64_SHA256=$gitleaks_sha/" \
    -e "s/^OSV_SCANNER_LINUX_X64_SHA256=.*/OSV_SCANNER_LINUX_X64_SHA256=$osv_sha/" \
    -e "s/^TRIVY_LINUX_X64_SHA256=.*/TRIVY_LINUX_X64_SHA256=$trivy_sha/" \
    "$path"
}

# Why: run the updater with only the fixture curl binary and fake release data.
run_updater() {
  CURL_BIN="$WORK/curl" \
    STUB_GITLEAKS_ASSET="$GITLEAKS_ASSET" STUB_GITLEAKS_SUM="$GITLEAKS_SUM" \
    STUB_OSV_ASSET="$OSV_ASSET" STUB_OSV_SUM="$OSV_SUM" \
    STUB_TRIVY_ASSET="$TRIVY_ASSET" STUB_TRIVY_SUM="$TRIVY_SUM" \
    bash "$HERE/tool-pins.sh" "$WORK/tool-versions.env"
}

# Why: assert every refusal exits 1, emits no second misleading message, and leaves the pin file byte-identical.
refuse_unchanged() {
  local name="$1" needle="$2" forbidden="${3:-}" before="$WORK/before"
  local stderr="" status=0
  cp "$WORK/tool-versions.env" "$before"
  run_updater > "$WORK/stdout" 2> "$WORK/stderr" || status=$?
  stderr="$(cat -- "$WORK/stderr")"
  if [ "$status" -ne 1 ]; then
    printf 'FAIL %s: got status %s, want 1\n%s\n' "$name" "$status" "$stderr" >&2
    exit 1
  fi
  if [ -s "$WORK/stdout" ]; then
    printf 'FAIL %s: stdout was not empty\n' "$name" >&2
    exit 1
  fi
  case "$stderr" in
    *"$needle"*) ;;
    *)
      printf 'FAIL %s: stderr lacked "%s"\n%s\n' "$name" "$needle" "$stderr" >&2
      exit 1
      ;;
  esac
  if [ -n "$forbidden" ] && [[ "$stderr" == *"$forbidden"* ]]; then
    printf 'FAIL %s: stderr contained unexpected "%s"\n%s\n' "$name" "$forbidden" "$stderr" >&2
    exit 1
  fi
  cmp -s "$before" "$WORK/tool-versions.env" || {
    printf 'FAIL %s: pin file changed after refusal\n' "$name" >&2
    exit 1
  }
  printf 'ok   %s: refused (%s)\n' "$name" "$needle"
}

# Why: assert a partial tool failure updates the other tools, warns on stderr, and exits 0.
expect_partial_update() {
  local name="$1" error_needle="$2" failed_pin="$3"
  local want_gitleaks="$4" want_osv="$5" want_trivy="$6"
  local warning="warning: $failed_pin kept its old checksum"
  local stderr="" status=0
  run_updater > "$WORK/stdout" 2> "$WORK/stderr" || status=$?
  stderr="$(cat -- "$WORK/stderr")"
  if [ "$status" -ne 0 ]; then
    printf 'FAIL %s: got status %s, want 0\n%s\n' "$name" "$status" "$stderr" >&2
    exit 1
  fi
  if [ -s "$WORK/stdout" ]; then
    printf 'FAIL %s: stdout was not empty\n' "$name" >&2
    exit 1
  fi
  case "$stderr" in
    *"$error_needle"*) ;;
    *)
      printf 'FAIL %s: stderr lacked error "%s"\n%s\n' "$name" "$error_needle" "$stderr" >&2
      exit 1
      ;;
  esac
  case "$stderr" in
    *"$warning"*) ;;
    *)
      printf 'FAIL %s: stderr lacked "%s"\n%s\n' "$name" "$warning" "$stderr" >&2
      exit 1
      ;;
  esac
  if [ "$(grep -c '^error: ' "$WORK/stderr")" -ne 1 ]; then
    printf 'FAIL %s: want exactly one error line\n%s\n' "$name" "$stderr" >&2
    exit 1
  fi
  make_pin_file_with "$WORK/expected-partial" "$want_gitleaks" "$want_osv" "$want_trivy"
  cmp -s "$WORK/expected-partial" "$WORK/tool-versions.env" || {
    printf 'FAIL %s: resulting pin file did not match expected partial update\n' "$name" >&2
    exit 1
  }
  printf 'ok   %s: partial update (%s)\n' "$name" "$warning"
}

# Why: reserve time for hashing and writing even if both downloads per tool need the kill grace period.
fits_step_limit() {
  local script="$1" workflow="$2" limit
  limit="$(jq -e '.commands[] | select(.argv == ["bash", "tools/tool-pins.sh"]) | .timeout' "$workflow")" || return 1
  [[ "$limit" =~ ^[1-9][0-9]*$ ]] || return 1
  awk -F"'" -v limit="$limit" '
    /^DOWNLOAD_SECONDS="[$][{]TOOL_PINS_DOWNLOAD_SECONDS:-[1-9][0-9]*[}]"$/ {
      defaults++
      gsub(/[^0-9]/, "")
      seconds = $0
    }
    /^TOOLS=\($/ { arrays++; inside = 1; next }
    inside && /^\)$/ { inside = 0; next }
    inside && !/^[[:space:]]*(#|$)/ {
      if (NF != 3 || $1 !~ /^[[:space:]]*$/ || $3 !~ /^[[:space:]]*$/) malformed = 1
      entries++
    }
    END {
      if (defaults != 1 || arrays != 1 || inside || malformed || !entries) {
        print "expected one download default and one nonempty TOOLS array"
        exit 1
      }
      required = entries * 2 * (seconds + 5) + 60
      if (required > limit) {
        printf "downloads exceed step limit: need %d seconds, have %d\n", required, limit
        exit 1
      }
    }
  ' "$script"
}

WORKFLOW="$HERE/../.github/regenerate.json"
expect_pass fits_step_limit fits_step_limit "$HERE/tool-pins.sh" "$WORKFLOW"
sed '/^TOOLS=($/ { n; p; }' "$HERE/tool-pins.sh" > "$WORK/extra-tool.sh"
expect_refusal fourth_tool 'downloads exceed step limit' fits_step_limit "$WORK/extra-tool.sh" "$WORKFLOW"

write_curl_stub
make_pin_file "$WORK/tool-versions.env"
make_pin_file_with "$WORK/expected" "$GITLEAKS_SUM" "$OSV_SUM" "$TRIVY_SUM"
chmod 0640 "$WORK/tool-versions.env"
expect_pass stale_all run_updater
cmp -s "$WORK/tool-versions.env" "$WORK/expected" || {
  printf 'FAIL stale_all: resulting pin file did not match expected update\n' >&2
  exit 1
}
expect_output keeps_file_mode 640 stat -c %a "$WORK/tool-versions.env"
cp "$WORK/tool-versions.env" "$WORK/current"
expect_pass current run_updater
cmp -s "$WORK/tool-versions.env" "$WORK/current" || {
  printf 'FAIL current: pin file changed on repeat update\n' >&2
  exit 1
}

make_pin_file "$WORK/tool-versions.env"
export STUB_GITLEAKS_MODE=mismatch
expect_partial_update partial_gitleaks_mismatch \
  'GITLEAKS_LINUX_X64_SHA256: checksum mismatch' GITLEAKS_LINUX_X64_SHA256 \
  "$STALE_GITLEAKS" "$OSV_SUM" "$TRIVY_SUM"
unset STUB_GITLEAKS_MODE

make_pin_file "$WORK/tool-versions.env"
export STUB_FAIL_OSV=1
expect_partial_update partial_osv_download \
  'OSV_SCANNER_LINUX_X64_SHA256: failed to download' OSV_SCANNER_LINUX_X64_SHA256 \
  "$GITLEAKS_SUM" "$STALE_OSV" "$TRIVY_SUM"
unset STUB_FAIL_OSV

make_pin_file "$WORK/tool-versions.env"
export STUB_FAIL_TRIVY=1
expect_partial_update partial_trivy_download \
  'TRIVY_LINUX_X64_SHA256: failed to download' TRIVY_LINUX_X64_SHA256 \
  "$GITLEAKS_SUM" "$OSV_SUM" "$STALE_TRIVY"
unset STUB_FAIL_TRIVY

# Why: a timeout on the first tool must still allow both later checksums to update.
make_pin_file "$WORK/tool-versions.env"
STUB_HANG_GITLEAKS=1 TOOL_PINS_DOWNLOAD_SECONDS=1 expect_partial_update partial_gitleaks_hang \
  'GITLEAKS_LINUX_X64_SHA256: failed to download' GITLEAKS_LINUX_X64_SHA256 \
  "$STALE_GITLEAKS" "$OSV_SUM" "$TRIVY_SUM"

make_pin_file "$WORK/tool-versions.env"
STUB_HANG_TRIVY=1 TOOL_PINS_DOWNLOAD_SECONDS=1 expect_partial_update partial_trivy_hang \
  'TRIVY_LINUX_X64_SHA256: failed to download' TRIVY_LINUX_X64_SHA256 \
  "$GITLEAKS_SUM" "$OSV_SUM" "$STALE_TRIVY"

for seconds in 0 abc; do
  make_pin_file "$WORK/tool-versions.env"
  TOOL_PINS_DOWNLOAD_SECONDS="$seconds" refuse_unchanged bad_download_seconds 'TOOL_PINS_DOWNLOAD_SECONDS must be a positive integer'
done

make_pin_file "$WORK/tool-versions.env"
export STUB_TRIVY_MODE=mismatch
expect_partial_update partial_trivy_mismatch \
  'TRIVY_LINUX_X64_SHA256: checksum mismatch' TRIVY_LINUX_X64_SHA256 \
  "$GITLEAKS_SUM" "$OSV_SUM" "$STALE_TRIVY"
unset STUB_TRIVY_MODE

for planted in 'mismatch:checksum mismatch:' 'absent:no exact entry:checksum mismatch' \
  'suffix:no exact entry:checksum mismatch' 'prefix:no exact entry:checksum mismatch' \
  'duplicate:duplicate entries:checksum mismatch' 'invalid:non-64-hex value:checksum mismatch'; do
  IFS=':' read -r mode needle forbidden <<< "$planted"
  make_pin_file_with "$WORK/tool-versions.env" "$STALE_GITLEAKS" "$OSV_SUM" "$TRIVY_SUM"
  export STUB_GITLEAKS_MODE="$mode"
  refuse_unchanged "checksum_$mode" "GITLEAKS_LINUX_X64_SHA256: $needle" "$forbidden"
done
unset STUB_GITLEAKS_MODE

make_pin_file_with "$WORK/tool-versions.env" "$GITLEAKS_SUM" "$STALE_OSV" "$TRIVY_SUM"
export STUB_FAIL_OSV=1
refuse_unchanged download_second 'OSV_SCANNER_LINUX_X64_SHA256: failed to download' 'kept its old checksum'
unset STUB_FAIL_OSV

make_pin_file_with "$WORK/tool-versions.env" "$GITLEAKS_SUM" "$OSV_SUM" "$STALE_TRIVY"
export STUB_FAIL_TRIVY=1
refuse_unchanged download_trivy 'TRIVY_LINUX_X64_SHA256: failed to download' 'kept its old checksum'
unset STUB_FAIL_TRIVY

make_pin_file_with "$WORK/tool-versions.env" "$GITLEAKS_SUM" "$OSV_SUM" "$STALE_TRIVY"
export STUB_TRIVY_MODE=mismatch
refuse_unchanged trivy_checksum_mismatch 'TRIVY_LINUX_X64_SHA256: checksum mismatch' 'kept its old checksum'
unset STUB_TRIVY_MODE

make_pin_file "$WORK/tool-versions.env"
export STUB_GITLEAKS_MODE=mismatch STUB_FAIL_OSV=1 STUB_FAIL_TRIVY=1
refuse_unchanged all_three_fail 'TRIVY_LINUX_X64_SHA256: failed to download' 'kept its old checksum'
for expected_err in 'GITLEAKS_LINUX_X64_SHA256: checksum mismatch' 'OSV_SCANNER_LINUX_X64_SHA256: failed to download'; do
  grep -Fq "$expected_err" "$WORK/stderr" || {
    printf 'FAIL all_three_fail: stderr lacked "%s"\n' "$expected_err" >&2
    exit 1
  }
done
unset STUB_GITLEAKS_MODE STUB_FAIL_OSV STUB_FAIL_TRIVY

make_pin_file "$WORK/tool-versions.env"
sed -i 's/^GITLEAKS_VERSION=.*/GITLEAKS_VERSION=1.2/' "$WORK/tool-versions.env"
refuse_unchanged bad_version 'GITLEAKS_VERSION: invalid version 1.2'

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
