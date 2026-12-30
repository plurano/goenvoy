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
  # Why: sort -V puts `~` before the end of a version, so 2.9.0-rc.1 comes before 2.9.0; git allows no `~` in a tag.
  latest=$(printf '%s\n' "$versions" | sed 's/-/~/' | LC_ALL=C sort -V | tail -n 1 | tr '~' '-')
  printf '%s\n' "${mod}/${latest}"
fi
