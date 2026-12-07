#!/usr/bin/env bash
# Why: planted cases for tools/wrapcheck-new.sh: an unwrapped goenvoy helper or tooling error on a changed line is refused, one that predates the base is not, and a file name git quotes fails closed.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=tools/testlib.sh disable=SC1091
. "$HERE/testlib.sh"
REPO_ROOT="$(cd "$HERE/.." && pwd)"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
REPO="$WORK/repo"
MOD="$REPO/planted"
HELPER="$REPO/plantedhelper"

# Why: fixture commits never read the user's git configuration or signing setup.
fixture_git() {
  GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 timeout 60 git -C "$REPO" \
    -c user.name=fixture -c user.email=fixture@example.invalid "$@"
}

# Why: run the copied script from the fixture repository, offline and outside any Go workspace.
run_check() {
  (cd "$REPO" && GOWORK=off GOFLAGS='' GOPROXY=off GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 \
    bash tools/wrapcheck-new.sh "$@")
}

# Why: run wrapcheck with the repository's main configuration on the planted module.
run_main_config() {
  (cd "$MOD" && GOWORK=off GOFLAGS='' GOPROXY=off \
    golangci-lint run --config="$REPO_ROOT/.golangci.yml" --enable-only=wrapcheck ./...)
}

# Why: write planted.go with an unwrapped helper return that predates the base, then the given lines.
write_planted() {
  printf '%s\n' 'package planted' '' 'import (' '	"fmt"' '' '	"github.com/golusoris/goenvoy/plantedhelper"' ')' '' \
    '// Old returns the helper result; its unwrapped error predates the base.' \
    'func Old(name string) ([]byte, error) {' '	return plantedhelper.Read(name)' '}' '' \
    '// Wrapped keeps fmt in use.' 'func Wrapped() error { return fmt.Errorf("planted: %w", plantedhelper.ErrNone) }' \
    "$@" > "$MOD/planted.go"
}

mkdir -p "$REPO/tools/go/genericwrap" "$REPO/tools/go/internal/gitout" "$MOD" "$HELPER"
cp "$REPO_ROOT/tools/wrapcheck-new.sh" "$REPO_ROOT/tools/module-dirs.sh" "$REPO/tools/"
cp "$REPO_ROOT/tools/go/genericwrap/main.go" "$REPO/tools/go/genericwrap/"
cp "$REPO_ROOT/tools/go/internal/gitout/gitout.go" "$REPO/tools/go/internal/gitout/"
cp "$REPO_ROOT/tools/go/go.mod" "$REPO_ROOT/tools/go/go.sum" "$REPO/tools/go/"
cp "$REPO_ROOT/.golangci-wrapcheck.yml" "$REPO/"
printf '%s\n' 'module github.com/golusoris/goenvoy/plantedhelper' '' 'go 1.21' > "$HELPER/go.mod"
printf '%s\n' '// Package plantedhelper stands in for a shared goenvoy helper module such as arr.' \
  'package plantedhelper' '' 'import "errors"' '' '// ErrNone is a sentinel error.' 'var ErrNone = errors.New("plantedhelper: none")' '' \
  '// Read fails the way a helper request fails.' \
  'func Read(name string) ([]byte, error) {' '	return nil, errors.New("plantedhelper: read " + name)' '}' '' \
  '// Get fails the way arr.GetOne fails.' \
  'func Get[T any](name string) (*T, error) {' '	return nil, errors.New("plantedhelper: get " + name)' '}' '' \
  '// Check fails the way a generic helper check fails.' \
  'func Check[T any](name string) error {' '	return errors.New("plantedhelper: check " + name)' '}' '' \
  '// Find fails the way a plain helper request fails.' \
  'func Find(name string) (*int, error) {' '	return nil, errors.New("plantedhelper: find " + name)' '}' > "$HELPER/helper.go"
printf '%s\n' 'module example.com/planted' '' 'go 1.21' '' \
  'require github.com/golusoris/goenvoy/plantedhelper v0.0.0' '' \
  'replace github.com/golusoris/goenvoy/plantedhelper => ../plantedhelper' > "$MOD/go.mod"
write_planted
fixture_git init -q --template=''
fixture_git add -A
fixture_git commit -q -m base
fixture_git branch -q base

expect_pass "no Go change since the base" run_check base

write_planted '' '// New returns the helper result; the branch adds its unwrapped error.' \
  'func New(name string) ([]byte, error) {' '	return plantedhelper.Read(name)' '}'
