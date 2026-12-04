#!/usr/bin/env bash
# Planted cases for staged and working-tree docstring range snapshots.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=tools/testlib.sh disable=SC1091
. "$HERE/testlib.sh"

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=fixture GIT_AUTHOR_EMAIL=fixture@example.invalid
export GIT_COMMITTER_NAME=fixture GIT_COMMITTER_EMAIL=fixture@example.invalid

ORIGINAL_PATH=$PATH
REAL_PRAETORCTL=
if command -v praetorctl >/dev/null 2>&1; then
  REAL_PRAETORCTL=$(command -v praetorctl)
fi
STUB_LOG="$WORK/stub.log"
export STUB_LOG
mkdir -p "$WORK/bin"
cat >"$WORK/bin/praetorctl" <<'STUB'
#!/bin/sh
set -eu
base=
head=
while [ "$#" -gt 0 ]; do
  case "$1" in
    --base) base=$2; shift 2 ;;
    --head) head=$2; shift 2 ;;
    *) shift ;;
  esac
done
tree=$(git rev-parse "$head^{tree}")
parent=$(git rev-parse "$head^")
printf 'base=%s head=%s tree=%s parent=%s\n' "$base" "$head" "$tree" "$parent" >>"$STUB_LOG"
if [ "$base" = "${STUB_FAIL_BASE:-}" ]; then
  exit 1
fi
STUB
chmod +x "$WORK/bin/praetorctl"
export PATH="$WORK/bin:$ORIGINAL_PATH"

# run_range: invoke the index-mode range checker from the current fixture root.
run_range() (
  cd "$REPO"
  "$HERE/docstrings-range.sh"
)

# run_alt_range: invoke the range checker with the fixture's alternate index.
run_alt_range() {
  GIT_INDEX_FILE="$SECOND_INDEX" run_range
}

# run_worktree_range: invoke the worktree-mode range checker from the fixture root.
run_worktree_range() (
  cd "$REPO"
  "$HERE/docstrings-range.sh" --worktree
)

# run_bogus_range: invoke the range checker with an unsupported argument.
run_bogus_range() (
  cd "$REPO"
  "$HERE/docstrings-range.sh" --bogus
)

# new_fixture NAME: create a bare origin and a pushed main/feat fixture repository.
new_fixture() {
  local name="$1"
  ORIGIN="$WORK/$name-origin.git"
  REPO="$WORK/$name-repo"
  git init --bare -b main "$ORIGIN" >/dev/null
  git init -b main "$REPO" >/dev/null
  mkdir -p "$REPO/.config/lefthook"
  cp "$HERE/../.config/lefthook/engine.sh" "$REPO/.config/lefthook/engine.sh"
  chmod +x "$REPO/.config/lefthook/engine.sh"
  printf 'module fixture\n\ngo 1.22\n' >"$REPO/go.mod"
  printf 'package fixture\n' >"$REPO/p.go"
  printf 'package fixture\n' >"$REPO/q.go"
  printf 'ignored.go\n' >"$REPO/.gitignore"
  printf 'package fixture\n' >"$REPO/ignored.go"
  git -C "$REPO" add .
  git -C "$REPO" -c user.name=fixture -c user.email=fixture@example.invalid commit -m initial >/dev/null
  git -C "$REPO" remote add origin "$ORIGIN"
  git -C "$REPO" push -u origin main >/dev/null
  git -C "$REPO" remote set-head origin main
  git -C "$REPO" switch -c feat >/dev/null
  {
    printf 'package fixture\n\n'
    for number in 1 2 3 4 5 6 7 8 9 10; do
      printf '// Function%s returns its fixture value.\nfunc Function%s() int { return %s }\n\n' "$number" "$number" "$number"
    done
  } >"$REPO/p.go"
  git -C "$REPO" add p.go
  git -C "$REPO" -c user.name=fixture -c user.email=fixture@example.invalid commit -m feat >/dev/null
  git -C "$REPO" push -u origin feat >/dev/null
}

# clear_log: remove recorded stub calls for the next test case.
clear_log() {
  : >"$STUB_LOG"
}

