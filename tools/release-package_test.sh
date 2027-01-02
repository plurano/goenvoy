#!/usr/bin/env bash
# Planted cases for tools/release-package.sh: nested module packaging with root LICENSE,
# deterministic archive bytes across umasks and mtimes, same or conflicting module LICENSE,
# missing/empty/symlinked root LICENSE refusals, read-back failure on planted LICENSE omission,
# real repository module packaging, and release.yml packaging step wiring.
#   usage: tools/release-package_test.sh
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=tools/testlib.sh disable=SC1091
. "$HERE/testlib.sh"
REPO_ROOT="$(cd "$HERE/.." && pwd)"
SUT="$HERE/release-package.sh"
WORK="$(mktemp -d)"
trap 'rm -rf -- "$WORK"' EXIT

# fail NAME MSG: prints the failed case and exits 1.
fail() {
  local name="$1" msg="$2"
  printf 'FAIL %s: %s\n' "$name" "$msg" >&2
  exit 1
}

# build_fixture DIR: populates a root LICENSE and a nested mediaserver/x module tree in DIR.
build_fixture() {
  local dir="$1" mod="$1/mediaserver/x"
  mkdir -p -- "$mod/nested" "$mod/scripts"
  cat > "$dir/LICENSE" <<'EOF'
MIT License

Copyright (c) 2026 fixture
EOF
  cat > "$mod/go.mod" <<'EOF'
module example.com/mediaserver/x

go 1.26
EOF
  printf 'package x\n' > "$mod/client.go"
  printf 'module example.com/mediaserver/x/nested\n' > "$mod/nested/go.mod"
  printf 'BSD-3-Clause nested notice\n' > "$mod/nested/LICENSE"
  printf 'Third-party attribution\n' > "$mod/NOTICE"
  printf 'Copying notes\n' > "$mod/COPYING"
  printf '#!/usr/bin/env bash\necho ok\n' > "$mod/scripts/run.sh"
  chmod 0755 "$mod/scripts/run.sh"
  printf 'leave-out\n' > "$mod/x.out"
  printf 'mode: atomic\n' > "$mod/coverage.out"
}

# assert_refused NAME WANT_RC NEEDLE OUT_DIR CMD...: asserts exit code, empty stdout, diagnostic on stderr and no outputs.
assert_refused() {
  local name="$1" want_rc="$2" needle="$3" out_dir="$4"
  shift 4
  local rc=0 out_file="$WORK/$name.stdout" err_file="$WORK/$name.stderr"
  "$@" > "$out_file" 2> "$err_file" || rc=$?
  [ "$rc" -eq "$want_rc" ] || fail "$name" "exit $rc, want $want_rc (stderr: $(cat "$err_file"))"
  [ ! -s "$out_file" ] || fail "$name" "stdout not empty: $(cat "$out_file")"
  grep -Fq -- "$needle" "$err_file" || fail "$name" "stderr missing '$needle': $(cat "$err_file")"
  if [ -d "$out_dir" ] && [ -n "$(ls -A "$out_dir")" ]; then
    fail "$name" "unexpected files written in $out_dir: $(ls -A "$out_dir")"
  fi
  echo "ok   $name"
}

