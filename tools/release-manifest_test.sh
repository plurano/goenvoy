#!/usr/bin/env bash
# Planted cases for tools/release-manifest.sh: a manifest that matches its
# modules passes and yields the tag list; a major the module path does not
# carry, a malformed version, a missing module and an unknown path fail.
#   usage: tools/release-manifest_test.sh
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=tools/testlib.sh
. "$HERE/testlib.sh"
SUT=(bash "$HERE/release-manifest.sh")
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

# plant CASE PATH VERSION [MODULE]: adds PATH at VERSION to the manifest of
# CASE; without MODULE the directory gets no go.mod.
plant() {
  local root="$WORK/$1" manifest="$WORK/$1/.release-please-manifest.json"
  mkdir -p "$root/$2"
  [ -f "$manifest" ] || echo '{}' > "$manifest"
  jq --arg p "$2" --arg v "$3" '.[$p] = $v' "$manifest" > "$manifest.new"
  mv "$manifest.new" "$manifest"
  if [ $# -ge 4 ]; then
    printf 'module %s\n\ngo 1.26\n' "$4" > "$root/$2/go.mod"
  fi
}

plant clean a/one 1.3.2 example.test/a/one
plant clean b/two 2.0.1 example.test/b/two/v2
expect_output clean "release manifest: 2 modules, every version matches its module path" "${SUT[@]}" check "$WORK/clean"
expect_output tags '["b/two/v2.0.1","a/one/v1.3.2"]' "${SUT[@]}" tags '["b/two","a/one"]' "$WORK/clean"
expect_output no-release '[]' "${SUT[@]}" tags '[]' "$WORK/clean"

plant major-ahead b/two 4.0.0 example.test/b/two/v2
expect_refusal major-ahead "needs a module path ending in /v4" "${SUT[@]}" check "$WORK/major-ahead"
expect_refusal major-ahead-tags "needs a module path ending in /v4" "${SUT[@]}" tags '["b/two"]' "$WORK/major-ahead"

plant missing-suffix b/two 2.0.0 example.test/b/two
expect_refusal missing-suffix "needs a module path ending in /v2" "${SUT[@]}" check "$WORK/missing-suffix"

plant stray-suffix b/two 1.4.0 example.test/b/two/v2
expect_refusal stray-suffix "does not fit the module path" "${SUT[@]}" check "$WORK/stray-suffix"

plant bad-version a/one 1.3 example.test/a/one
expect_refusal bad-version "is not X.Y.Z" "${SUT[@]}" check "$WORK/bad-version"

plant no-module a/one 1.0.0
expect_refusal no-module "no go.mod" "${SUT[@]}" check "$WORK/no-module"

mkdir -p "$WORK/empty" && echo '{}' > "$WORK/empty/.release-please-manifest.json"
expect_refusal empty "lists no module" "${SUT[@]}" check "$WORK/empty"

expect_refusal unknown-path "not in the release manifest" "${SUT[@]}" tags '["c/none"]' "$WORK/clean"
expect_refusal not-a-list "not a JSON array" "${SUT[@]}" tags '"a/one"' "$WORK/clean"
mkdir -p "$WORK/none"
expect_refusal no-manifest "no release manifest" "${SUT[@]}" check "$WORK/none"

# Why: the title cases plant one module per version shape a breaking change can meet.
TITLED="$WORK/titled"
plant titled a 0.4.0 example.test/a
plant titled a/one 1.3.2 example.test/a/one
plant titled b/two 2.0.1 example.test/b/two/v2
plant titled c/next 2.0.1 example.test/c/next/v3
plant titled d/zero 0.4.0 example.test/d/zero
plant titled e/forced 2.0.1 example.test/e/forced/v2
plant titled f/gone 1.0.0
plant titled h/forced-ahead 2.0.1 example.test/h/forced-ahead/v2
plant titled i/forced-back 2.0.1 example.test/i/forced-back/v2
plant titled j/forced-zero 0.4.0 example.test/j/forced-zero
plant titled k/forced-odd 2.0.1 example.test/k/forced-odd/v2
echo '{"packages":{"e/forced":{"release-as":"2.1.0"},"h/forced-ahead":{"release-as":"3.0.0"},"i/forced-back":{"release-as":"1.9.0"},"j/forced-zero":{"release-as":"2.0.0"},"k/forced-odd":{"release-as":"2"},"b/two":{"release-as":""}}}' > "$TITLED/release-please-config.json"

# title_case TITLE BODY FILE...: runs the title check on the planted modules.
title_case() {
  local title="$1"
  printf '%b' "$2" > "$WORK/body.md"
  shift 2
  printf '%s\0' "$@" > "$WORK/changed"
  "${SUT[@]}" title "$title" "$WORK/body.md" "$WORK/changed" "$TITLED"
}
OVERRIDE='Text\r\n\r\nBEGIN_COMMIT_OVERRIDE\r\nfix(two): keep it\r\n\r\nMigration: none\r\nEND_COMMIT_OVERRIDE\r\n'
expect_output plain-title 'release title: not breaking' title_case 'fix(two): x! y (#7)' '' b/two/x.go
expect_output prose-override 'release title: not breaking' title_case 'fix!: a' 'BEGIN_COMMIT_OVERRIDE\nfix: a\n\nThis breaks nothing! It changes: a field (#7)\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_output footer-in-title 'release title: not breaking' title_case 'fix: BREAKING-CHANGE: a' '' b/two/x.go
expect_output footer-in-override-subject 'release title: not breaking' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\r\n\r\nfix: BREAKING-CHANGE: a\r\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_output override 'release title: not breaking' title_case 'fix(two)!: x' "$OVERRIDE" b/two/x.go
expect_output next-major 'release title: breaking, 1 changed modules can take it' title_case 'fix!: x' '' c/next/x.go
expect_output below-one 'release title: breaking, 1 changed modules can take it' title_case 'fix!: x' '' d/zero/x.go
expect_output forced 'release title: breaking, 1 changed modules can take it' title_case 'fix!: x' '' e/forced/x.go
expect_refusal forced-ahead 'h/forced-ahead: version 3.0.0 needs a module path ending in /v3' title_case 'fix!: x' '' h/forced-ahead/x.go
expect_refusal forced-back 'i/forced-back: version 1.9.0 does not fit the module path' title_case 'fix!: x' '' i/forced-back/x.go
expect_refusal forced-zero 'j/forced-zero: version 2.0.0 needs a module path ending in /v2' title_case 'fix!: x' '' j/forced-zero/x.go
expect_refusal forced-odd 'k/forced-odd: version 2 is not X.Y.Z' title_case 'fix!: x' '' k/forced-odd/x.go
# Why: release-please 17.13.1 reads a block without an end marker up to the end of the text.
expect_output open-override 'release title: not breaking' title_case 'fix!: x' 'BEGIN_COMMIT_OVERRIDE\nfix: a\n\nrest of the text' b/two/x.go
# Why: release-please 17.13.1 knows the footer only with a plain space or a hyphen.
expect_output no-break-space-footer 'release title: not breaking' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nfix: a\n\nBREAKING\xc2\xa0CHANGE: b\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_output deleted 'release title: breaking, 1 changed modules can take it' title_case 'fix!: x' '' f/gone/x.go
expect_output no-module-changed 'release title: breaking, 0 changed modules can take it' title_case 'ci!: x' '' tools/x.sh b/twofold/x.go
expect_refusal breaking-title 'b/two: a breaking title releases 3.0.0, but the module path is example.test/b/two/v2' title_case 'fix(two)!: x' '' tools/x.sh b/two/x.go
expect_refusal breaking-title-v1 'a/one: a breaking title releases 2.0.0' title_case 'feat!: x' '' a/one/x.go
# Why: the parent module a can take the title, so this fails when a owns the file.
expect_refusal longest-path-owns '1 of 1 changed modules' title_case 'feat!: x' '' a/one/x.go a/one/y.go
expect_refusal one-of-two '1 of 2 changed modules' title_case 'feat!: x' '' c/next/x.go b/two/x.go
expect_refusal breaking-override 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nfix: a\n\nfeat(two)!: b\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal footer-override 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nfix: a\n\nBREAKING CHANGE: b\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal footer-in-prose 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nfix: a\n\nSo no BREAKING-CHANGE: entry applies.\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal footer-after-return 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nfix: a\r\rSo no BREAKING-CHANGE: b\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal subject-after-return 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nfix: a\rfeat!: b\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal footer-number-sign 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nfix: a\n\nBREAKING CHANGE #1\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal footer-hyphen-number-sign 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nfix: a\n\nBREAKING-CHANGE #1\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal nested-commit 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nfix: a BEGIN_NESTED_COMMIT feat!: b END_NESTED_COMMIT\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal line-separator-in-type 'releases 3.0.0' title_case $'fix\u2028a!: x' '' b/two/x.go
expect_refusal subject-after-nested 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nBEGIN_NESTED_COMMIT\nfix: a\nEND_NESTED_COMMIT feat!: b\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal footer-around-nested 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nfix: a\n\nBREAKING BEGIN_NESTED_COMMIT fix: b END_NESTED_COMMITCHANGE: c\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_output footer-in-nested-subject 'release title: not breaking' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nfix: a\nBEGIN_NESTED_COMMIT fix: BREAKING-CHANGE: b END_NESTED_COMMIT\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal number-sign-title 'releases 3.0.0' title_case 'feat! #123 drop the field' '' b/two/x.go
expect_refusal mark-in-scope-title 'releases 3.0.0' title_case 'fix(x)! #y): z' '' b/two/x.go
expect_refusal footer-title 'releases 3.0.0' title_case 'BREAKING CHANGE: x' '' b/two/x.go
expect_refusal number-sign-footer 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nfix: a\n\nfeat #!: b\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal mark-before-number-sign 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nfix: a\n\nRefs! #: b\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal footer-split-by-number-sign 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nfix: a\n\nBREAKING  #CHANGE: b\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal mark-split-from-colon 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nfix: a\n\nfeat! : b\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal override-without-letter 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\n1!: 2\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal byte-order-mark 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\n\xef\xbb\xbf feat!: a\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal byte-order-mark-footer 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\n\xef\xbb\xbf BREAKING CHANGE: a\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal other-type 'releases 3.0.0' title_case 'fix: x' 'BEGIN_COMMIT_OVERRIDE\nbuild-x2(two)!: a\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal no-break-space-override 'releases 3.0.0' title_case 'fix!: x' 'BEGIN_COMMIT_OVERRIDE\n\xc2\xa0\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal empty-override 'releases 3.0.0' title_case 'fix!: x' 'BEGIN_COMMIT_OVERRIDE\r\n\r\nEND_COMMIT_OVERRIDE' b/two/x.go
expect_refusal first-override-counts 'releases 3.0.0' title_case 'fix!: x' 'BEGIN_COMMIT_OVERRIDE\nBEGIN_COMMIT_OVERRIDE\nfix: a\nEND_COMMIT_OVERRIDE' b/two/x.go
plant titled g/odd 2 example.test/g/odd/v2
expect_refusal odd-version 'g/odd: version 2 is not X.Y.Z' title_case 'fix!: x' '' g/odd/x.go
echo '{"packages":{}}' > "$WORK/empty/release-please-config.json"
expect_refusal no-modules 'lists no module' "${SUT[@]}" title 'fix!: x' "$WORK/body.md" "$WORK/changed" "$WORK/empty"
: > "$WORK/changed"
expect_refusal no-changed-files 'lists no changed file' "${SUT[@]}" title 'fix!: x' "$WORK/body.md" "$WORK/changed" "$TITLED"
expect_refusal unread-body 'cannot read' "${SUT[@]}" title 'fix!: x' "$WORK/absent" "$WORK/changed" "$TITLED"
expect_refusal no-config 'no release-please packages' "${SUT[@]}" title 'fix!: x' "$WORK/body.md" "$WORK/changed" "$WORK/clean"

echo "release manifest check: every case behaves as expected"
