#!/usr/bin/env bash
# Recompute release asset checksums in tools/tool-versions.env.
set -euo pipefail
export LC_ALL=C

if [ "$#" -gt 1 ]; then
  printf 'usage: %s [pin-file]\n' "${0##*/}" >&2
  exit 2
fi

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PIN_FILE="${1:-tools/tool-versions.env}"
[ -f "$PIN_FILE" ] || { printf 'error: pin file not found: %s\n' "$PIN_FILE" >&2; exit 1; }
PIN_FILE="$(cd "$(dirname "$PIN_FILE")" && pwd)/$(basename "$PIN_FILE")"
PIN_DIR="$(dirname "$PIN_FILE")"
DOWNLOAD_DIR="$(mktemp -d)"
OUTPUT_TMP=""
trap 'rm -rf -- "$DOWNLOAD_DIR"; [ -z "$OUTPUT_TMP" ] || rm -f -- "$OUTPUT_TMP"' EXIT
CURL="${CURL_BIN:-curl}"

TOOLS=(
  'GITLEAKS_VERSION|GITLEAKS_LINUX_X64_SHA256|https://github.com/gitleaks/gitleaks/releases/download|gitleaks_{version}_linux_x64.tar.gz|gitleaks_{version}_checksums.txt'
  'OSV_SCANNER_VERSION|OSV_SCANNER_LINUX_X64_SHA256|https://github.com/google/osv-scanner/releases/download|osv-scanner_linux_amd64|osv-scanner_SHA256SUMS'
  'TRIVY_VERSION|TRIVY_LINUX_X64_SHA256|https://github.com/aquasecurity/trivy/releases/download|trivy_{version}_Linux-64bit.tar.gz|trivy_{version}_checksums.txt'
)

# Why: keep all diagnostics on stderr with the pin that caused the refusal.
die() {
  printf 'error: %s\n' "$1" >&2
  exit 1
}

DOWNLOAD_SECONDS="${TOOL_PINS_DOWNLOAD_SECONDS:-110}"
[[ "$DOWNLOAD_SECONDS" =~ ^[1-9][0-9]*$ ]] || die 'TOOL_PINS_DOWNLOAD_SECONDS must be a positive integer'

# Why: curl counts --max-time per attempt, and the workflow writes nothing after its own limit.
download_file() {
  local pin="$1" url="$2" out="$3"
  timeout -k 5 "$DOWNLOAD_SECONDS" "$CURL" -q --proto '=https' --proto-redir '=https' -fsSL --max-time 120 --retry 2 -o "$out" "$url" \
    || die "$pin: failed to download $url"
}

# Why: compare the checksum filename as a complete field, not as a substring.
checksum_for() {
  local pin="$1" asset="$2" checksums="$3" result reason
  result="$(awk -v asset="$asset" '
    {
      name = $2
      sub(/^\*/, "", name)
      if (name != asset) next
      count++
      value = $1
    }
    END {
      if (count == 0) { print "missing"; exit 1 }
      if (count > 1) { print "duplicate"; exit 1 }
      if (length(value) != 64 || value ~ /[^0-9A-Fa-f]/) { print "invalid"; exit 1 }
      print tolower(value)
    }
  ' "$checksums")" || {
    reason="$result"
    case "$reason" in
      missing) die "$pin: no exact entry in the checksum list for $asset" ;;
      duplicate) die "$pin: duplicate entries in the checksum list for $asset" ;;
      invalid) die "$pin: non-64-hex value in the checksum list for $asset" ;;
      *) die "$pin: could not read checksum list for $asset" ;;
    esac
  }
  printf '%s\n' "$result" || exit 1
}

# Why: download, validate and hash one release asset before any pin file write.
resolve_pin() {
  local pin="$1" version="$2" base="$3" asset="$4" checksum_name="$5"
  local asset_file="$DOWNLOAD_DIR/$pin.asset" checksum_file="$DOWNLOAD_DIR/$pin.checksums"
  local expected actual
  [[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "$pin: invalid version $version"
  download_file "$pin" "$base/v$version/$asset" "$asset_file" || exit 1
  download_file "$pin" "$base/v$version/$checksum_name" "$checksum_file" || exit 1
  expected="$(checksum_for "$pin" "$asset" "$checksum_file")" || exit 1
  actual="$(sha256sum "$asset_file")" || die "$pin: could not hash $asset"
  actual="${actual%% *}"
  [[ "$actual" =~ ^[0-9a-fA-F]{64}$ ]] || die "$pin: could not hash $asset"
  [ "$actual" = "$expected" ] || die "$pin: checksum mismatch for $asset"
  printf '%s\n' "$expected" || exit 1
}

# Why: replace only resolved checksum values and rename the same-directory temporary atomically.
write_pins() {
  local tmp
  CHANGED=0
  if [ "${#SED_ARGS[@]}" -eq 0 ]; then
    return 0
  fi
  tmp="$(mktemp "$PIN_DIR/.tool-versions.env.XXXXXX")" || die 'cannot create temporary pin file'
  OUTPUT_TMP="$tmp"
  sed -E "${SED_ARGS[@]}" "$PIN_FILE" > "$tmp" || die 'cannot render pin file'
  chmod --reference="$PIN_FILE" "$tmp" || die 'cannot preserve pin file mode'
  if cmp -s "$PIN_FILE" "$tmp"; then
    rm -f -- "$tmp"
    OUTPUT_TMP=""
    return 0
  fi
  mv -f -- "$tmp" "$PIN_FILE" || die 'cannot replace pin file'
  OUTPUT_TMP=""
  CHANGED=1
}

VERSIONS=()
SUM_PINS=()
BASES=()
ASSETS=()
CHECKSUM_NAMES=()
for entry in "${TOOLS[@]}"; do
  IFS='|' read -r ver_pin sum_pin base asset_tpl checksum_tpl <<< "$entry"
  version="$(bash "$HERE/tool-pin.sh" "$ver_pin" "$PIN_FILE")" || exit 1
  bash "$HERE/tool-pin.sh" "$sum_pin" "$PIN_FILE" > /dev/null || exit 1
  VERSIONS+=("$version")
  SUM_PINS+=("$sum_pin")
  BASES+=("$base")
  ASSETS+=("${asset_tpl//\{version\}/$version}")
  CHECKSUM_NAMES+=("${checksum_tpl//\{version\}/$version}")
done

SED_ARGS=()
FAILED_PINS=()
for i in "${!TOOLS[@]}"; do
  sum_pin="${SUM_PINS[$i]}"
  if new_sum="$(resolve_pin "$sum_pin" "${VERSIONS[$i]}" "${BASES[$i]}" "${ASSETS[$i]}" "${CHECKSUM_NAMES[$i]}")"; then
    SED_ARGS+=(-e "s|^(${sum_pin}=)[^[:space:]]+$|\1${new_sum}|")
  else
    FAILED_PINS+=("$sum_pin")
  fi
done

CHANGED=0
write_pins

if [ "${#FAILED_PINS[@]}" -gt 0 ]; then
  # Why: the workflow drops all output on a non-zero exit, a kept stale checksum still stops its installer, and the push of the written file starts the workflow again.
  if [ "$CHANGED" -eq 1 ]; then
    for failed_pin in "${FAILED_PINS[@]}"; do
      printf 'warning: %s kept its old checksum\n' "$failed_pin" >&2
    done
    exit 0
  fi
  exit 1
fi