# prepare_changes: stage p.go and leave q.go, r.go, and ignored.go unstaged or untracked.
prepare_changes() {
  printf '\n// staged change\n' >>"$REPO/p.go"
  git -C "$REPO" add p.go
  printf '\n// unstaged change\n' >>"$REPO/q.go"
  printf 'package fixture\nfunc R() int { return 1 }\n' >"$REPO/r.go"
  printf 'package fixture\n' >"$REPO/ignored.go"
}

# log_line FIELD INDEX: print one whitespace-delimited stub field from a call.
log_line() {
  local field="$1" line="$2"
  sed -n "${line}p" "$STUB_LOG" | tr ' ' '\n' | sed -n "s/^${field}=//p"
}

# assert_two_calls: check the two range calls and snapshot metadata for C1.
assert_two_calls() {
  local tip expected_tree expected_parent head_one head_two
  [ "$(wc -l <"$STUB_LOG")" -eq 2 ] || return 1
  tip=$(git -C "$REPO" rev-parse refs/remotes/origin/feat)
  expected_tree=$(git -C "$REPO" write-tree)
  expected_parent=$(git -C "$REPO" rev-parse HEAD)
  [ "$(log_line base 1)" = "$tip" ] || return 1
  [ "$(log_line base 2)" = origin/main ] || return 1
  head_one=$(log_line head 1)
  head_two=$(log_line head 2)
  [ "$head_one" = "$head_two" ] || return 1
  [ "$(log_line tree 1)" = "$expected_tree" ] || return 1
  [ "$(log_line parent 1)" = "$expected_parent" ] || return 1
  git -C "$REPO" cat-file -e "$head_one":q.go || return 1
  [ "$(git -C "$REPO" show HEAD:q.go)" = "$(git -C "$REPO" show "$head_one":q.go)" ] || return 1
  if git -C "$REPO" cat-file -e "$head_one":r.go 2>/dev/null; then
    return 1
  fi
}

# assert_single_base BASE: check that exactly one call used BASE.
assert_single_base() {
  local base="$1"
  [ "$(wc -l <"$STUB_LOG")" -eq 1 ] || return 1
  [ "$(log_line base 1)" = "$base" ] || return 1
}

# assert_c4: check the snapshot tree came from the alternate index.
assert_c4() {
  local expected_tree
  expected_tree=$(GIT_INDEX_FILE="$SECOND_INDEX" git -C "$REPO" write-tree)
  [ "$(wc -l <"$STUB_LOG")" -eq 2 ] || return 1
  [ "$(log_line tree 1)" = "$expected_tree" ] || return 1
  [ "$(log_line tree 2)" = "$expected_tree" ] || return 1
}

# assert_c5: check the real index and held lock were not touched.
assert_c5() {
  [ -e "$REPO/.git/index.lock" ] || return 1
  [ "$(sha256sum "$REPO/.git/index" | cut -d' ' -f1)" = "$INDEX_SHA" ] || return 1
}

# assert_c6: check worktree additions and index isolation.
assert_c6() {
  local head_snapshot cached_after
  head_snapshot=$(log_line head 1)
  cached_after=$(git -C "$REPO" diff --cached --name-only)
  [ "$(sha256sum "$REPO/.git/index" | cut -d' ' -f1)" = "$INDEX_SHA" ] || return 1
  [ "$cached_after" = "$CACHED_BEFORE" ] || return 1
  [ "$(git -C "$REPO" show "$head_snapshot":q.go)" = "$(cat "$REPO/q.go")" ] || return 1
  git -C "$REPO" cat-file -e "$head_snapshot":r.go || return 1
  if git -C "$REPO" cat-file -e "$head_snapshot":ignored.go 2>/dev/null; then
    return 1
  fi
}

# assert_c7: check both failing calls were still attempted.
assert_c7() {
  [ "$(wc -l <"$STUB_LOG")" -eq 2 ] || return 1
}

