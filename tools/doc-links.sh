#!/usr/bin/env bash
# Check that every relative link and HTML href or src in tracked Markdown leads to a tracked file.
# lychee parses the Markdown and HTML; it runs offline, so web addresses are not requested.
# usage: tools/doc-links.sh [repository]
set -euo pipefail
export LC_ALL=C

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(git -C "${1:-$HERE}" rev-parse --show-toplevel)"

die() {
  printf 'doc-links: %s\n' "$1" >&2
  exit 2
}

WANT="$(sed -n 's/^LYCHEE_VERSION=//p' "$HERE/tool-versions.env")"
[ -n "$WANT" ] || die 'LYCHEE_VERSION missing in tools/tool-versions.env'
BIN="${LYCHEE:-lychee}"
command -v "$BIN" > /dev/null || die 'lychee is not installed; install the version pinned as LYCHEE_VERSION in tools/tool-versions.env'
GOT="$("$BIN" --version)" || die 'lychee --version failed'
[ "$GOT" = "lychee $WANT" ] || die "lychee version mismatch: want $WANT, got ${GOT:-nothing}"

# Why: Praetor renders this file, and its two links lead to Praetor's own docs. MEL category D, 120 days from 2026-12-24.
VENDOR_NOTE=tools/figures/third_party/interfig/VENDOR.md
VENDOR_UNTIL=2027-04-23

TREE="$(mktemp -d)"
trap 'rm -rf -- "$TREE"' EXIT
# Why: a copy that holds only tracked files makes a link to an ignored or untracked file fail here as it does in CI.
git -C "$ROOT" ls-files -z > "$TREE/.tracked"
mkdir "$TREE/repo"
tar -C "$ROOT" --null -T "$TREE/.tracked" -cf - | tar -C "$TREE/repo" -xf -

count=0
while IFS= read -r -d '' file; do
  case "$file" in
    "$VENDOR_NOTE")
      today="$(date -u +%F)"
      [[ "$today" > "$VENDOR_UNTIL" ]] || continue
      ;;
    *.md) ;;
    *.mdc)
      # Why: lychee reads an unknown extension as plain text and finds no Markdown links in it.
      cp -- "$TREE/repo/$file" "$TREE/repo/$file.md"
      file="$file.md"
      ;;
    *) continue ;;
  esac
  printf '%s\n' "$TREE/repo/$file" >> "$TREE/inputs"
  count=$((count + 1))
done < "$TREE/.tracked"
[ "$count" -gt 0 ] || die 'no tracked Markdown files'

status=0
# Why: lychee reads .lycheeignore from the current folder, so it runs outside the copied tree.
(cd "$TREE" && timeout 300 "$BIN" --config /dev/null --offline --no-progress --root-dir "$TREE/repo" --files-from "$TREE/inputs") \
  > "$TREE/report" 2>&1 || status=$?
sed -e "s#file://$TREE/repo/##g" -e "s#$TREE/repo/##g" "$TREE/report"
case "$status" in
  0) printf 'doc-links: %s file(s) checked\n' "$count" ;;
  2) printf 'doc-links: broken links; correct each path so it leads to a tracked file\n' >&2; exit 1 ;;
  *) die "lychee failed with status $status" ;;
esac