fixture_git commit -q -am "add New"
expect_refusal "main configuration reports an unwrapped goenvoy helper return" "planted.go:19:" run_main_config
expect_refusal "unwrapped helper return on a changed line" "planted.go:19:" run_check base
rc=0
out=$(run_check base 2>&1) || rc=$?
if [ "$rc" -eq 0 ] || grep -q 'planted.go:11:' <<<"$out"; then
  echo "FAIL unwrapped helper return on a changed line: reported the return that predates the base (rc $rc)" >&2
  exit 1
fi
echo "ok   unwrapped helper return before the base: not reported"

write_planted '' '// New returns the helper result with its error wrapped.' \
  'func New(name string) ([]byte, error) {' '	b, err := plantedhelper.Read(name)' \
  '	if err != nil {' '		return nil, fmt.Errorf("planted: read %s: %w", name, err)' '	}' '	return b, nil' '}'
fixture_git commit -q -am "wrap New"
expect_pass "wrapped helper return on a changed line" run_check base

write_planted '' '// Generic returns the generic helper result unwrapped, the PR 394 shape.' \
  'func Generic(name string) (*int, error) {' '	return plantedhelper.Get[int](name)' '}'
expect_pass "wrapcheck skips explicit type arguments (the gap genericwrap closes)" \
  bash -c "cd '$MOD' && GOWORK=off GOFLAGS='' GOPROXY=off GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 golangci-lint run --config='$REPO/.golangci-wrapcheck.yml' --new-from-rev=base ./..."
expect_refusal "unwrapped generic helper return on a changed line" "planted.go:19:2: error from plantedhelper.Get[...]" run_check base
fixture_git checkout -q -- planted/planted.go

printf '%s\n' 'package planted' '' 'import "github.com/golusoris/goenvoy/plantedhelper"' '' \
  '// Fresh is in a file git does not track yet.' \
  'func Fresh(name string) ([]byte, error) {' '	return plantedhelper.Read(name)' '}' > "$MOD/fresh.go"
expect_refusal "unwrapped helper return in an untracked file" "fresh.go:7:" run_check base
rm "$MOD/fresh.go"

printf '%s\n' 'package planted' '' 'import (' '	"testing"' '' '	"github.com/golusoris/goenvoy/plantedhelper"' ')' '' \
  'func TestRead(t *testing.T) {' '	if _, err := read(); err == nil {' '		t.Fatal("want an error")' '	}' '}' '' \
  'func read() (*int, error) {' '	return plantedhelper.Get[int]("missing")' '}' > "$MOD/planted_test.go"
expect_pass "unwrapped helper return in a test file" run_check base
rm "$MOD/planted_test.go"

printf '%s\n' 'package plantedhelper' '' 'import "os"' '' '// ReadUmlaut is in a file whose name git quotes.' \
  'func ReadUmlaut(name string) ([]byte, error) {' '	return os.ReadFile(name)' '}' > "$HELPER/ä.go"
fixture_git add -- plantedhelper/ä.go
fixture_git commit -q -m "add a file whose name git quotes"
rc=0
out=$(run_check base 2>&1) || rc=$?
if ! grep -qF '==> wrapcheck plantedhelper' <<<"$out"; then
  echo "FAIL committed file whose name git quotes: its module plantedhelper was not linted (rc $rc)" >&2
  exit 1
fi
if [ "$rc" -eq 0 ] || ! grep -qF 'ä.go:7:' <<<"$out"; then
  echo "FAIL committed file whose name git quotes: its unwrapped return was not reported (rc $rc)" >&2
  exit 1
fi
echo "ok   committed file whose name git quotes: its module is linted and its unwrapped return refused"
fixture_git rm -q -- plantedhelper/ä.go
fixture_git commit -q -m "drop the file whose name git quotes"

printf '%s\n' 'package plantedhelper' '' 'import "os"' '' '// ReadUmlaut is in an untracked file whose name git quotes.' \
  'func ReadUmlaut(name string) ([]byte, error) {' '	return os.ReadFile(name)' '}' > "$HELPER/ü.go"
rc=0
out=$(run_check base 2>&1) || rc=$?
if ! grep -qF '==> wrapcheck plantedhelper' <<<"$out"; then
  echo "FAIL untracked file whose name git quotes: its module plantedhelper was not linted (rc $rc)" >&2
  exit 1
fi
if [ "$rc" -eq 0 ] || ! grep -qF 'ü.go:7:' <<<"$out"; then
  echo "FAIL untracked file whose name git quotes: its unwrapped return was not reported (rc $rc)" >&2
  exit 1
fi
echo "ok   untracked file whose name git quotes: its module is linted and its unwrapped return refused"
rm "$HELPER/ü.go"

out=$(run_check base 2>&1) || { printf 'FAIL no tooling change: check failed\n%s\n' "$out" >&2; exit 1; }
if grep -qF '==> wrapcheck tools/go' <<<"$out"; then
  echo "FAIL no tooling change: tools/go was linted without a changed file in it" >&2
  exit 1
