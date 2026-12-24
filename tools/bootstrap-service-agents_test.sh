#!/usr/bin/env bash
# Why: an agent guide sends its reader to the nearest guide above it, in the generated guides and in the tracked ones.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=tools/testlib.sh disable=SC1091
. "$HERE/testlib.sh"
REPO_ROOT="$(cd "$HERE/.." && pwd)"
WORK="$(mktemp -d)"
trap 'rm -rf -- "$WORK"' EXIT

# nearest_guide TREE GUIDE: print the path of the closest AGENTS.md in a folder above the guide's own folder.
nearest_guide() {
  local above
  above="$(dirname "$(dirname "$2")")"
  while [ "$above" != . ] && [ ! -f "$1/$above/AGENTS.md" ]; do
    above="$(dirname "$above")"
  done
  realpath -m -- "$1/$above/AGENTS.md"
}

# linked_guide TREE GUIDE: print the path that the first link to a guide above leads to.
linked_guide() {
  local target
  target="$(sed -nE '/\]\((\.\.\/)+AGENTS\.md\)/{s/^[^]]*\]\(((\.\.\/)+AGENTS\.md)\).*$/\1/p;q}' "$1/$2")"
  [ -n "$target" ] || { echo "no link to a guide above in $2" >&2; return 1; }
  realpath -m -- "$1/$(dirname "$2")/$target"
}

mkdir -p "$WORK/docs/upstream"
for folder in arr/plain metadata/video/deep metadata/game/own tools/bare; do
  mkdir -p "$WORK/$folder"
  : > "$WORK/$folder/go.mod"
done
touch "$WORK/AGENTS.md" "$WORK/arr/AGENTS.md" "$WORK/metadata/AGENTS.md" "$WORK/metadata/game/AGENTS.md"
(cd "$WORK" && bash "$HERE/bootstrap-service-agents.sh") > "$WORK/log"

while read -r folder want; do
  expect_output "$folder names the nearest guide" "$(realpath "$WORK/$want")" linked_guide "$WORK" "$folder/AGENTS.md"
  page="docs/upstream/${folder//\//-}.md"
  target="$(sed -nE 's/^- Details: \[.*\]\((.*)\)$/\1/p' "$WORK/$folder/AGENTS.md")"
  expect_output "$folder names its upstream page" "$(realpath -m "$WORK/$page")" realpath -m -- "$WORK/$folder/$target"
done <<'EOF'
arr/plain arr/AGENTS.md
metadata/video/deep metadata/AGENTS.md
metadata/game/own metadata/game/AGENTS.md
tools/bare AGENTS.md
EOF

checked=0
while IFS= read -r guide; do
  want="$(nearest_guide "$REPO_ROOT" "$guide")"
  got="$(linked_guide "$REPO_ROOT" "$guide")"
  if [ "$got" != "$want" ]; then
    echo "FAIL $guide: links to $got, the nearest guide is $want" >&2
    exit 1
  fi
  checked=$((checked + 1))
done < <(git -C "$REPO_ROOT" ls-files -- '*/go.mod' | sed 's#go\.mod$#AGENTS.md#' | while IFS= read -r guide; do
  if [ -f "$REPO_ROOT/$guide" ] && [ "$(dirname "$(dirname "$guide")")" != . ]; then echo "$guide"; fi
done)
[ "$checked" -gt 0 ] || { echo "FAIL no tracked service guide found" >&2; exit 1; }
echo "ok   $checked tracked service guides link to the nearest guide"
