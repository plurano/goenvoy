#!/usr/bin/env bash
# Planted cases for the exported-repository check of shell tests.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# Why: testlib is resolved relative to this script at runtime.
# shellcheck source=tools/testlib.sh disable=SC1091
. "$HERE/testlib.sh"
SUT=(bash "$HERE/test-git-env.sh")
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1

# Why: the planted scripts make their own fixture directory, the way a shell test does.
cat > "$WORK/writes_test.sh" <<'EOF_SCRIPT'
#!/usr/bin/env bash
set -euo pipefail
d="$(mktemp -d)"; trap 'rm -rf "$d"' EXIT
git -C "$d" init -q
git -C "$d" config user.name planted
EOF_SCRIPT
cat > "$WORK/reads_test.sh" <<'EOF_SCRIPT'
#!/usr/bin/env bash
set -euo pipefail
d="$(mktemp -d)"; trap 'rm -rf "$d"' EXIT
git -C "$d" init -q
[ "$(git -C "$d" rev-parse --absolute-git-dir)" = "$(cd "$d" && pwd -P)/.git" ]
EOF_SCRIPT
{
  cat "$WORK/writes_test.sh"
  printf '. "%s/testlib.sh"\n' "$HERE"
} > "$WORK/late_testlib_test.sh"
{
  printf '#!/usr/bin/env bash\nset -euo pipefail\n. "%s/testlib.sh"\n' "$HERE"
  tail -n +3 "$WORK/writes_test.sh"
  tail -n 1 "$WORK/reads_test.sh"
} > "$WORK/isolated_test.sh"
printf '#!/usr/bin/env bash\necho hi\n' > "$WORK/no_git_test.sh"
printf '#!/usr/bin/env bash\nsleep 5\n' > "$WORK/slow_test.sh"
printf '#!/usr/bin/env bash\nexit 3\n' > "$WORK/failing_test.sh"

# Why: each planted script passes on its own, so a refusal below comes from the exported repository.
expect_pass writes_plain bash "$WORK/writes_test.sh"
expect_pass reads_plain bash "$WORK/reads_test.sh"
expect_pass late_testlib_plain bash "$WORK/late_testlib_test.sh"

expect_refusal writes_without_testlib 'writes_test.sh changed the exported repository' "${SUT[@]}" "$WORK/writes_test.sh"
expect_refusal reads_without_testlib 'reads_test.sh failed with a foreign repository exported (status 1)' \
  "${SUT[@]}" "$WORK/reads_test.sh"
expect_refusal git_before_testlib 'late_testlib_test.sh changed the exported repository' \
  "${SUT[@]}" "$WORK/late_testlib_test.sh"
expect_output isolated_with_testlib "ok   $WORK/isolated_test.sh
test-git-env: 1 scripts leave an exported repository untouched" "${SUT[@]}" "$WORK/isolated_test.sh"
expect_pass no_git "${SUT[@]}" "$WORK/no_git_test.sh"
expect_refusal failing_script 'failing_test.sh failed with a foreign repository exported (status 3)' \
  "${SUT[@]}" "$WORK/failing_test.sh"
expect_refusal timeout 'slow_test.sh failed with a foreign repository exported (status 124)' \
  env TEST_GIT_ENV_TIMEOUT=1 "${SUT[@]}" "$WORK/slow_test.sh"

# Why: a changed repository must not leak into the next script's run.
if out="$("${SUT[@]}" "$WORK/writes_test.sh" "$WORK/isolated_test.sh" 2>&1)"; then
  printf 'FAIL fresh_repository_per_script: accepted\n%s\n' "$out" >&2
  exit 1
fi
case "$out" in
  *"writes_test.sh changed the exported repository"*"ok   $WORK/isolated_test.sh"*)
    echo "ok   fresh_repository_per_script: only the writing script refused" ;;
  *)
    printf 'FAIL fresh_repository_per_script: want the writing script refused and the isolated one passed\n%s\n' "$out" >&2
    exit 1
    ;;
esac

