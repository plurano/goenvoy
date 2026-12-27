#!/usr/bin/env bash
# Read and validate one tool pin from tools/tool-versions.env as data.
set -euo pipefail
export LC_ALL=C

# Why: reject malformed CLI arguments with usage on stderr and status 2.
usage() {
  printf 'usage: %s NAME [pin-file]\n' "${0##*/}" >&2
  exit 2
}

# Why: keep all refusal diagnostics on stderr with status 1 and empty stdout.
die() {
  printf 'error: %s\n' "$1" >&2
  exit 1
}

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  usage
fi

NAME="$1"
[[ "$NAME" =~ ^[A-Z][A-Z0-9_]*$ ]] || usage

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if [ "$#" -eq 2 ]; then
  PIN_FILE="$2"
else
  PIN_FILE="$HERE/tool-versions.env"
fi
[ -f "$PIN_FILE" ] || die "pin file not found: $PIN_FILE"

case "$NAME" in
  *_VERSION|*_SHA256|*_DIGEST) ;;
  *) die "$NAME: unknown pin kind" ;;
esac

# Why: a shell declaration or indented assignment could hide a second pin from the prefix check.
RAW="$(awk -v prefix="${NAME}=" '
  /^$/ || /^#/ { next }
  !/^[A-Z][A-Z0-9_]*=/ { invalid = NR; exit }
  index($0, prefix) == 1 {
    count++
    if (count == 1) value = substr($0, length(prefix) + 1)
  }
  END {
    printf "%d\n%d\n%s.", invalid + 0, count + 0, value
  }
' "$PIN_FILE")" || die "$NAME: cannot read pin file"
INVALID_LINE="${RAW%%$'\n'*}"
[ "$INVALID_LINE" -eq 0 ] || die "invalid pin file line $INVALID_LINE"
RAW="${RAW#*$'\n'}"
COUNT="${RAW%%$'\n'*}"
[ "$COUNT" -eq 1 ] || die "$NAME: expected exactly one pin, found $COUNT"
VALUE="${RAW#*$'\n'}"
VALUE="${VALUE%.}"

case "$NAME" in
  *_VERSION)
    [[ "$VALUE" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "$NAME: invalid version $VALUE"
    ;;
  *_SHA256)
    [[ "$VALUE" =~ ^[0-9a-fA-F]{64}$ ]] || die "$NAME: invalid sha256 $VALUE"
    ;;
  *_DIGEST)
    [[ "$VALUE" =~ ^sha256:[0-9a-fA-F]{64}$ ]] || die "$NAME: invalid digest $VALUE"
    ;;
esac

printf '%s\n' "$VALUE"
