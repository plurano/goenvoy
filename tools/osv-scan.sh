#!/usr/bin/env bash
# Why: all severities and no call analysis, because Scorecard VulnerabilitiesID counts every OSV entry for a required module whether or not code calls it.
set -euo pipefail
export LC_ALL=C

if [ "${BASH_VERSINFO[0]}" -lt 4 ]; then
  echo "osv-scan.sh: needs bash >= 4 (mapfile); macOS: install a current bash" >&2
  exit 2
fi

ROOT="$(git rev-parse --show-toplevel)"

OSV_SCANNER_VERSION="$(sed -n 's/^OSV_SCANNER_VERSION=//p' "$ROOT/tools/tool-versions.env")"
if [ -z "$OSV_SCANNER_VERSION" ]; then
  echo "osv-scan: OSV_SCANNER_VERSION missing in tools/tool-versions.env" >&2
  exit 2
fi

BIN="${OSV_SCANNER:-osv-scanner}"
if ! command -v "$BIN" >/dev/null; then
  echo "osv-scan: osv-scanner is not installed; install the version pinned as OSV_SCANNER_VERSION in tools/tool-versions.env" >&2
  exit 2
fi

got="$("$BIN" --version 2>/dev/null | sed -n 1p)" || got=""
if [ "$got" != "osv-scanner version: $OSV_SCANNER_VERSION" ]; then
  echo "osv-scan: osv-scanner version mismatch: want $OSV_SCANNER_VERSION, got ${got:-nothing}" >&2
  exit 2
fi

FILES=()
if [ "$#" -gt 0 ]; then
  for f in "$@"; do
    if [ ! -f "$f" ] || [ ! -r "$f" ]; then
      echo "osv-scan: cannot read $f" >&2
      exit 2
    fi
    FILES+=("$f")
  done
else
  mapfile -d '' -t FILES < <(git -C "$ROOT" ls-files -z -- '*go.mod')
  for i in "${!FILES[@]}"; do
    FILES[i]="$ROOT/${FILES[i]}"
  done
fi

if [ "${#FILES[@]}" -gt 2000 ]; then
  echo "osv-scan: more than 2000 go.mod files" >&2
  exit 2
fi

if [ "${#FILES[@]}" -eq 0 ]; then
  echo "osv-scan: no go.mod files found" >&2
  exit 2
fi

# Why: osv-scanner reads -L as parse-as:path; an empty parse-as keeps a path with a colon literal.
ARGS=(scan source --config "$ROOT/tools/go/osv-scanner.toml" --no-call-analysis=go)
for f in "${FILES[@]}"; do
  ARGS+=(-L ":$f")
done

if timeout 300 "$BIN" "${ARGS[@]}"; then
  exit 0
else
  status=$?
  if [ "$status" -eq 1 ]; then
    exit 1
  fi
  exit 2
fi
