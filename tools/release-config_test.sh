#!/usr/bin/env bash
# Why: planted test cases and repository check for release-please configuration.
set -euo pipefail

if [ "${BASH_VERSINFO[0]}" -lt 4 ]; then
  echo "release-config_test.sh: needs bash >= 4 (mapfile); macOS: install a current bash" >&2
  exit 2
fi

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=tools/testlib.sh
. "$HERE/testlib.sh"
REPO_ROOT="$(cd "$HERE/.." && pwd)"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

# setup_generator_dir: stage tracked go.mod files and generator into an isolated temporary git repo.
setup_generator_dir() {
  local target="$1"
  local -a mod_files
  local f
  mkdir -p "$target/tools"
  cp "$REPO_ROOT/tools/gen-release-please.sh" "$target/tools/gen-release-please.sh"
  cp "$REPO_ROOT/tools/module-tag.sh" "$target/tools/module-tag.sh"
  cp "$REPO_ROOT/tools/semver-sort.sh" "$target/tools/semver-sort.sh"
  if [ -f "$REPO_ROOT/tools/release-as.txt" ]; then
    cp "$REPO_ROOT/tools/release-as.txt" "$target/tools/release-as.txt"
  fi
  mapfile -t mod_files < <(git -C "$REPO_ROOT" ls-files '*go.mod')
  for f in "${mod_files[@]}"; do
    mkdir -p "$target/$(dirname "$f")"
    cp "$REPO_ROOT/$f" "$target/$f"
  done
  git -C "$target" init -q
  git -C "$target" add -A
  (
    cd "$target"
    bash tools/gen-release-please.sh >/dev/null 2>&1
  )
}

# check_generator_match: verify config matches generator output when gen_dir is provided.
check_generator_match() {
  local config="$1"
  local gen_dir="${2:-}"

  if [ -n "$gen_dir" ]; then
    if [ ! -d "$gen_dir" ] || [ ! -f "$gen_dir/tools/gen-release-please.sh" ]; then
      printf 'FAIL %s: generator directory invalid: %s\n' "$config" "$gen_dir" >&2
      return 1
    fi
    (
      cd "$gen_dir"
      bash tools/gen-release-please.sh >/dev/null 2>&1
    )
    if ! cmp -s "$gen_dir/release-please-config.json" "$config"; then
      printf 'FAIL %s: does not match generator output; edit tools/gen-release-please.sh to update\n' "$config" >&2
      return 1
    fi
  fi
  return 0
}

# check_config_structure: verify pull-request-header and separate-pull-requests fields are valid.
check_config_structure() {
  local config="$1"
  local header sep_pr

  if ! jq -e 'has("pull-request-header") and ."pull-request-header" != null' "$config" >/dev/null 2>&1; then
    printf 'FAIL %s: missing pull-request-header\n' "$config" >&2
    return 1
  fi

  header="$(jq -r '."pull-request-header"' "$config")"
  if [ -z "$header" ]; then
    printf 'FAIL %s: pull-request-header is empty\n' "$config" >&2
    return 1
  fi

  sep_pr="$(jq -r '."separate-pull-requests"' "$config")"
  if [ "$sep_pr" != "false" ]; then
    printf 'FAIL %s: separate-pull-requests must be false (got: %s)\n' "$config" "$sep_pr" >&2
    return 1
  fi
  return 0
}

# check_skip_github_release: verify skip-github-release resolves to true for every package.
check_skip_github_release() {
  local config="$1"

  if ! jq -e '."skip-github-release" == true and ([.packages[] | select(has("skip-github-release")) | ."skip-github-release" != true] | any | not)' "$config" >/dev/null 2>&1; then
    printf 'FAIL %s: skip-github-release must resolve to true for every package\n' "$config" >&2
    return 1
  fi
  return 0
}

