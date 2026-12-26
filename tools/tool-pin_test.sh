#!/usr/bin/env bash
# Exercise tools/tool-pin.sh data parsing, validation, and no-source repository policy.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=/dev/null
. "$HERE/testlib.sh"
ROOT="$(cd "$HERE/.." && pwd)"
SUT="$HERE/tool-pin.sh"
WORK="$(mktemp -d)"
trap 'rm -rf -- "$WORK"' EXIT

GOOD_SHA='0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef'
GOOD_DIGEST='sha256:fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210'
NONHEX_64='g123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef'

PIN_FILE="$WORK/pins.env"
cat > "$PIN_FILE" <<PINS
# fixture pin file
TOOL_VERSION=1.2.3
TOOL_SHA256=$GOOD_SHA
TOOL_DIGEST=$GOOD_DIGEST
DUP_VERSION=1.2.3
DUP_VERSION=4.5.6
QUOTED_VERSION="1.2.3"
SQUOTED_VERSION='1.2.3'
COMMENTED_VERSION=1.2.3 # trailing comment
BAD_SHORT_VERSION=1.2
BAD_PREFIX_VERSION=v1.2.3
BAD_SHORT_SHA256=abc123
BAD_HEX_SHA256=$NONHEX_64
BAD_NOPREFIX_DIGEST=$GOOD_SHA
BAD_SHORT_DIGEST=sha256:abc123
BAD_HEX_DIGEST=sha256:$NONHEX_64
OTHER_PIN=1.2.3
PINS

# Why: run tool-pin.sh from a different working directory without explicit pin-file argument.
run_from_other_dir() {
  (
    cd "$WORK/other-cwd"
    bash "$SUT" TRIVY_VERSION
  )
}

