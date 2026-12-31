#!/usr/bin/env bash
# Find the newest tag for one exact module directory.
set -euo pipefail

# usage: prints the command usage line.
usage() {
  echo "usage: bash tools/module-tag.sh latest <module-dir>" >&2
}

if [ "$#" -ne 2 ] || [ "$1" != "latest" ]; then
  usage
  exit 2
fi

mod="${2#./}"
mod="${mod%/}"
if [ -z "$mod" ] || [ "$mod" = "." ] || [[ "$mod" == /* ]] || [[ "$mod" == *..* ]]; then
  usage
  exit 2
fi

# Why: git tag --list lets `*` cross `/`, so a parent module's glob also lists its nested modules' tags; for-each-ref stops `*` at `/`.
versions=$(git for-each-ref --format='%(refname:lstrip=-1)' "refs/tags/${mod}/v[0-9]*")
if [ -n "$versions" ]; then
  here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
  number='(0|[1-9][0-9]*)'
  identifier='(0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*)'
  # Why: non-version tags must not reach the strict sorter, even when every tag is invalid.
  shape="^v${number}\.${number}\.${number}(-${identifier}(\.${identifier})*)?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$"
  latest=$(printf '%s\n' "$versions" | LC_ALL=C sed -nE "/${shape}/p" | bash "$here/semver-sort.sh" | tail -n 1)
  if [ -n "$latest" ]; then
    printf '%s\n' "${mod}/${latest}"
  fi
fi