# Why: detached auto maintenance after the setup commit would change the foreign repository while a test runs.
TRACE="$WORK/setup.trace"
expect_pass setup_traced env GIT_TRACE="$TRACE" "${SUT[@]}" "$WORK/no_git_test.sh"
if ! grep -q 'built-in: git commit' "$TRACE"; then
  printf 'FAIL setup_runs_no_maintenance: the trace holds no setup commit\n' >&2
  exit 1
fi
if grep -E 'maintenance run|gc --auto' "$TRACE" >&2; then
  printf 'FAIL setup_runs_no_maintenance: the setup started auto maintenance\n' >&2
  exit 1
fi
echo "ok   setup_runs_no_maintenance: the setup commit starts no auto maintenance"

# Why: an exported template directory must not put a failing hook into the foreign repository.
mkdir -p "$WORK/template/hooks"
printf '#!/bin/sh\nexit 1\n' > "$WORK/template/hooks/pre-commit"
chmod +x "$WORK/template/hooks/pre-commit"
expect_pass template_dir_ignored env GIT_TEMPLATE_DIR="$WORK/template" "${SUT[@]}" "$WORK/no_git_test.sh"

# Why: a test that ignores SIGTERM must still end; the check kills it after the grace period.
printf '#!/usr/bin/env bash\ntrap "" TERM\nsleep 30\n' > "$WORK/stubborn_test.sh"
started=$SECONDS
expect_refusal kill_after 'stubborn_test.sh failed with a foreign repository exported (status 137)' \
  env TEST_GIT_ENV_TIMEOUT=1 "${SUT[@]}" "$WORK/stubborn_test.sh"
if (( SECONDS - started > 20 )); then
  printf 'FAIL kill_after: the check took %s s for a 1 s deadline\n' "$((SECONDS - started))" >&2
  exit 1
fi

for bad in 0 abc 10000 ' 5'; do
  expect_status "bad_timeout_${bad// /_}" 2 'invalid TEST_GIT_ENV_TIMEOUT' \
    env TEST_GIT_ENV_TIMEOUT="$bad" "${SUT[@]}" "$WORK/no_git_test.sh"
done
expect_pass timeout_9999 env TEST_GIT_ENV_TIMEOUT=9999 "${SUT[@]}" "$WORK/no_git_test.sh"
expect_status missing_script 2 'not a regular file' "${SUT[@]}" "$WORK/missing_test.sh"
expect_status directory_script 2 'not a regular file' "${SUT[@]}" "$WORK"

# Why: with no arguments the check lists tracked shell tests and leaves its own planted-case file out.
REPO="$WORK/repo"
mkdir -p "$REPO/tools" "$REPO/nested/deeper"
cp "$HERE/test-git-env.sh" "$HERE/testlib.sh" "$REPO/tools/"
printf '%s\n' '#!/usr/bin/env bash' 'exit 1' > "$REPO/tools/test-git-env_test.sh"
cp "$WORK/isolated_test.sh" "$REPO/tools/a_test.sh"
cp "$WORK/no_git_test.sh" "$REPO/nested/deeper/b_test.sh"
cp "$WORK/writes_test.sh" "$REPO/untracked_test.sh"
git -C "$REPO" init -q
git -C "$REPO" add tools nested
expect_output discovered_tracked_tests "ok   nested/deeper/b_test.sh
ok   tools/a_test.sh
test-git-env: 2 scripts leave an exported repository untouched" \
  bash -c 'cd "$1" && bash tools/test-git-env.sh' _ "$REPO"
cp "$WORK/writes_test.sh" "$REPO/nested/c_test.sh"
git -C "$REPO" add nested/c_test.sh
expect_refusal discovered_planted_write 'nested/c_test.sh changed the exported repository' \
  bash -c 'cd "$1" && bash tools/test-git-env.sh' _ "$REPO"
EMPTY="$WORK/empty"
mkdir -p "$EMPTY/tools"
cp "$HERE/test-git-env.sh" "$HERE/testlib.sh" "$EMPTY/tools/"
git -C "$EMPTY" init -q
git -C "$EMPTY" add tools
expect_status no_tracked_tests 2 'no tracked shell tests' bash -c 'cd "$1" && bash tools/test-git-env.sh' _ "$EMPTY"
echo "test-git-env: all planted cases pass"