# Why: forbid running tool-versions.env with . or source across tracked scripts, workflows and Makefiles.
check_no_sourced_pins() {
  local repo="$1" hits status=0
  local pattern='(^|[[:space:];&|(`"@+-]|'\'')(\.|source)[[:space:]]+(--[[:space:]]+)?["'\'']?([^[:space:];#"'\'']*/)?tool-versions\.env([[:space:];#)"'\''`]|$)'
  hits="$(git -C "$repo" grep -nE "$pattern" -- '*.sh' '*.yml' '*.yaml' 'Makefile' ':(glob)**/Makefile')" || status=$?
  if [ "$status" -eq 0 ]; then
    printf '%s\n' "$hits" >&2
    return 1
  fi
  if [ "$status" -ne 1 ]; then
    printf 'git grep failed with status %s\n' "$status" >&2
    return 1
  fi
  return 0
}

expect_output good_version '1.2.3' bash "$SUT" TOOL_VERSION "$PIN_FILE"
expect_output good_sha256 "$GOOD_SHA" bash "$SUT" TOOL_SHA256 "$PIN_FILE"
expect_output good_digest "$GOOD_DIGEST" bash "$SUT" TOOL_DIGEST "$PIN_FILE"

expect_status missing_pin 1 'MISSING_VERSION: expected exactly one pin, found 0' bash "$SUT" MISSING_VERSION "$PIN_FILE"
expect_status double_pin 1 'DUP_VERSION: expected exactly one pin, found 2' bash "$SUT" DUP_VERSION "$PIN_FILE"
expect_status double_quoted_pin 1 'QUOTED_VERSION: invalid version "1.2.3"' bash "$SUT" QUOTED_VERSION "$PIN_FILE"
expect_status single_quoted_pin 1 "SQUOTED_VERSION: invalid version '1.2.3'" bash "$SUT" SQUOTED_VERSION "$PIN_FILE"
expect_status trailing_comment 1 'COMMENTED_VERSION: expected exactly one pin, found 0' bash "$SUT" COMMENTED_VERSION "$PIN_FILE"

expect_status invalid_short_version 1 'BAD_SHORT_VERSION: invalid version 1.2' bash "$SUT" BAD_SHORT_VERSION "$PIN_FILE"
expect_status invalid_prefix_version 1 'BAD_PREFIX_VERSION: invalid version v1.2.3' bash "$SUT" BAD_PREFIX_VERSION "$PIN_FILE"
expect_status invalid_short_sha256 1 'BAD_SHORT_SHA256: invalid sha256 abc123' bash "$SUT" BAD_SHORT_SHA256 "$PIN_FILE"
expect_status invalid_hex_sha256 1 "BAD_HEX_SHA256: invalid sha256 $NONHEX_64" bash "$SUT" BAD_HEX_SHA256 "$PIN_FILE"
expect_status invalid_noprefix_digest 1 "BAD_NOPREFIX_DIGEST: invalid digest $GOOD_SHA" bash "$SUT" BAD_NOPREFIX_DIGEST "$PIN_FILE"
expect_status invalid_short_digest 1 'BAD_SHORT_DIGEST: invalid digest sha256:abc123' bash "$SUT" BAD_SHORT_DIGEST "$PIN_FILE"
expect_status invalid_hex_digest 1 "BAD_HEX_DIGEST: invalid digest sha256:$NONHEX_64" bash "$SUT" BAD_HEX_DIGEST "$PIN_FILE"

expect_status unknown_ending 1 'OTHER_PIN: unknown pin kind' bash "$SUT" OTHER_PIN "$PIN_FILE"

expect_status bad_name_lower 2 'usage: tool-pin.sh NAME [pin-file]' bash "$SUT" tool_VERSION "$PIN_FILE"
expect_status bad_name_underscore 2 'usage: tool-pin.sh NAME [pin-file]' bash "$SUT" _VERSION "$PIN_FILE"
expect_status bad_name_digit 2 'usage: tool-pin.sh NAME [pin-file]' bash "$SUT" 1TOOL_VERSION "$PIN_FILE"
expect_status bad_name_hyphen 2 'usage: tool-pin.sh NAME [pin-file]' bash "$SUT" TOOL-NAME_VERSION "$PIN_FILE"
expect_status bad_name_empty 2 'usage: tool-pin.sh NAME [pin-file]' bash "$SUT" '' "$PIN_FILE"

expect_status wrong_argc_zero 2 'usage: tool-pin.sh NAME [pin-file]' bash "$SUT"
expect_status wrong_argc_three 2 'usage: tool-pin.sh NAME [pin-file]' bash "$SUT" TOOL_VERSION "$PIN_FILE" extra
expect_status missing_file 1 'pin file not found:' bash "$SUT" TOOL_VERSION "$WORK/absent.env"

MARKER="$WORK/MARKER"
printf 'touch %s\nSAFE_VERSION=3.4.5\n' "$MARKER" > "$WORK/statement.env"
expect_output shell_statement_not_run '3.4.5' bash "$SUT" SAFE_VERSION "$WORK/statement.env"
if [ -e "$MARKER" ]; then
  echo 'FAIL shell_statement_not_run: MARKER was created' >&2
  exit 1
fi

printf 'CMD_VERSION=%s(touch %s)\n' '$' "$MARKER" > "$WORK/cmdsub-space.env"
expect_status cmdsub_space_refused 1 'CMD_VERSION: expected exactly one pin, found 0' bash "$SUT" CMD_VERSION "$WORK/cmdsub-space.env"
if [ -e "$MARKER" ]; then
  echo 'FAIL cmdsub_space_refused: MARKER was created' >&2
  exit 1
fi

printf '#!/usr/bin/env bash\ntouch %s\n' "$MARKER" > "$WORK/touch-marker.sh"
chmod 0755 "$WORK/touch-marker.sh"
printf 'CMD_VERSION=%s(%s)\n' '$' "$WORK/touch-marker.sh" > "$WORK/cmdsub-nospace.env"
expect_status cmdsub_nospace_refused 1 "CMD_VERSION: invalid version \$($WORK/touch-marker.sh)" bash "$SUT" CMD_VERSION "$WORK/cmdsub-nospace.env"
if [ -e "$MARKER" ]; then
  echo 'FAIL cmdsub_nospace_refused: MARKER was created' >&2
  exit 1
fi

mkdir -p "$WORK/other-cwd/tools"
printf 'TRIVY_VERSION=99.99.99\n' > "$WORK/other-cwd/tools/tool-versions.env"
WANT_TRIVY="$(bash "$SUT" TRIVY_VERSION "$ROOT/tools/tool-versions.env")"
expect_output other_working_directory "$WANT_TRIVY" run_from_other_dir

FIXTURE="$WORK/fixture-repo"
mkdir -p "$FIXTURE/tools" "$FIXTURE/.github/workflows" "$FIXTURE/nested"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" init -q
cp "$SUT" "$FIXTURE/tools/tool-pin.sh"
cp "$HERE/tool-pin_test.sh" "$FIXTURE/tools/tool-pin_test.sh"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add tools/tool-pin.sh tools/tool-pin_test.sh
expect_pass fixture_clean check_no_sourced_pins "$FIXTURE"

printf '%s tools/%s\n' '.' 'tool-versions.env' > "$FIXTURE/planted.sh"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add planted.sh
expect_refusal planted_dot_sh 'planted.sh:1:' check_no_sourced_pins "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f planted.sh

printf '      - run: %s "%sROOT/tools/%s"\n' 'source' '$' 'tool-versions.env' > "$FIXTURE/.github/workflows/planted.yml"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add .github/workflows/planted.yml
expect_refusal planted_source_yml '.github/workflows/planted.yml:1:' check_no_sourced_pins "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f .github/workflows/planted.yml

printf 'run: %s ./tools/%s\n' '.' 'tool-versions.env' > "$FIXTURE/planted.yaml"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add planted.yaml
expect_refusal planted_dot_yaml 'planted.yaml:1:' check_no_sourced_pins "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f planted.yaml

printf 'all:\n\t@%s tools/%s\n' '.' 'tool-versions.env' > "$FIXTURE/Makefile"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add Makefile
expect_refusal planted_makefile 'Makefile:2:' check_no_sourced_pins "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f Makefile

printf 'all:\n\t%s ../tools/%s\n' 'source' 'tool-versions.env' > "$FIXTURE/nested/Makefile"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add nested/Makefile
expect_refusal planted_nested_makefile 'nested/Makefile:2:' check_no_sourced_pins "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f nested/Makefile

expect_pass repository_no_sourced_pins check_no_sourced_pins "$ROOT"

echo 'tool-pin: all planted cases pass'
