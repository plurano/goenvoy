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

MATCHES="$(sed -nE "s/^${NAME}=([^[:space:]]+)$/\1/p" "$PIN_FILE")" || die "$NAME: cannot read pin file"
if [ -n "$MATCHES" ]; then
  COUNT="$(printf '%s\n' "$MATCHES" | sed -n '$=')"
else
  COUNT=0
fi
[ "$COUNT" -eq 1 ] || die "$NAME: expected exactly one pin, found $COUNT"

case "$NAME" in
  *_VERSION)
    [[ "$MATCHES" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "$NAME: invalid version $MATCHES"
    ;;
  *_SHA256)
    [[ "$MATCHES" =~ ^[0-9a-fA-F]{64}$ ]] || die "$NAME: invalid sha256 $MATCHES"
    ;;
  *_DIGEST)
    [[ "$MATCHES" =~ ^sha256:[0-9a-fA-F]{64}$ ]] || die "$NAME: invalid digest $MATCHES"
    ;;
esac

printf '%s\n' "$MATCHES"