fi
echo "ok   no tooling change: tools/go is not linted"

mkdir -p "$REPO/tools/go/plantedtool"
printf '%s\n' 'package plantedtool' '' 'import "os"' '' '// Read is in the tooling module, which module-dirs.sh leaves out.' \
  'func Read(name string) ([]byte, error) {' '	return os.ReadFile(name)' '}' > "$REPO/tools/go/plantedtool/tool.go"
rc=0
out=$(run_check base 2>&1) || rc=$?
if ! grep -qF '==> wrapcheck tools/go' <<<"$out"; then
  echo "FAIL tooling change: tools/go was not linted (rc $rc)" >&2
  exit 1
fi
if [ "$rc" -eq 0 ] || ! grep -qF 'tool.go:7:' <<<"$out"; then
  printf 'FAIL tooling change: its unwrapped return was not reported (rc %s)\n%s\n' "$rc" "$out" >&2
  exit 1
fi
echo "ok   tooling change: tools/go is linted and its unwrapped return refused"
rm -r "$REPO/tools/go/plantedtool"

# Why: git quotes a file name with a control character, a double quote or a backslash in diff headers, so such a name fails closed.
for name in $'tab\tname.go' 'quote"name.go' 'back\slash.go'; do
  printf '%s\n' 'package plantedhelper' > "$HELPER/$name"
  expect_status "file name git quotes in diff headers: $(printf '%q' "$name")" 2 "which git quotes in diff headers; this check refuses such names" run_check base
  rm -- "$HELPER/$name"
done

# Why: write planted.go with a store, a copy and a return that each span lines, and an unwrapped generic return that predates the base; arguments 1 to 4 are one line of each.
write_spans() {
  write_planted '' 'func local(name string) (*int, error) { return nil, fmt.Errorf("planted: local %s", name) }' '' \
    'func localCheck(name string) error { return fmt.Errorf("planted: check %s", name) }' '' \
    '// Split stores its result across two lines.' 'func Split(name string) (*int, error) {' '	v, err :=' "		$1" \
    '	if err != nil {' '		return nil, err' '	}' '	return v, nil' '}' '' \
    '// Copied copies the generic helper error before it returns it.' 'func Copied(name string) (*int, error) {' \
    '	v, cause := plantedhelper.Get[int](name)' '	var err error' '	if cause != nil {' "		$2" '	}' '	return v, err' '}' '' \
    '// Spread returns across two lines.' 'func Spread(name string) (*int, error) {' '	return nil,' "		$3" '}' '' \
    '// Note returns the generic helper error unwrapped, before the base.' 'func Note(name string) (*int, error) {' \
    '	v, err := plantedhelper.Get[int](name)' "	$4" '	return v, err' '}'
}

split_base='local(name)'
copy_base='err = fmt.Errorf("planted: copied: %w", cause)'
spread_base='localCheck(name)'
note_base='_ = name'
write_spans "$split_base" "$copy_base" "$spread_base" "$note_base"
fixture_git commit -q -am "add functions whose statements span lines"
fixture_git branch -q -f base
expect_pass "statements that span lines, unchanged since the base" run_check base
write_spans 'plantedhelper.Get[int](name)' "$copy_base" "$spread_base" "$note_base"
expect_refusal "generic call changed on the continuation line of its assignment" \
  "planted.go:26:3: error from plantedhelper.Get[...] (assigned on line 23)" run_check base
write_spans "$split_base" 'err = cause' "$spread_base" "$note_base"
expect_refusal "copy of a generic call's error changed, its assignment and return not" \
  "planted.go:38:2: error from plantedhelper.Get[...] (assigned on line 33)" run_check base
write_spans "$split_base" "$copy_base" 'plantedhelper.Check[int](name)' "$note_base"
expect_refusal "generic call changed on the continuation line of its return" \
  "planted.go:43:2: error from plantedhelper.Check[...]" run_check base
write_spans "$split_base" "$copy_base" "$spread_base" '_ = len(name)'
expect_pass "another line changed in a function whose unwrapped return predates the base" run_check base
write_spans 'plantedhelper.Find(name)' "$copy_base" "$spread_base" "$note_base"
expect_refusal "plain helper call changed on the continuation line of its assignment, its return not" "planted.go:26:" run_check base
expect_refusal "plain helper call refusal names wrapcheck" "plantedhelper.Find(name string) (*int, error) (wrapcheck)" run_check base
fixture_git checkout -q -- planted/planted.go

expect_status "base that looks like an option" 2 "want a revision, not an option" run_check --output=x
expect_refusal "unknown base" "no merge base" run_check no-such-ref
