#!/usr/bin/env bash
# Check that shell tests pass with a foreign Git repository exported through
# GIT_DIR, GIT_INDEX_FILE and GIT_WORK_TREE, and leave that repository unchanged.
# A Git hook exports its repository and index; a test that runs git before it
# sources tools/testlib.sh builds its fixture in the caller's repository.
# Each script runs against its own fresh foreign repository.
# With no arguments, every tracked *_test.sh runs except tools/test-git-env_test.sh,
# which runs this check on its planted scripts.
# TEST_GIT_ENV_TIMEOUT (default 300) bounds each script and each git call, in seconds;
# a command still running 5 seconds after that is killed.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# Why: testlib clears the caller's Git variables, so discovery reads this repository and not a hook's.
# shellcheck source=tools/testlib.sh disable=SC1091
. "$here/testlib.sh"

deadline="${TEST_GIT_ENV_TIMEOUT:-300}"
if [[ ! "$deadline" =~ ^[1-9][0-9]{0,3}$ ]]; then
  printf "test-git-env: invalid TEST_GIT_ENV_TIMEOUT: '%s'\n" "$deadline" >&2
  exit 2
fi
command -v timeout >/dev/null 2>&1 || {
  printf 'test-git-env: timeout is required\n' >&2
  exit 2
}

# Why: a command that ignores SIGTERM would otherwise outlive its deadline.
bounded=(timeout -k 5 "$deadline")
root="$(cd "$here/.." && pwd)"
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
labels=()
paths=()
if (( $# == 0 )); then
  if ! "${bounded[@]}" git -C "$root" ls-files -z -- '*_test.sh' > "$work/listed"; then
    printf 'test-git-env: git ls-files failed or passed the %ss deadline\n' "$deadline" >&2
    exit 2
  fi
  mapfile -d '' -t tracked < "$work/listed"
  for rel in "${tracked[@]}"; do
    [[ "$rel" == tools/test-git-env_test.sh ]] && continue
    labels+=("$rel")
    paths+=("$root/$rel")
  done
  if (( ${#paths[@]} == 0 )); then
    printf 'test-git-env: no tracked shell tests under %s\n' "$root" >&2
    exit 2
  fi
else
  for arg in "$@"; do
    if [[ ! -f "$arg" ]]; then
      printf 'test-git-env: %s is not a regular file\n' "$arg" >&2
      exit 2
    fi
    labels+=("$arg")
    paths+=("$arg")
  done
fi

# Why: the setup reads no user or system configuration, so a global hook or template cannot touch it.
# Why: a commit otherwise starts detached auto maintenance, whose lock file in the foreign repository races the snapshot.
setup=(env GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 "${bounded[@]}" git
  -c init.defaultBranch=main -c user.name=test-git-env -c user.email=test-git-env@invalid -c commit.gpgsign=false
  -c maintenance.auto=false -c gc.auto=0)

# make_foreign DIR: build a repository with one tracked file and one commit in DIR.
make_foreign() {
  mkdir -p "$1" &&
    printf 'foreign\n' > "$1/foreign.txt" &&
    "${setup[@]}" -C "$1" init -q --template= &&
    "${setup[@]}" -C "$1" add foreign.txt &&
    "${setup[@]}" -C "$1" commit -q -m foreign
}

failed=0
for i in "${!paths[@]}"; do
  if ! make_foreign "$work/foreign-$i" || ! cp -R "$work/foreign-$i" "$work/before-$i"; then
    printf 'test-git-env: could not build the foreign repository for %s\n' "${labels[$i]}" >&2
    exit 2
  fi
  foreign="$work/foreign-$i"
  status=0
  env GIT_DIR="$foreign/.git" GIT_INDEX_FILE="$foreign/.git/index" GIT_WORK_TREE="$foreign" \
    "${bounded[@]}" bash "${paths[$i]}" < /dev/null > "$work/log-$i" 2>&1 || status=$?
  result=ok
  if (( status != 0 )); then
    printf 'FAIL test-git-env: %s failed with a foreign repository exported (status %s)\n' "${labels[$i]}" "$status" >&2
    tail -n 20 "$work/log-$i" >&2
    result=failed
  fi
  # Why: relative names keep the temporary directory out of the report.
  if ! (cd "$work" && "${bounded[@]}" diff -r -q "before-$i" "foreign-$i") > "$work/diff-$i" 2>&1; then
    printf 'FAIL test-git-env: %s changed the exported repository\n' "${labels[$i]}" >&2
    cat "$work/diff-$i" >&2
    result=failed
  fi
  if [[ "$result" == ok ]]; then
    printf 'ok   %s\n' "${labels[$i]}"
  else
    failed=1
  fi
done
if (( failed )); then
  exit 1
fi
printf 'test-git-env: %s scripts leave an exported repository untouched\n' "${#paths[@]}"
