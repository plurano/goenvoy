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
latest=$(git for-each-ref --count=1 --sort=-v:refname --format='%(refname:strip=2)' "refs/tags/${mod}/v[0-9]*")
if [ -n "$latest" ]; then
  printf '%s\n' "$latest"
fi
