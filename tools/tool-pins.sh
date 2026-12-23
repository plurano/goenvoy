#!/usr/bin/env bash
# Recompute release asset checksums in tools/tool-versions.env.
set -euo pipefail

if [ "$#" -gt 1 ]; then
  printf 'usage: %s [pin-file]\n' "${0##*/}" >&2
  exit 2
fi

PIN_FILE="${1:-tools/tool-versions.env}"
PIN_FILE="$(cd "$(dirname "$PIN_FILE")" && pwd)/$(basename "$PIN_FILE")"
[ -f "$PIN_FILE" ] || { printf 'error: pin file not found: %s\n' "$PIN_FILE" >&2; exit 1; }
PIN_DIR="$(dirname "$PIN_FILE")"
DOWNLOAD_DIR="$(mktemp -d)"
OUTPUT_TMP=""
trap 'rm -rf -- "$DOWNLOAD_DIR"; [ -z "$OUTPUT_TMP" ] || rm -f -- "$OUTPUT_TMP"' EXIT
CURL="${CURL_BIN:-curl}"

# Why: keep all diagnostics on stderr with the pin that caused the refusal.
die() {
  printf 'error: %s\n' "$1" >&2
  exit 1
}

# Why: exact assignment matching rejects missing, duplicate, quoted and commented pin values.
read_pin() {
  local name="$1" matches count
  matches="$(sed -nE "s/^${name}=([^[:space:]]+)$/\1/p" "$PIN_FILE")" || die "$name: cannot read pin file"
  if [ -n "$matches" ]; then
    count="$(printf '%s\n' "$matches" | sed -n '$=')"
  else
    count=0
  fi
  [ "$count" -eq 1 ] || die "$name: expected exactly one pin, found $count"
  printf '%s\n' "$matches"
}

# Why: use the required HTTPS-only curl policy for every downloaded file.
download_file() {
  local pin="$1" url="$2" out="$3"
  "$CURL" -q --proto '=https' --proto-redir '=https' -fsSL --max-time 120 --retry 2 -o "$out" "$url" \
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
  printf '%s\n' "$result"
}

# Why: download, validate and hash one release asset before any pin file write.
resolve_pin() {
  local pin="$1" version="$2" base="$3" asset="$4" checksum_name="$5"
  local asset_file="$DOWNLOAD_DIR/$pin.asset" checksum_file="$DOWNLOAD_DIR/$pin.checksums"
  local expected actual
  [[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "$pin: invalid version $version"
  download_file "$pin" "$base$version/$asset" "$asset_file"
  download_file "$pin" "$base$version/$checksum_name" "$checksum_file"
  expected="$(checksum_for "$pin" "$asset" "$checksum_file")"
  actual="$(sha256sum "$asset_file")"
  actual="${actual%% *}"
  [ "$actual" = "$expected" ] || die "$pin: checksum mismatch for $asset"
  printf '%s\n' "$expected"
}

# Why: replace only the checksum values and rename the same-directory temporary atomically.
write_pins() {
  local tmp
  tmp="$(mktemp "$PIN_DIR/.tool-versions.env.XXXXXX")" || die 'cannot create temporary pin file'
  OUTPUT_TMP="$tmp"
  sed -E \
    -e "s|^(GITLEAKS_LINUX_X64_SHA256=)[^[:space:]]+$|\1$GITLEAKS_SUM|" \
    -e "s|^(OSV_SCANNER_LINUX_X64_SHA256=)[^[:space:]]+$|\1$OSV_SUM|" \
    -e "s|^(LYCHEE_LINUX_X64_SHA256=)[^[:space:]]+$|\1$LYCHEE_SUM|" \
    "$PIN_FILE" > "$tmp" || die 'cannot render pin file'
  chmod --reference="$PIN_FILE" "$tmp" || die 'cannot preserve pin file mode'
  if cmp -s "$PIN_FILE" "$tmp"; then
    rm -f -- "$tmp"
    OUTPUT_TMP=""
    return 0
  fi
  mv -f -- "$tmp" "$PIN_FILE" || die 'cannot replace pin file'
  OUTPUT_TMP=""
}

GITLEAKS_VERSION="$(read_pin GITLEAKS_VERSION)"
read_pin GITLEAKS_LINUX_X64_SHA256 > /dev/null
OSV_SCANNER_VERSION="$(read_pin OSV_SCANNER_VERSION)"
read_pin OSV_SCANNER_LINUX_X64_SHA256 > /dev/null
LYCHEE_VERSION="$(read_pin LYCHEE_VERSION)"
read_pin LYCHEE_LINUX_X64_SHA256 > /dev/null
GITLEAKS_SUM="$(resolve_pin GITLEAKS_LINUX_X64_SHA256 "$GITLEAKS_VERSION" \
  'https://github.com/gitleaks/gitleaks/releases/download/v' \
  "gitleaks_${GITLEAKS_VERSION}_linux_x64.tar.gz" \
  "gitleaks_${GITLEAKS_VERSION}_checksums.txt")"
OSV_SUM="$(resolve_pin OSV_SCANNER_LINUX_X64_SHA256 "$OSV_SCANNER_VERSION" \
  'https://github.com/google/osv-scanner/releases/download/v' \
  'osv-scanner_linux_amd64' 'osv-scanner_SHA256SUMS')"
LYCHEE_SUM="$(resolve_pin LYCHEE_LINUX_X64_SHA256 "$LYCHEE_VERSION" \
  'https://github.com/lycheeverse/lychee/releases/download/lychee-v' \
  'lychee-x86_64-unknown-linux-gnu.tar.gz' 'lychee-x86_64-unknown-linux-gnu.tar.gz.sha256')"
write_pins
