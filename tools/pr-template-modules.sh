#!/usr/bin/env bash
# Why: the PR template's module boxes went stale silently, so every box must name a top-level module directory and every such directory needs a box.
set -euo pipefail

readonly SECTION='## Module(s) Affected'
template="${1:-.github/pull_request_template.md}"

# template_boxes FILE: prints the sorted box names, ticked or not, inside the module section only, which ends at the next level-one or level-two heading; one line per box so duplicates show, nested names such as a/x included so the comparison reports them.
template_boxes() {
  awk -v section="$SECTION" '
    { sub(/\r$/, "") }
    /^##? / { inside = ($0 == section); next }
    inside && match($0, /^- \[[ xX]\] `[^`]+\/\.\.\.`/) {
      print substr($0, 8, RLENGTH - 12)
    }' "$1" | LC_ALL=C sort
}

# module_roots: prints the sorted first path component of every module directory from module-dirs.sh.
module_roots() {
  local dirs
  dirs=$(bash tools/module-dirs.sh --all) || {
    echo "pr-template-modules: tools/module-dirs.sh --all failed (run from the repository root)" >&2
    return 1
  }
  printf '%s\n' "$dirs" | awk -F/ '$1 != "" && $1 != "." { print $1 }' | LC_ALL=C sort -u
}

# missing_from LIST NAME: succeeds when the newline-separated LIST lacks NAME.
missing_from() {
  # Why: a here-string has no writer process, so grep -q stopping early cannot fail the test through SIGPIPE.
  ! grep -qxF -- "$2" <<<"$1"
}

if [ ! -f "$template" ]; then
  echo "pr-template-modules: template $template not found" >&2
  exit 1
fi
# Why: awk reads the whole file itself; a tr | grep -q pipe fails under pipefail when grep stops early on a large file.
if ! awk -v section="$SECTION" '{ sub(/\r$/, "") } $0 == section { found = 1 } END { exit !found }' "$template"; then
  echo "pr-template-modules: template $template has no section '$SECTION'" >&2
  exit 1
fi

all_boxes=$(template_boxes "$template")
boxes=$(uniq <<<"$all_boxes")
roots=$(module_roots)

status=0
while IFS= read -r name; do
  [ -n "$name" ] || continue
  echo "pr-template-modules: box $name/... is listed more than once" >&2
  status=1
done <<<"$(uniq -d <<<"$all_boxes")"
while IFS= read -r name; do
  [ -n "$name" ] || continue
  if missing_from "$roots" "$name"; then
    echo "pr-template-modules: box $name/... names no top-level module directory" >&2
    status=1
  fi
done <<<"$boxes"
while IFS= read -r name; do
  [ -n "$name" ] || continue
  if missing_from "$boxes" "$name"; then
    echo "pr-template-modules: top-level module directory $name has no box" >&2
    status=1
  fi
done <<<"$roots"
exit "$status"
