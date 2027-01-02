#!/usr/bin/env bash
# Package a module source archive with the repository LICENSE and its SHA-256 checksum.
#   usage: tools/release-package.sh ROOT MODULE VERSION OUT_DIR
#   needs: GNU tar, gzip, sha256sum, cmp, find, sort, awk
set -euo pipefail

# usage: prints the usage line and exits 2.
usage() {
  echo "usage: ${0##*/} ROOT MODULE VERSION OUT_DIR" >&2
  exit 2
}

# validate_operands ROOT MODULE VERSION OUT_DIR: checks CLI operands for empty or unsafe paths.
validate_operands() {
  if [ -z "$1" ] || [ -z "$2" ] || [ -z "$3" ] || [ -z "$4" ]; then
    usage
  fi
  case "/$2/" in
    *//* | */./* | */../*)
      echo "error: invalid module path '$2'" >&2
      exit 2
      ;;
  esac
  case "$3" in
    */*)
      echo "error: invalid version '$3'" >&2
      exit 2
      ;;
  esac
}

# validate_module_dir MOD_DIR: exits 2 when the module directory or its regular go.mod file is missing.
validate_module_dir() {
  local mod_dir="$1"
  if [ ! -d "$mod_dir" ]; then
    echo "error: $mod_dir: no such directory" >&2
    exit 2
  fi
  if [ -L "$mod_dir/go.mod" ] || [ ! -f "$mod_dir/go.mod" ]; then
    echo "error: $mod_dir/go.mod: no such file" >&2
    exit 2
  fi
}

# check_root_license ROOT_LICENSE: exits 1 when ROOT/LICENSE is missing, empty or a symlink.
check_root_license() {
  local root_license="$1"
  if [ -L "$root_license" ]; then
    echo "error: $root_license: symlink refused" >&2
    exit 1
  fi
  if [ ! -f "$root_license" ]; then
    echo "error: $root_license: no such file" >&2
    exit 1
  fi
  if [ ! -s "$root_license" ]; then
    echo "error: $root_license: empty file" >&2
    exit 1
  fi
}

# check_module_license ROOT_LICENSE MOD_LICENSE: exits 1 when a module's own LICENSE is not a byte-identical regular file.
check_module_license() {
  local root_license="$1" mod_license="$2"
  if [ -L "$mod_license" ]; then
    echo "error: $mod_license: symlink refused" >&2
    exit 1
  fi
  if [ ! -e "$mod_license" ]; then
    return 0
  fi
  if [ ! -f "$mod_license" ]; then
    echo "error: $mod_license: not a regular file" >&2
    exit 1
  fi
  if ! cmp -s -- "$root_license" "$mod_license"; then
    echo "error: $mod_license: differs from $root_license" >&2
    exit 1
  fi
}

# verify_archive TARBALL ROOT_LICENSE EXTRACTED: verifies the archive holds one ./LICENSE matching ROOT_LICENSE byte for byte.
verify_archive() {
  local tarball="$1" root_license="$2" extracted="$3"
  local list_out count
  if ! list_out="$(LC_ALL=C tar -tzf "$tarball")"; then
    echo "error: $tarball: failed to list archive" >&2
    return 1
  fi
  count="$(awk '$0 == "./LICENSE" { n++ } END { print n + 0 }' <<< "$list_out")"
  if [ "$count" -ne 1 ]; then
    echo "error: $tarball: expected 1 ./LICENSE entry, found $count" >&2
    return 1
  fi
  if ! LC_ALL=C tar -xOzf "$tarball" --no-wildcards ./LICENSE > "$extracted" 2>/dev/null; then
    echo "error: $tarball: failed to extract ./LICENSE" >&2
    return 1
  fi
  if ! cmp -s -- "$root_license" "$extracted"; then
    echo "error: $tarball: ./LICENSE differs from $root_license" >&2
    return 1
  fi
}

[ $# -eq 4 ] || usage

ROOT="$1"
MODULE="$2"
VERSION="$3"
OUT_DIR="$4"

validate_operands "$ROOT" "$MODULE" "$VERSION" "$OUT_DIR"

ROOT_CLEAN="${ROOT%/}"
if [ -z "$ROOT_CLEAN" ]; then
  ROOT_CLEAN="/"
fi

MOD_DIR="${ROOT_CLEAN%/}/$MODULE"
ROOT_LICENSE="${ROOT_CLEAN%/}/LICENSE"
MOD_LICENSE="$MOD_DIR/LICENSE"

validate_module_dir "$MOD_DIR"
check_root_license "$ROOT_LICENSE"
check_module_license "$ROOT_LICENSE" "$MOD_LICENSE"

# Why: GNU tar evaluates a second -C relative to the first unless both paths are absolute.
ROOT_ABS="$(cd -- "$ROOT_CLEAN" && pwd)"
MOD_ABS="$(cd -- "$MOD_DIR" && pwd)"
BASENAME="${MODULE//\//_}_${VERSION}_source"

WORK_DIR="$(mktemp -d)"
TARBALL=""
CHECKSUMS=""
PACKAGED_OK=0

# cleanup: removes temporary files and deletes partial outputs while preserving the exit status.
cleanup() {
  local rc=$?
  if ! rm -rf -- "$WORK_DIR"; then
    echo "warning: $WORK_DIR: not removed" >&2
  fi
  if [ "$PACKAGED_OK" -eq 0 ] && [ -n "$TARBALL" ]; then
    if ! rm -f -- "$TARBALL" "$CHECKSUMS"; then
      echo "error: $TARBALL: refused archive not removed" >&2
    fi
  fi
  exit "$rc"
}
trap cleanup EXIT

(
  cd -- "$MOD_ABS"
  find . -type f -not -path './LICENSE' -not -path './coverage.out' -not -name '*.out' -print0 \
    | LC_ALL=C sort -z
) > "$WORK_DIR/files.nul"

mkdir -p -- "$OUT_DIR"
OUT_ABS="$(cd -- "$OUT_DIR" && pwd)"
TARBALL="$OUT_ABS/${BASENAME}.tar.gz"
CHECKSUMS="$OUT_ABS/${BASENAME}.checksums.txt"

# Why: --mode fixes archive permissions across umasks and gzip -n omits header mtime and filename.
LC_ALL=C tar --owner=0 --group=0 --numeric-owner --mtime='@0' \
  --mode='u+rw,go=rX,a-s' --no-recursion \
  -cf - \
  -C "$ROOT_ABS" ./LICENSE \
  -C "$MOD_ABS" --null -T - < "$WORK_DIR/files.nul" \
  | gzip -n > "$TARBALL"

(
  cd -- "$OUT_ABS"
  sha256sum -- "${BASENAME}.tar.gz" > "${BASENAME}.checksums.txt"
)

if ! verify_archive "$TARBALL" "$ROOT_ABS/LICENSE" "$WORK_DIR/LICENSE.extracted"; then
  rm -f -- "$TARBALL" "$CHECKSUMS"
  exit 1
fi

PACKAGED_OK=1
printf '%s\n' "$BASENAME"