# assert_gzip_no_meta NAME TARBALL: verifies the gzip header carries zero mtime and no original filename flag.
assert_gzip_no_meta() {
  local name="$1" tarball="$2" hex flg
  hex="$(od -An -tx1 -N10 "$tarball" | tr -d ' \n')"
  [ "${#hex}" -eq 20 ] && [ "${hex:0:6}" = "1f8b08" ] || fail "$name" "unexpected gzip header: $hex"
  flg=$((16#${hex:6:2}))
  [ "$((flg & 8))" -eq 0 ] || fail "$name" "gzip header FLG=$flg carries FNAME"
  [ "${hex:8:8}" = "00000000" ] || fail "$name" "gzip header MTIME=${hex:8:8}, want 00000000"
}

# assert_single_matching_license NAME TARBALL WANT_LICENSE: checks TARBALL contains one ./LICENSE identical to WANT_LICENSE.
assert_single_matching_license() {
  local name="$1" tarball="$2" want_license="$3"
  local members count extracted="$WORK/$name.extracted-license"
  members="$(LC_ALL=C tar -tzf "$tarball")"
  count="$(awk '$0 == "./LICENSE" { n++ } END { print n + 0 }' <<< "$members")"
  [ "$count" -eq 1 ] || fail "$name" "want 1 ./LICENSE entry, got $count"
  LC_ALL=C tar -xOzf "$tarball" --no-wildcards ./LICENSE > "$extracted"
  cmp -s -- "$want_license" "$extracted" || fail "$name" "./LICENSE differs from $want_license"
}

# check_release_workflow WF_FILE: verifies release.yml delegates packaging to release-package.sh and holds no tar command.
check_release_workflow() {
  local wf="$1" step_body
  [ -f "$wf" ] || return 1
  if grep -q 'tar ' "$wf"; then
    return 1
  fi
  step_body="$(awk '
    /^[[:space:]]*- name:[[:space:]]*Package source tarball[[:space:]]*$/ { in_step=1; next }
    in_step && /^[[:space:]]*- (name|uses):/ { exit }
    in_step { print }
  ' "$wf")"
  [ -n "$step_body" ] || return 1
  grep -q '^[[:space:]]*id:[[:space:]]*pkg[[:space:]]*$' <<< "$step_body" || return 1
  grep -q '^[[:space:]]*MOD:' <<< "$step_body" || return 1
  grep -q '^[[:space:]]*VER:' <<< "$step_body" || return 1
  grep -Fq 'set -euo pipefail' <<< "$step_body" || return 1
  grep -Fq '# Why:' <<< "$step_body" || return 1
  # shellcheck disable=SC2016 # Why: the text must match the file unexpanded.
  grep -Fq 'BASENAME="$(bash .release-tools/tools/release-package.sh "$GITHUB_WORKSPACE" "$MOD" "$VER" "${GITHUB_WORKSPACE}/dist")"' <<< "$step_body" || return 1
  # shellcheck disable=SC2016 # Why: the text must match the file unexpanded.
  grep -Fq 'echo "basename=${BASENAME}" >> "$GITHUB_OUTPUT"' <<< "$step_body" || return 1
}

FIXTURE="$WORK/fixture root"
build_fixture "$FIXTURE"

OUT1="$WORK/out one"
got_base="$(cd "$WORK" && bash "$SUT" "./fixture root" "mediaserver/x" "v1.2.3" "./out one")"
want_base="mediaserver_x_v1.2.3_source"
[ "$got_base" = "$want_base" ] || fail "nested-module" "stdout '$got_base', want '$want_base'"
TAR1="$OUT1/${want_base}.tar.gz"
SUM1="$OUT1/${want_base}.checksums.txt"
[ -s "$TAR1" ] || fail "nested-module" "missing tarball $TAR1"
[ -s "$SUM1" ] || fail "nested-module" "missing checksums $SUM1"
(cd "$OUT1" && sha256sum -c "${want_base}.checksums.txt" >/dev/null) || fail "nested-module" "sha256sum -c failed"
grep -Eq "^[0-9a-f]{64}  ${want_base}\\.tar\\.gz$" "$SUM1" || fail "nested-module" "checksums format: $(cat "$SUM1")"
assert_single_matching_license "nested-module" "$TAR1" "$FIXTURE/LICENSE"
assert_gzip_no_meta "nested-module" "$TAR1"

members1="$(LC_ALL=C tar -tzf "$TAR1")"
for kept in ./go.mod ./client.go ./nested/go.mod ./nested/LICENSE ./NOTICE ./COPYING ./scripts/run.sh; do
  grep -Fxq "$kept" <<< "$members1" || fail "nested-module" "missing expected member $kept"
done
for omitted in ./x.out ./coverage.out; do
  if grep -Fxq "$omitted" <<< "$members1"; then
    fail "nested-module" "unexpected .out member $omitted"
  fi
done
LC_ALL=C tar -xOzf "$TAR1" --no-wildcards ./nested/LICENSE > "$WORK/nested-license"
cmp -s -- "$FIXTURE/mediaserver/x/nested/LICENSE" "$WORK/nested-license" || fail "nested-module" "nested LICENSE altered"
verbose1="$(LC_ALL=C tar -tvzf "$TAR1")"
grep -Eq '^-rwxr-xr-x 0/0 .* \./scripts/run\.sh$' <<< "$verbose1" || fail "nested-module" "executable mode lost: $verbose1"
grep -Eq '^-rw-r--r-- 0/0 .* \./LICENSE$' <<< "$verbose1" || fail "nested-module" "LICENSE mode unexpected: $verbose1"
echo "ok   nested-module"

OUT_U022="$WORK/umask-022"
OUT_U077="$WORK/umask-077"
(
  umask 022
  find "$FIXTURE" -type f ! -name 'run.sh' -exec chmod 0644 {} +
  chmod 0755 "$FIXTURE/mediaserver/x/scripts/run.sh"
  bash "$SUT" "$FIXTURE" "mediaserver/x" "v1.2.3" "$OUT_U022" >/dev/null
)
find "$FIXTURE" -type f -exec touch -t 202406150830.45 {} +
find "$FIXTURE" -type f ! -name 'run.sh' -exec chmod 0600 {} +
chmod 0700 "$FIXTURE/mediaserver/x/scripts/run.sh"
(
  umask 077
  bash "$SUT" "$FIXTURE" "mediaserver/x" "v1.2.3" "$OUT_U077" >/dev/null
)
cmp -s -- "$OUT_U022/${want_base}.tar.gz" "$OUT_U077/${want_base}.tar.gz" || fail "reproducible-umask-mtime" "archives differ across umask 022/077 and touch"
cmp -s -- "$OUT_U022/${want_base}.checksums.txt" "$OUT_U077/${want_base}.checksums.txt" || fail "reproducible-umask-mtime" "checksums differ across umask 022/077"
find "$FIXTURE" -type f ! -name 'run.sh' -exec chmod 0644 {} +
chmod 0755 "$FIXTURE/mediaserver/x/scripts/run.sh"
echo "ok   reproducible-umask-mtime"

cp -- "$FIXTURE/LICENSE" "$FIXTURE/mediaserver/x/LICENSE"
OUT_SAME="$WORK/own-same"
same_base="$(bash "$SUT" "$FIXTURE" "mediaserver/x" "v1.2.3" "$OUT_SAME")"
[ "$same_base" = "$want_base" ] || fail "own-license-same" "stdout '$same_base', want '$want_base'"
assert_single_matching_license "own-license-same" "$OUT_SAME/${want_base}.tar.gz" "$FIXTURE/LICENSE"
cmp -s -- "$OUT_U022/${want_base}.tar.gz" "$OUT_SAME/${want_base}.tar.gz" || fail "own-license-same" "archive differs when module holds identical LICENSE"
echo "ok   own-license-same"

printf 'Apache License 2.0\n' > "$FIXTURE/mediaserver/x/LICENSE"
assert_refused "own-license-different" 1 "$FIXTURE/mediaserver/x/LICENSE" "$WORK/own-diff" \
  bash "$SUT" "$FIXTURE" "mediaserver/x" "v1.2.3" "$WORK/own-diff"
rm -f -- "$FIXTURE/mediaserver/x/LICENSE"

MISSING_ROOT="$WORK/missing-license-root"
build_fixture "$MISSING_ROOT"
rm -f -- "$MISSING_ROOT/LICENSE"
assert_refused "root-license-missing" 1 "$MISSING_ROOT/LICENSE" "$WORK/out-missing" \
  bash "$SUT" "$MISSING_ROOT" "mediaserver/x" "v1.2.3" "$WORK/out-missing"

EMPTY_ROOT="$WORK/empty-license-root"
build_fixture "$EMPTY_ROOT"
: > "$EMPTY_ROOT/LICENSE"
assert_refused "root-license-empty" 1 "$EMPTY_ROOT/LICENSE" "$WORK/out-empty" \
  bash "$SUT" "$EMPTY_ROOT" "mediaserver/x" "v1.2.3" "$WORK/out-empty"

SYMLINK_ROOT="$WORK/symlink-license-root"
build_fixture "$SYMLINK_ROOT"
rm -f -- "$SYMLINK_ROOT/LICENSE"
# Why: target an existing non-empty file so -f and -s alone would accept the symlink without -L.
ln -s -- "$FIXTURE/LICENSE" "$SYMLINK_ROOT/LICENSE"
assert_refused "root-license-symlink" 1 "$SYMLINK_ROOT/LICENSE" "$WORK/out-symlink" \
  bash "$SUT" "$SYMLINK_ROOT" "mediaserver/x" "v1.2.3" "$WORK/out-symlink"

assert_refused "missing-module" 2 "$FIXTURE/mediaserver/absent" "$WORK/out-nomod" \
  bash "$SUT" "$FIXTURE" "mediaserver/absent" "v1.2.3" "$WORK/out-nomod"

mkdir -p -- "$FIXTURE/mediaserver/nogomod"
assert_refused "missing-gomod" 2 "$FIXTURE/mediaserver/nogomod/go.mod" "$WORK/out-nogomod" \
  bash "$SUT" "$FIXTURE" "mediaserver/nogomod" "v1.2.3" "$WORK/out-nogomod"
rm -rf -- "$FIXTURE/mediaserver/nogomod"

assert_refused "empty-version" 2 "usage: release-package.sh ROOT MODULE VERSION OUT_DIR" "$WORK/out-empty-version" \
  bash "$SUT" "$FIXTURE" "mediaserver/x" "" "$WORK/out-empty-version"

assert_refused "module-outside-root" 2 "invalid module path" "$WORK/out-outside" \
  bash "$SUT" "$FIXTURE" "../mediaserver/x" "v1.2.3" "$WORK/out-outside"

assert_refused "usage-args" 2 "usage: release-package.sh ROOT MODULE VERSION OUT_DIR" "$WORK/out-usage" \
  bash "$SUT" "$FIXTURE" "mediaserver/x"

PLANTED_SUT="$WORK/release-package-no-license.sh"
# shellcheck disable=SC2016 # Why: the text must match the file unexpanded.
sed '/-C "\$ROOT_ABS" \.\/LICENSE/d' "$SUT" > "$PLANTED_SUT"
if cmp -s -- "$SUT" "$PLANTED_SUT"; then
  fail "planted-readback-defect" "sed did not modify $PLANTED_SUT"
fi
assert_refused "planted-readback-defect" 1 "expected 1 ./LICENSE entry, found 0" "$WORK/out-planted" \
  bash "$PLANTED_SUT" "$FIXTURE" "mediaserver/x" "v1.2.3" "$WORK/out-planted"

OUT_KAVITA="$WORK/out-kavita"
kavita_base="$(bash "$SUT" "$REPO_ROOT" "mediaserver/kavita" "v2.0.0" "$OUT_KAVITA")"
[ "$kavita_base" = "mediaserver_kavita_v2.0.0_source" ] || fail "real-module-kavita" "stdout '$kavita_base'"
(cd "$OUT_KAVITA" && sha256sum -c "${kavita_base}.checksums.txt" >/dev/null) || fail "real-module-kavita" "sha256sum -c failed"
assert_single_matching_license "real-module-kavita" "$OUT_KAVITA/${kavita_base}.tar.gz" "$REPO_ROOT/LICENSE"
echo "ok   real-module-kavita"

REAL_WF="$REPO_ROOT/.github/workflows/release.yml"
sed 's/release-package\.sh/other-script.sh/' "$REAL_WF" > "$WORK/wf-no-call.yml"
if check_release_workflow "$WORK/wf-no-call.yml"; then
  fail "release-workflow-wiring" "planted workflow without release-package.sh accepted"
fi
printf '\n          tar -tzf dist/out.tar.gz\n' >> "$WORK/wf-no-call.yml"
cp -- "$REAL_WF" "$WORK/wf-with-tar.yml"
printf '\n          tar -tzf dist/out.tar.gz\n' >> "$WORK/wf-with-tar.yml"
if check_release_workflow "$WORK/wf-with-tar.yml"; then
  fail "release-workflow-wiring" "planted workflow with own tar command accepted"
fi
check_release_workflow "$REAL_WF" || fail "release-workflow-wiring" "$REAL_WF does not wire release-package.sh cleanly"
echo "ok   release-workflow-wiring"

echo "release package: all cases pass"