# check_wiring: inspect the repository wiring with grep and awk only.
check_wiring() {
  local precommit required_count judge_count
  precommit=$(awk '/^pre-commit:/{inside=1; next} inside && /^[^[:space:]]/{exit} inside{print}' "$HERE/../lefthook.yml")
  printf '%s\n' "$precommit" | grep -Fq '    docstrings-range:' || return 1
  printf '%s\n' "$precommit" | grep -Fq '      run: bash tools/docstrings-range.sh' || return 1
  required_count=$(awk '/^required:/{inside=1; next} inside && /^[^[:space:]]/{inside=0} inside && /bash tools\/docstrings-range\.sh --worktree/{count++} END{print count+0}' "$HERE/../.config/lane-brief.yaml")
  judge_count=$(awk '/^judge_checks:/{inside=1; next} inside && /^[^[:space:]]/{inside=0} inside && /bash tools\/docstrings-range\.sh --worktree/{count++} END{print count+0}' "$HERE/../.config/lane-brief.yaml")
  [ "$required_count" -eq 1 ] || return 1
  [ "$judge_count" -eq 1 ] || return 1
  if grep -Fq 'docstrings check --base origin/main' "$HERE/../.config/lane-brief.yaml"; then
    return 1
  fi
}

# c11_real_engine: run the real engine leg when praetorctl was available before the stub.
c11_real_engine() {
  local real_dir=$1 output status
  new_fixture c11
  {
    printf '\n// Undocumented one.\nfunc UndocumentedOne() int { return 11 }\n'
    printf '\nfunc UndocumentedTwo() int { return 12 }\n'
    printf '\n// Documented eleven.\nfunc DocumentedEleven() int { return 13 }\n'
  } >>"$REPO/p.go"
  git -C "$REPO" add p.go
  expect_pass C11-main run_real_main
  output="$WORK/c11-output"
  status=0
  if (cd "$REPO" && PATH="$real_dir:$ORIGINAL_PATH" "$HERE/docstrings-range.sh") >"$output" 2>&1; then
    printf 'FAIL C11-range: accepted\n%s\n' "$(cat "$output")" >&2
    exit 1
  else
    status=$?
  fi
  if [ "$status" -ne 1 ]; then
    printf 'FAIL C11-range: status %s, want 1\n' "$status" >&2
    cat "$output" >&2
    exit 1
  fi
  printf 'C11: real engine main range passed; pushed range refused (status %s)\n' "$status"
}

# run_real_main: invoke the real praetorctl from the current fixture root.
run_real_main() (
  cd "$REPO"
  "$REAL_PRAETORCTL" docstrings check --base origin/main
)

# C1: staged index snapshot excludes unstaged and untracked files.
new_fixture c1
prepare_changes
clear_log
expect_pass C1 run_range
expect_pass C1-metadata assert_two_calls

# C2: a local branch without a remote branch uses origin/main.
new_fixture c2
git -C "$REPO" switch main >/dev/null
git -C "$REPO" switch -c no-remote >/dev/null
clear_log
expect_pass C2 run_range
expect_pass C2-base assert_single_base origin/main

# C3: a remote tip outside the local history uses origin/main.
new_fixture c3
git -C "$REPO" switch feat >/dev/null
git -C "$REPO" reset --hard origin/main >/dev/null
printf 'package fixture\nfunc LocalOnly() int { return 1 }\n' >"$REPO/local.go"
git -C "$REPO" add local.go
git -C "$REPO" -c user.name=fixture -c user.email=fixture@example.invalid commit -m local >/dev/null
clear_log
expect_pass C3 run_range
expect_pass C3-base assert_single_base origin/main

# C4: an inherited alternate index supplies the snapshot.
new_fixture c4
printf '\n// alternate index change\n' >>"$REPO/q.go"
SECOND_INDEX="$REPO/.git/c4-index"
cp "$REPO/.git/index" "$SECOND_INDEX"
GIT_INDEX_FILE="$SECOND_INDEX" git -C "$REPO" add q.go
clear_log
expect_pass C4 run_alt_range
expect_pass C4-metadata assert_c4

# C5: a held real index lock does not block or alter the snapshot.
new_fixture c5
prepare_changes
INDEX_SHA=$(sha256sum "$REPO/.git/index" | cut -d' ' -f1)
touch "$REPO/.git/index.lock"
clear_log
expect_pass C5 run_range
expect_pass C5-isolated assert_c5
rm -f "$REPO/.git/index.lock"