# check_header_headings: verify pull-request-header contains all top-level headings from PR template.
check_header_headings() {
  local config="$1"
  local template="$REPO_ROOT/.github/pull_request_template.md"
  local header req line found
  local -a required_headings header_lines

  if [ ! -f "$template" ]; then
    printf 'FAIL %s: PR template not found at %s\n' "$config" "$template" >&2
    return 1
  fi

  mapfile -t required_headings < <(grep '^## ' "$template")
  if [ ${#required_headings[@]} -eq 0 ]; then
    printf 'FAIL %s: no headings found in PR template\n' "$config" >&2
    return 1
  fi

  header="$(jq -r '."pull-request-header"' "$config")"
  mapfile -t header_lines < <(printf '%s\n' "$header")

  for req in "${required_headings[@]}"; do
    req="${req%$'\r'}"
    found=0
    for line in "${header_lines[@]}"; do
      line="${line%$'\r'}"
      if [ "$line" = "$req" ]; then
        found=1
        break
      fi
    done
    if [ "$found" -ne 1 ]; then
      printf 'FAIL %s: pull-request-header missing required heading: %s\n' "$config" "$req" >&2
      return 1
    fi
  done
  return 0
}

# check_header_separator: verify pull-request-header does not contain forbidden separator lines.
check_header_separator() {
  local config="$1"
  local header line
  local -a header_lines

  header="$(jq -r '."pull-request-header"' "$config")"
  mapfile -t header_lines < <(printf '%s\n' "$header")

  for line in "${header_lines[@]}"; do
    line="${line%$'\r'}"
    if [ "$line" = "---" ]; then
      printf 'FAIL %s: pull-request-header contains forbidden "---" line\n' "$config" >&2
      return 1
    fi
  done
  return 0
}

# check_header_ticked: verify pull-request-header contains no pre-ticked checklist boxes.
check_header_ticked() {
  local config="$1"
  local header

  header="$(jq -r '."pull-request-header"' "$config")"
  case "$header" in
    *"- [x]"*|*"- [X]"*)
      printf 'FAIL %s: pull-request-header contains a ticked box; leave checklist items for CI\n' "$config" >&2
      return 1
      ;;
  esac
  return 0
}

# check_release_config: verify release-please config structure, PR template headings, and generator fidelity.
check_release_config() {
  local config="$1"
  local gen_dir="${2:-}"

  if [ ! -f "$config" ]; then
    printf 'FAIL %s: config file not found\n' "$config" >&2
    return 1
  fi

  check_config_structure "$config" || return 1
  check_skip_github_release "$config" || return 1
  check_header_headings "$config" || return 1
  check_header_separator "$config" || return 1
  check_header_ticked "$config" || return 1
  check_generator_match "$config" "$gen_dir" || return 1

  printf 'release-please config matches generator and PR template\n'
}

# check_untracked_module: verify generator does not include untracked modules in config or manifest.
check_untracked_module() {
  local gen_dir="$1"
  local extra_mod="$2"
  (
    cd "$gen_dir"
    bash tools/gen-release-please.sh >/dev/null 2>&1
  ) || {
    printf 'FAIL %s: generator failed\n' "case_g" >&2
    return 1
  }
  if grep -q "\"$extra_mod\"" "$gen_dir/release-please-config.json" "$gen_dir/.release-please-manifest.json"; then
    printf 'FAIL %s: generator output includes untracked module: %s\n' "case_g" "$extra_mod" >&2
    return 1
  fi
  printf 'untracked module %s absent from generator output\n' "$extra_mod"
}

# check_atomic_failure: verify generator fails atomically without modifying existing files on tag lookup error.
check_atomic_failure() {
  local gen_dir="$1" label="$2" stage="$3"
  local gen_rc=0
  (
    cd "$gen_dir"
    PATH="$gen_dir:$PATH" bash tools/gen-release-please.sh >/dev/null 2>&1
  ) || gen_rc=$?
  if [ "$gen_rc" -eq 0 ]; then
    printf 'FAIL %s: generator unexpectedly succeeded despite failing tag lookup\n' "$label" >&2
    return 1
  fi
  if [ ! -f "$gen_dir/tag.called" ]; then
    printf 'FAIL %s: failing tag lookup stub was never called\n' "$label" >&2
    return 1
  fi
  if ! cmp -s "$gen_dir/release-please-config.json" "$gen_dir/config.before"; then
    printf 'FAIL %s: release-please-config.json modified on failure\n' "$label" >&2
    return 1
  fi
  if ! cmp -s "$gen_dir/.release-please-manifest.json" "$gen_dir/manifest.before"; then
    printf 'FAIL %s: .release-please-manifest.json modified on failure\n' "$label" >&2
    return 1
  fi
  if [ "$stage" = manifest ] && [ ! -f "$gen_dir/temp.seen" ]; then
    printf 'FAIL %s: lookup failed before manifest stage\n' "$label" >&2
    return 1
  fi
  if [ "$stage" = validation ] && [ -f "$gen_dir/temp.seen" ]; then
    printf 'FAIL %s: validation lookup reached temporary file creation\n' "$label" >&2
    return 1
  fi
  if [ "$stage" = validation ] && compgen -G "$gen_dir/.release-please-config.*" >/dev/null; then
    printf 'FAIL %s: validation created a temporary config file\n' "$label" >&2
    return 1
  fi
  printf 'generator failed atomically at %s (rc=%d), config and manifest unmodified\n' "$stage" "$gen_rc"
}

# write_failing_git_stub: fail either generator tag lookup stage while accepting Git's leading -c arguments.
write_failing_git_stub() {
  local gen_dir="$1" real_git="$2"
  cat <<EOFSTUB > "$gen_dir/git"
#!/usr/bin/env bash
for arg in "\$@"; do
  if [ "\$arg" = "for-each-ref" ]; then
    touch "$gen_dir/tag.called"
    for temp in "$gen_dir"/.release-please-config.*; do
      if [ -e "\$temp" ]; then
        touch "$gen_dir/temp.seen"
      fi
    done
    exit 1
  fi
done
exec "$real_git" "\$@"
EOFSTUB
  chmod +x "$gen_dir/git"
}

# check_nested_tag_manifest: verify parent module manifest ignores nested module tag.
check_nested_tag_manifest() {
  local gen_dir="$1"
  local manifest="$gen_dir/.release-please-manifest.json"
  local meta_ver tvmaze_ver

  (
    cd "$gen_dir"
    bash tools/gen-release-please.sh >/dev/null 2>&1
  ) || {
    printf 'FAIL %s: generator failed\n' "case_i" >&2
    return 1
  }

  if [ ! -f "$manifest" ]; then
    printf 'FAIL %s: manifest file not found: %s\n' "case_i" "$manifest" >&2
    return 1
  fi

  meta_ver="$(jq -r '."metadata"' "$manifest")"
  tvmaze_ver="$(jq -r '."metadata/video/tvmaze"' "$manifest")"

  if [ "$meta_ver" != "1.4.3" ]; then
    printf 'FAIL %s: manifest "metadata" expected 1.4.3, got %s\n' "case_i" "$meta_ver" >&2
    return 1
  fi
  if [ "$tvmaze_ver" != "1.3.5" ]; then
    printf 'FAIL %s: manifest "metadata/video/tvmaze" expected 1.3.5, got %s\n' "case_i" "$tvmaze_ver" >&2
    return 1
  fi
  printf 'manifest holds expected module versions: metadata=%s, metadata/video/tvmaze=%s\n' "$meta_ver" "$tvmaze_ver"
}

# check_forced_version: verify a forced version reaches its own module entry and no other.
check_forced_version() {
  local gen_dir="$1" version="${2:-2.98.7}" label="${3:-case_m}" got want
  want="{\"arr\":\"$version\"}"
  (cd "$gen_dir" && bash tools/gen-release-please.sh >/dev/null) || return 1
  got="$(jq -c '.packages | with_entries(select(.value["release-as"])) | map_values(.["release-as"])' "$gen_dir/release-please-config.json")"
  if [ "$got" != "$want" ]; then
    printf 'FAIL %s: forced versions %s, want %s\n' "$label" "$got" "$want" >&2
    return 1
  fi
  printf 'forced versions: %s\n' "$got"
}

# run_generator: run the generator with its error output visible to the refusal cases.
run_generator() {
  (cd "$1" && bash tools/gen-release-please.sh)
}

# check_forced_refusal: assert a forced version fails with status 1 before either output changes.
check_forced_refusal() {
  local gen_dir="$1" label="$2" needle="$3"
  expect_status "$label" 1 "gen-release-please.sh: tools/release-as.txt: $needle" run_generator "$gen_dir"
  if ! cmp -s "$gen_dir/release-please-config.json" "$gen_dir/config.before"; then
    printf 'FAIL %s: config changed on refusal\n' "$label" >&2
    return 1
  fi
  if ! cmp -s "$gen_dir/.release-please-manifest.json" "$gen_dir/manifest.before"; then
    printf 'FAIL %s: manifest changed on refusal\n' "$label" >&2
    return 1
  fi
}

GEN_DIR="$WORK/gen"
setup_generator_dir "$GEN_DIR"
BASE_CONFIG="$GEN_DIR/release-please-config.json"

# Why: case a: config without pull-request-header must be refused.
jq 'del(."pull-request-header")' "$BASE_CONFIG" > "$WORK/case_a.json"
expect_refusal "case_a: config without pull-request-header" "missing pull-request-header" check_release_config "$WORK/case_a.json"

# Why: case b: header missing ## Checklist heading must be refused.
jq '."pull-request-header" |= gsub("## Checklist"; "## Notes")' "$BASE_CONFIG" > "$WORK/case_b.json"
expect_refusal "case_b: header missing ## Checklist" "## Checklist" check_release_config "$WORK/case_b.json"

# Why: case c: header containing a '---' line must be refused.
jq '."pull-request-header" += "\n---\n"' "$BASE_CONFIG" > "$WORK/case_c.json"
expect_refusal "case_c: header with a '---' line" "---" check_release_config "$WORK/case_c.json"

# Why: case d: separate-pull-requests set to true must be refused.
jq '."separate-pull-requests" = true' "$BASE_CONFIG" > "$WORK/case_d.json"
expect_refusal "case_d: separate-pull-requests is true" "separate-pull-requests" check_release_config "$WORK/case_d.json"

# Why: case j: top-level skip-github-release deleted must be refused.
jq 'del(."skip-github-release")' "$BASE_CONFIG" > "$WORK/case_j.json"
expect_refusal "case_j: top-level skip-github-release deleted" "skip-github-release" check_release_config "$WORK/case_j.json"

# Why: case k: top-level skip-github-release set to false must be refused.
jq '."skip-github-release" = false' "$BASE_CONFIG" > "$WORK/case_k.json"
expect_refusal "case_k: top-level skip-github-release is false" "skip-github-release" check_release_config "$WORK/case_k.json"

# Why: case l: package overriding skip-github-release to false must be refused.
jq '(.packages | .[keys[0]]["skip-github-release"]) = false' "$BASE_CONFIG" > "$WORK/case_l.json"
expect_refusal "case_l: one package sets skip-github-release to false" "skip-github-release" check_release_config "$WORK/case_l.json"

# Why: case e: committed config differing from generator output by one byte must be refused.
sed 's/release-type/Release-type/' "$BASE_CONFIG" > "$WORK/case_e.json"
expect_refusal "case_e: committed config differing from generator output" "tools/gen-release-please.sh" check_release_config "$WORK/case_e.json" "$GEN_DIR"

# Why: case f: header containing a ticked box (- [x]) must be refused.
jq '."pull-request-header" += "\n- [x] ticked checklist item\n"' "$BASE_CONFIG" > "$WORK/case_f.json"
expect_refusal "case_f: header with a ticked box" "ticked" check_release_config "$WORK/case_f.json"

# Why: case g: untracked go.mod in working tree must not enter generator output.
CASE_G_DIR="$WORK/case_g"
setup_generator_dir "$CASE_G_DIR"
mkdir -p "$CASE_G_DIR/extra/mod"
touch "$CASE_G_DIR/extra/mod/go.mod"
expect_pass "case_g: generator ignores untracked module" check_untracked_module "$CASE_G_DIR" "extra/mod"

# Why: case h: failing tag lookup must fail atomically without touching config or manifest.
CASE_H_DIR="$WORK/case_h"
setup_generator_dir "$CASE_H_DIR"
: > "$CASE_H_DIR/tools/release-as.txt"
cp "$REPO_ROOT/release-please-config.json" "$CASE_H_DIR/release-please-config.json"
cp "$REPO_ROOT/.release-please-manifest.json" "$CASE_H_DIR/.release-please-manifest.json"
cp "$CASE_H_DIR/release-please-config.json" "$CASE_H_DIR/config.before"
cp "$CASE_H_DIR/.release-please-manifest.json" "$CASE_H_DIR/manifest.before"

REAL_GIT="$(command -v git)"
write_failing_git_stub "$CASE_H_DIR" "$REAL_GIT"

expect_pass "case_h: manifest lookup fails atomically" check_atomic_failure "$CASE_H_DIR" case_h manifest

# Why: a forced entry triggers a validation lookup before temporary files exist.
CASE_X_DIR="$WORK/case_x"
setup_generator_dir "$CASE_X_DIR"
printf 'arr 2.9.0\n' > "$CASE_X_DIR/tools/release-as.txt"
cp "$CASE_X_DIR/release-please-config.json" "$CASE_X_DIR/config.before"
cp "$CASE_X_DIR/.release-please-manifest.json" "$CASE_X_DIR/manifest.before"
write_failing_git_stub "$CASE_X_DIR" "$REAL_GIT"
expect_pass "case_x: validation lookup fails before temporary files" check_atomic_failure "$CASE_X_DIR" case_x validation

# Why: case i: parent module manifest must not pick up nested module tag.
CASE_I_DIR="$WORK/case_i"
setup_generator_dir "$CASE_I_DIR"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$CASE_I_DIR" -c user.name=fixture -c user.email=fixture@example.invalid commit -q -m "initial"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$CASE_I_DIR" -c user.name=fixture -c user.email=fixture@example.invalid tag metadata/v1.4.3
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$CASE_I_DIR" -c user.name=fixture -c user.email=fixture@example.invalid tag metadata/video/tvmaze/v1.3.5
expect_pass "case_i: parent module ignores nested module tag" check_nested_tag_manifest "$CASE_I_DIR"

# Why: case m: a forced version must reach exactly the module it names.
CASE_M_DIR="$WORK/case_m"
setup_generator_dir "$CASE_M_DIR"
printf '# comment\n\narr 2.98.7' > "$CASE_M_DIR/tools/release-as.txt"
expect_pass "case_m: forced version reaches its module only" check_forced_version "$CASE_M_DIR"
cp "$CASE_M_DIR/release-please-config.json" "$CASE_M_DIR/config.before"
cp "$CASE_M_DIR/.release-please-manifest.json" "$CASE_M_DIR/manifest.before"

# Why: case n: a forced version for a directory that is no module must be refused.
printf 'arr/nosuch 1.2.3\n' > "$CASE_M_DIR/tools/release-as.txt"
expect_refusal "case_n: forced version for an unknown module" "no such module: arr/nosuch" run_generator "$CASE_M_DIR"

# Why: case o: a tag name in place of a plain version must be refused.
printf 'arr v1.2.3\n' > "$CASE_M_DIR/tools/release-as.txt"
expect_refusal "case_o: forced version with a leading v" "arr v1.2.3" run_generator "$CASE_M_DIR"

# Why: case p: a module listed twice must be refused before output changes.
printf 'arr 2.8.0\narr 2.9.0\n' > "$CASE_M_DIR/tools/release-as.txt"
check_forced_refusal "$CASE_M_DIR" "case_p: duplicate forced version" "arr is listed twice"

# Why: case q: a forced version below the newest exact-module tag must be refused.
CASE_Q_DIR="$WORK/case_q"
setup_generator_dir "$CASE_Q_DIR"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$CASE_Q_DIR" -c user.name=fixture -c user.email=fixture@example.invalid commit -q -m "initial"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$CASE_Q_DIR" -c user.name=fixture -c user.email=fixture@example.invalid tag arr/v2.9.0
cp "$CASE_Q_DIR/release-please-config.json" "$CASE_Q_DIR/config.before"
cp "$CASE_Q_DIR/.release-please-manifest.json" "$CASE_Q_DIR/manifest.before"
printf 'arr 2.8.0\n' > "$CASE_Q_DIR/tools/release-as.txt"
check_forced_refusal "$CASE_Q_DIR" "case_q: version below newest tag" "arr 2.8.0 is lower than its newest tag arr/v2.9.0"

# Why: case r: a forced major must match a versioned module path.
printf 'arr 1.0.0\n' > "$CASE_M_DIR/tools/release-as.txt"
check_forced_refusal "$CASE_M_DIR" "case_r: wrong major for versioned path" "arr 1.0.0 does not fit module path github.com/plurano/goenvoy/arr/v2"

# Why: case s: a module path without a major suffix cannot take major 2.
printf 'metadata 2.0.0\n' > "$CASE_M_DIR/tools/release-as.txt"
check_forced_refusal "$CASE_M_DIR" "case_s: wrong major for unsuffixed path" "metadata 2.0.0 does not fit module path github.com/plurano/goenvoy/metadata"

# Why: case t: a leading zero in any version part must be refused.
printf 'arr 2.08.0\n' > "$CASE_M_DIR/tools/release-as.txt"
check_forced_refusal "$CASE_M_DIR" "case_t: leading zero in version" "want <module directory> <X.Y.Z>, got: arr 2.08.0"

# Why: case u: a forced version equal to the newest tag remains accepted.
printf 'arr 2.9.0\n' > "$CASE_Q_DIR/tools/release-as.txt"
expect_pass "case_u: version equal to newest tag" check_forced_version "$CASE_Q_DIR" "2.9.0" "case_u"

# Why: case v: numeric comparison places 2.10.0 after 2.9.0.
printf 'arr 2.10.0\n' > "$CASE_Q_DIR/tools/release-as.txt"
expect_pass "case_v: two-digit minor exceeds newest tag" check_forced_version "$CASE_Q_DIR" "2.10.0" "case_v"

# Why: a stable forced version may follow its own prerelease tag.
CASE_Y_DIR="$WORK/case_y"
setup_generator_dir "$CASE_Y_DIR"
: > "$CASE_Y_DIR/tools/release-as.txt"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$CASE_Y_DIR" -c user.name=fixture -c user.email=fixture@example.invalid commit -q -m initial
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$CASE_Y_DIR" tag arr/v2.9.0-rc.1
printf 'arr 2.9.0\n' > "$CASE_Y_DIR/tools/release-as.txt"
expect_pass "case_y: stable forced version follows prerelease tag" check_forced_version "$CASE_Y_DIR" "2.9.0" "case_y"

# Why: a stable manifest must not regress to the only local prerelease tag.
: > "$CASE_Y_DIR/tools/release-as.txt"
jq '.arr = "2.9.0"' "$CASE_Y_DIR/.release-please-manifest.json" > "$CASE_Y_DIR/manifest.next"
mv "$CASE_Y_DIR/manifest.next" "$CASE_Y_DIR/.release-please-manifest.json"
cp "$CASE_Y_DIR/release-please-config.json" "$CASE_Y_DIR/config.before"
cp "$CASE_Y_DIR/.release-please-manifest.json" "$CASE_Y_DIR/manifest.before"
expect_status "case_z: stable manifest refuses prerelease tag" 1 "records arr 2.9.0, newest local tag gives 2.9.0-rc.1" run_generator "$CASE_Y_DIR"
cmp "$CASE_Y_DIR/release-please-config.json" "$CASE_Y_DIR/config.before"
cmp "$CASE_Y_DIR/.release-please-manifest.json" "$CASE_Y_DIR/manifest.before"

# Why: a higher prerelease tag still outranks an older forced stable version.
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$CASE_Y_DIR" tag arr/v2.10.0-rc.1
printf 'arr 2.9.0\n' > "$CASE_Y_DIR/tools/release-as.txt"
check_forced_refusal "$CASE_Y_DIR" "case_aa: higher prerelease rejects forced stable" "arr 2.9.0 is lower than its newest tag arr/v2.10.0-rc.1"

# Why: a recorded prerelease may advance to its stable tag.
CASE_AB_DIR="$WORK/case_ab"
setup_generator_dir "$CASE_AB_DIR"
: > "$CASE_AB_DIR/tools/release-as.txt"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$CASE_AB_DIR" -c user.name=fixture -c user.email=fixture@example.invalid commit -q -m initial
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$CASE_AB_DIR" tag arr/v2.9.0
jq '.arr = "2.9.0-rc.1"' "$CASE_AB_DIR/.release-please-manifest.json" > "$CASE_AB_DIR/manifest.next"
mv "$CASE_AB_DIR/manifest.next" "$CASE_AB_DIR/.release-please-manifest.json"
expect_pass "case_ab: stable tag advances prerelease manifest" run_generator "$CASE_AB_DIR"
expect_output "case_ab: manifest records stable version" "2.9.0" jq -r '.arr' "$CASE_AB_DIR/.release-please-manifest.json"

# Why: numeric prerelease identifiers must not replace a higher recorded text identifier.
CASE_AC_DIR="$WORK/case_ac"
setup_generator_dir "$CASE_AC_DIR"
: > "$CASE_AC_DIR/tools/release-as.txt"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$CASE_AC_DIR" -c user.name=fixture -c user.email=fixture@example.invalid commit -q -m initial
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$CASE_AC_DIR" tag arr/v2.9.0-alpha.1
jq '.arr = "2.9.0-alpha.beta"' "$CASE_AC_DIR/.release-please-manifest.json" > "$CASE_AC_DIR/manifest.next"
mv "$CASE_AC_DIR/manifest.next" "$CASE_AC_DIR/.release-please-manifest.json"
cp "$CASE_AC_DIR/release-please-config.json" "$CASE_AC_DIR/config.before"
cp "$CASE_AC_DIR/.release-please-manifest.json" "$CASE_AC_DIR/manifest.before"
expect_status "case_ac: text prerelease manifest refuses numeric tag" 1 "records arr 2.9.0-alpha.beta, newest local tag gives 2.9.0-alpha.1" run_generator "$CASE_AC_DIR"
cmp "$CASE_AC_DIR/release-please-config.json" "$CASE_AC_DIR/config.before"
cmp "$CASE_AC_DIR/.release-please-manifest.json" "$CASE_AC_DIR/manifest.before"

# Why: a sorter error inside the manifest conditional must abort before either output changes.
jq '.arr = "not-a-version"' "$CASE_AC_DIR/.release-please-manifest.json" > "$CASE_AC_DIR/manifest.next"
mv "$CASE_AC_DIR/manifest.next" "$CASE_AC_DIR/.release-please-manifest.json"
cp "$CASE_AC_DIR/.release-please-manifest.json" "$CASE_AC_DIR/manifest.before"
expect_status "case_ad: sorter failure aborts generator" 1 'semver-sort.sh: invalid version: "not-a-version"' run_generator "$CASE_AC_DIR"
cmp "$CASE_AC_DIR/release-please-config.json" "$CASE_AC_DIR/config.before"
cmp "$CASE_AC_DIR/.release-please-manifest.json" "$CASE_AC_DIR/manifest.before"

# Why: case w: a checkout without the newest tag must not lower the recorded version.
rm "$CASE_Q_DIR/tools/release-as.txt"
run_generator "$CASE_Q_DIR"
cp "$CASE_Q_DIR/release-please-config.json" "$CASE_Q_DIR/config.before"
cp "$CASE_Q_DIR/.release-please-manifest.json" "$CASE_Q_DIR/manifest.before"
git -C "$CASE_Q_DIR" tag -d arr/v2.9.0 >/dev/null
expect_status "case_w: newest tag missing locally" 1 "records arr 2.9.0, newest local tag gives 0.0.0; run git fetch --tags" run_generator "$CASE_Q_DIR"
cmp "$CASE_Q_DIR/release-please-config.json" "$CASE_Q_DIR/config.before"
cmp "$CASE_Q_DIR/.release-please-manifest.json" "$CASE_Q_DIR/manifest.before"

# Why: positive case: committed repository configuration matches generator and PR template.
expect_pass "repo: committed config matches generator and PR template" check_release_config "$REPO_ROOT/release-please-config.json" "$GEN_DIR"

echo "release-config: all planted cases pass"
