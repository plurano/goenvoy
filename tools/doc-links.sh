#!/usr/bin/env bash
# Check that every relative link and HTML href or src in tracked Markdown leads to a tracked file.
# lychee parses the Markdown and HTML; it runs offline, so web addresses are not requested.
# Not checked: anchors, a slash after a file name, and where a tracked symlink leads.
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

command -v jq > /dev/null || die 'jq is not installed'

TREE="$(mktemp -d)"
trap 'rm -rf -- "$TREE"' EXIT
# Why: a random folder name keeps a link that leaves the repository from coming back into the copy by name.
REPO="$(mktemp -d "$TREE/XXXXXXXXXX")"
MARK="$(basename "$REPO")"
# Why: a copy that holds only tracked files makes a link to an ignored or untracked file fail here as it does in CI.
git -C "$ROOT" ls-files -z > "$TREE/tracked"
tar -C "$ROOT" --null -T "$TREE/tracked" -cf - | tar -C "$REPO" -xf -

count=0
while IFS= read -r -d '' file; do
  case "${file,,}" in
    *.md | *.markdown | *.mdc) ;;
    *) continue ;;
  esac
  if [ "$file" = "$VENDOR_NOTE" ]; then
    today="$(date -u +%F)"
    [[ "$today" > "$VENDOR_UNTIL" ]] || continue
  fi
  [[ "$file" != *$'\n'* ]] || die "file name holds a line break: ${file@Q}"
  if [[ "$file" != *.md ]]; then
    # Why: lychee reads an unknown extension as plain text. The random mark keeps the copy apart from every tracked name.
    cp -- "$REPO/$file" "$REPO/$file.$MARK.md"
    file="$file.$MARK.md"
  fi
  # Why: lychee takes the target logo@2x.png for a mail address and skips it; %40 is the same target as a path.
  sed 's/@/%40/g' "$REPO/$file" > "$TREE/escaped"
  mv -f -- "$TREE/escaped" "$REPO/$file"
  printf '%s\n' "$REPO/$file" >> "$TREE/files"
  count=$((count + 1))
done < "$TREE/tracked"
[ "$count" -gt 0 ] || die 'no tracked Markdown files'

# Why: lychee reads each input line as a glob, so the glob characters in a file name need brackets.
sed -e 's/[][*?{}]/[&]/g' "$TREE/files" > "$TREE/inputs"

# Why: lychee reads .lycheeignore from the current folder, so it runs outside the copied tree.
run_lychee() {
  (cd "$TREE" && timeout 300 "$BIN" --config /dev/null --offline --no-progress --hidden --no-ignore \
    --root-dir "$REPO" --files-from "$TREE/inputs" "$@")
}

run_lychee --dump-inputs > "$TREE/read" 2> "$TREE/log" || die 'lychee cannot list its inputs'
cmp -s <(sort "$TREE/files") <(sort "$TREE/read") || die 'lychee does not read every tracked Markdown file'

status=0
run_lychee -v --format json > "$TREE/report" 2> "$TREE/log" || status=$?
case "$status" in
  0 | 2) ;;
  *) tail -n 20 "$TREE/log" >&2; die "lychee failed with status $status" ;;
esac

# Why: lychee accepts any file that exists on this machine, so a target counts only inside the copy.
jq -r --arg inside "file://$REPO/" '
  def rows(map): map | to_entries[] | .key as $file | .value[] | [$file, (.span.line // 0), .url, (.status.text // "")];
  (rows(.error_map, .timeout_map) | ["broken"] + .),
  (rows(.success_map) | select(.[2] | startswith($inside) | not) | ["outside"] + .),
  (rows(.excluded_map) | select(.[2] | startswith("file:")) | ["skipped"] + .),
  (rows(.excluded_map) | select(.[2] | startswith("mailto:")) | ["mail"] + .)
  | @tsv' "$TREE/report" > "$TREE/rows" || die 'cannot read the lychee report'

bad=0
while IFS=$'\t' read -r kind file line url text; do
  if [ "$kind" = mail ]; then
    if grep -qiF -- "$url" "$file"; then continue; fi
    text='read as a mail address; write a plain @ in a file name, or start the address with "mailto:"'
  elif [ "$kind" = outside ]; then
    text='leads out of the repository'
  fi
  bad=$((bad + 1))
  [ "$bad" -le 100 ] || continue
  file="${file#"$REPO/"}"
  printf '%s:%s: %s: %s\n' "${file%".$MARK.md"}" "$line" "${url#"file://$REPO/"}" "$text"
done < "$TREE/rows"

if [ "$bad" -gt 0 ]; then
  printf 'doc-links: %s broken link(s), at most 100 printed; correct each path so it leads to a tracked file\n' "$bad" >&2
  exit 1
fi
[ "$status" -eq 0 ] || die 'lychee reports an error without a link'
printf 'doc-links: %s file(s) checked\n' "$count"