# C6: worktree mode stages visible worktree files only into the copy.
new_fixture c6
prepare_changes
INDEX_SHA=$(sha256sum "$REPO/.git/index" | cut -d' ' -f1)
CACHED_BEFORE=$(git -C "$REPO" diff --cached --name-only)
clear_log
expect_pass C6 run_worktree_range
expect_pass C6-isolated assert_c6

# C7: either engine refusal is preserved, and both ranges are still run.
new_fixture c7
clear_log
STUB_FAIL_BASE=$(git -C "$REPO" rev-parse refs/remotes/origin/feat)
export STUB_FAIL_BASE
expect_refusal C7-pushed 'docstrings-range:' run_range
expect_pass C7-both assert_c7
clear_log
STUB_FAIL_BASE=origin/main
export STUB_FAIL_BASE
expect_refusal C7-main 'docstrings-range:' run_range
expect_pass C7-both-again assert_c7
unset STUB_FAIL_BASE

# assert_no_engine_calls: check the stub engine was never called.
assert_no_engine_calls() {
  [ ! -e "$STUB_LOG" ] || [ ! -s "$STUB_LOG" ] || return 1
}

# C8: origin/HEAD absence fails before invoking the engine.
new_fixture c8
clear_log
git -C "$REPO" remote set-head origin -d
expect_status C8 2 'git remote set-head origin --auto' run_range
expect_pass C8-engine assert_no_engine_calls

# C9: unsupported arguments are rejected.
expect_status C9 2 'usage: bash tools/docstrings-range.sh [--worktree]' run_bogus_range

# C10: hook and lane wiring names the range checker in both required lists.
expect_pass C10 check_wiring

# assert_c12_index: check both missing-index snapshots use the empty tree.
assert_c12_index() {
  local empty_tree=4b825dc642cb6eb9a060e54bf8d69288fbee4904
  [ "$(wc -l <"$STUB_LOG")" -eq 2 ] || return 1
  [ "$(log_line tree 1)" = "$empty_tree" ] || return 1
  [ "$(log_line tree 2)" = "$empty_tree" ] || return 1
}

# assert_c12_worktree: check worktree mode uses the real tree and leaves the index absent.
assert_c12_worktree() {
  local expected_tree
  expected_tree=$(git -C "$REPO" rev-parse "HEAD^{tree}")
  [ "$(wc -l <"$STUB_LOG")" -eq 2 ] || return 1
  [ "$(log_line tree 1)" = "$expected_tree" ] || return 1
  [ "$(log_line tree 2)" = "$expected_tree" ] || return 1
  [ ! -e "$REPO/.git/index" ] || return 1
}

# C12: a missing index is treated as empty and remains absent in worktree mode.
new_fixture c12
rm -f "$REPO/.git/index"
clear_log
expect_pass C12 run_range
expect_pass C12-index assert_c12_index
clear_log
expect_pass C12-worktree run_worktree_range
expect_pass C12-worktree-index assert_c12_worktree

# C13: an unborn HEAD skips range judging without invoking the engine.
new_fixture c13
git -C "$REPO" checkout -q --orphan fresh
clear_log
expect_status C13 0 "HEAD has no commit yet" run_range
expect_pass C13-engine assert_no_engine_calls

# C14: an unborn HEAD skips before the origin/HEAD check, so a new repository without a remote head passes.
new_fixture c14
git -C "$REPO" remote set-head origin -d
git -C "$REPO" checkout -q --orphan fresh
clear_log
expect_status C14 0 "HEAD has no commit yet" run_range
expect_pass C14-engine assert_no_engine_calls

# C11: use the real engine when available; Ubuntu CI intentionally skips this leg.
if [ -n "$REAL_PRAETORCTL" ]; then
  c11_real_engine "$(dirname "$REAL_PRAETORCTL")"
else
  echo 'skip C11: no praetorctl on PATH; CI runners install no engine, the stub cases cover the wiring'
fi

