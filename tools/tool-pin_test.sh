#!/usr/bin/env bash
# Exercise tools/tool-pin.sh data parsing, validation, and pin-file mention allow-list policy.
set -euo pipefail
export LC_ALL=C

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=/dev/null
. "$HERE/testlib.sh"
ROOT="$(cd "$HERE/.." && pwd)"
SUT="$HERE/tool-pin.sh"
WORK="$(mktemp -d)"
trap 'rm -rf -- "$WORK"' EXIT

GOOD_SHA='0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef'
UPPER_SHA="${GOOD_SHA^^}"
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
BAD_SHORT_VERSION=1.2
BAD_PREFIX_VERSION=v1.2.3
BAD_SHORT_SHA256=abc123
BAD_HEX_SHA256=$NONHEX_64
BAD_UPPER_SHA256=$UPPER_SHA
BAD_NOPREFIX_DIGEST=$GOOD_SHA
BAD_SHORT_DIGEST=sha256:abc123
BAD_HEX_DIGEST=sha256:$NONHEX_64
BAD_UPPER_DIGEST=sha256:$UPPER_SHA
OTHER_PIN=1.2.3
PINS

# Why: isolate each malformed line so an earlier refusal cannot mask the case under test.
expect_invalid_first_line() {
  local name="$1" pin="$2" line="$3" file="$WORK/$1.env"
  printf '%s\nA_VERSION=1.0.0\n' "$line" > "$file"
  expect_status "$name" 1 $'error: invalid pin file line 1\n' bash "$SUT" "$pin" "$file"
}

# Why: run tool-pin.sh from a different working directory without explicit pin-file argument.
run_from_other_dir() {
  (
    cd "$WORK/other-cwd"
    bash "$SUT" TRIVY_VERSION
  )
}

mapfile -t ALLOWED_PIN_FILE_MENTIONS <<'ALLOWED'
.github/generated-files	tools/tool-versions.env
.github/workflows/docs.yml	- tools/tool-versions.env
Makefile	osv-scan: ## OSV scan of every tracked go.mod, all severities (needs osv-scanner at OSV_SCANNER_VERSION from tools/tool-versions.env; CI runs it before merge)
lefthook.yml	tools/tool-versions.env >&2; exit 1; fi
tools/osv-scan.sh	echo "osv-scan: osv-scanner is not installed; install the version pinned as OSV_SCANNER_VERSION in tools/tool-versions.env" >&2
tools/pin-literals.sh	PIN_FILE="${1:-$ROOT/tools/tool-versions.env}"
tools/pin-literals.sh	printf "%s:%d: %s literal duplicated outside tools/tool-versions.env\n", path, hits[j], name
tools/tool-pin.sh	PIN_FILE="$HERE/tool-versions.env"
tools/tool-pins.sh	PIN_FILE="${1:-tools/tool-versions.env}"
tools/tool-pins.sh	tmp="$(mktemp "$PIN_DIR/.tool-versions.env.XXXXXX")" || die 'cannot create temporary pin file'
ALLOWED

# Why: an allow-list, because a list of ways to run a file is never complete.
check_pin_file_mentions() {
  local repo="$1" hits_file status=0 failed=0
  local path line_no text trimmed candidate entry listed
  hits_file="$(mktemp "$WORK/pin-mentions.XXXXXX")" || return 1
  GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 \
    git -C "$repo" grep --no-color --no-heading --no-break --full-name -z -nIF \
    -e 'tool-versions.env' -- ':!*.md' > "$hits_file" || status=$?
  if [ "$status" -eq 1 ]; then
    rm -f -- "$hits_file"
    return 0
  fi
  if [ "$status" -ne 0 ]; then
    rm -f -- "$hits_file"
    printf 'git grep failed with status %s\n' "$status" >&2
    return 1
  fi
  while IFS= read -r -d '' path && IFS= read -r -d '' line_no && IFS= read -r text; do
    if [ "$path" = 'tools/pin-literals_test.sh' ] \
      || [ "$path" = 'tools/tool-pin_test.sh' ] \
      || [ "$path" = 'tools/tool-pins_test.sh' ] \
      || [ "$path" = 'tools/pr-body_test.sh' ]; then
      continue
    fi
    trimmed="${text#"${text%%[![:blank:]]*}"}"
    trimmed="${trimmed%"${trimmed##*[![:blank:]]}"}"
    if [ "${trimmed#'#'}" != "$trimmed" ]; then
      continue
    fi
    candidate="${path}"$'\t'"${trimmed}"
    listed=0
    for entry in "${ALLOWED_PIN_FILE_MENTIONS[@]}"; do
      if [ "$candidate" = "$entry" ]; then
        listed=1
        break
      fi
    done
    if [ "$listed" -eq 0 ]; then
      printf '%s:%s: %s\n' "$path" "$line_no" "$text" >&2
      failed=1
    fi
  done < "$hits_file"
  rm -f -- "$hits_file"
  return "$failed"
}

expect_output good_version '1.2.3' bash "$SUT" TOOL_VERSION "$PIN_FILE"
expect_output good_sha256 "$GOOD_SHA" bash "$SUT" TOOL_SHA256 "$PIN_FILE"
expect_output good_digest "$GOOD_DIGEST" bash "$SUT" TOOL_DIGEST "$PIN_FILE"

expect_status missing_pin 1 'MISSING_VERSION: expected exactly one pin, found 0' bash "$SUT" MISSING_VERSION "$PIN_FILE"
expect_status double_pin 1 'DUP_VERSION: expected exactly one pin, found 2' bash "$SUT" DUP_VERSION "$PIN_FILE"
printf 'A_VERSION=1.2.3\nA_VERSION=9.9.9 # note\n' > "$WORK/double-comment.env"
expect_status double_pin_with_comment 1 $'error: invalid pin file line 2\n' bash "$SUT" A_VERSION "$WORK/double-comment.env"

for spelling in export space tab readonly; do
  case "$spelling" in
    export) prefix='export ' ;;
    space) prefix=' ' ;;
    tab) prefix=$'\t' ;;
    readonly) prefix='readonly ' ;;
  esac
  printf 'A_VERSION=1.0.0\n%sA_VERSION=2.0.0\n' "$prefix" > "$WORK/$spelling.env"
  expect_status "hidden_pin_$spelling" 1 $'error: invalid pin file line 2\n' bash "$SUT" A_VERSION "$WORK/$spelling.env"
done

printf '# comment\n\n bad line\nother bad line\n' > "$WORK/invalid.env"
expect_status first_invalid_before_missing 1 $'error: invalid pin file line 3\n' bash "$SUT" A_VERSION "$WORK/invalid.env"

expect_invalid_first_line double_quoted_pin QUOTED_VERSION 'QUOTED_VERSION="1.2.3"'
expect_invalid_first_line single_quoted_pin SQUOTED_VERSION "SQUOTED_VERSION='1.2.3'"
expect_invalid_first_line trailing_comment COMMENTED_VERSION 'COMMENTED_VERSION=1.2.3 # trailing comment'
expect_invalid_first_line trailing_blank TRAILING_BLANK_VERSION 'TRAILING_BLANK_VERSION=1.2.3 '

expect_invalid_first_line other_command A_VERSION 'OTHER=1 printf'
(
  cd "$WORK"
  expect_invalid_first_line other_cmdsub A_VERSION "OTHER=\$(touch marker)"
  if [ -e marker ]; then
    echo 'FAIL other_cmdsub: marker was created' >&2
    exit 1
  fi
)
expect_invalid_first_line other_second_pin A_VERSION 'OTHER=1 ; A_VERSION=9.9.9'
expect_invalid_first_line other_open_quote A_VERSION 'OTHER="'
expect_invalid_first_line other_backslash A_VERSION "OTHER=1\\"
expect_invalid_first_line other_carriage_return A_VERSION $'OTHER=1\r'

expect_status invalid_short_version 1 'BAD_SHORT_VERSION: invalid version 1.2' bash "$SUT" BAD_SHORT_VERSION "$PIN_FILE"
expect_status invalid_prefix_version 1 'BAD_PREFIX_VERSION: invalid version v1.2.3' bash "$SUT" BAD_PREFIX_VERSION "$PIN_FILE"
expect_status invalid_short_sha256 1 'BAD_SHORT_SHA256: invalid sha256 abc123' bash "$SUT" BAD_SHORT_SHA256 "$PIN_FILE"
expect_status invalid_hex_sha256 1 "BAD_HEX_SHA256: invalid sha256 $NONHEX_64" bash "$SUT" BAD_HEX_SHA256 "$PIN_FILE"
expect_status invalid_upper_sha256 1 "BAD_UPPER_SHA256: invalid sha256 $UPPER_SHA" bash "$SUT" BAD_UPPER_SHA256 "$PIN_FILE"
expect_status invalid_noprefix_digest 1 "BAD_NOPREFIX_DIGEST: invalid digest $GOOD_SHA" bash "$SUT" BAD_NOPREFIX_DIGEST "$PIN_FILE"
expect_status invalid_short_digest 1 'BAD_SHORT_DIGEST: invalid digest sha256:abc123' bash "$SUT" BAD_SHORT_DIGEST "$PIN_FILE"
expect_status invalid_hex_digest 1 "BAD_HEX_DIGEST: invalid digest sha256:$NONHEX_64" bash "$SUT" BAD_HEX_DIGEST "$PIN_FILE"
expect_status invalid_upper_digest 1 "BAD_UPPER_DIGEST: invalid digest sha256:$UPPER_SHA" bash "$SUT" BAD_UPPER_DIGEST "$PIN_FILE"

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
expect_status shell_statement_not_run 1 $'error: invalid pin file line 1\n' bash "$SUT" SAFE_VERSION "$WORK/statement.env"
if [ -e "$MARKER" ]; then
  echo 'FAIL shell_statement_not_run: MARKER was created' >&2
  exit 1
fi

printf 'CMD_VERSION=%s(touch %s)\n' '$' "$MARKER" > "$WORK/cmdsub-space.env"
expect_status cmdsub_space_refused 1 $'error: invalid pin file line 1\n' bash "$SUT" CMD_VERSION "$WORK/cmdsub-space.env"
if [ -e "$MARKER" ]; then
  echo 'FAIL cmdsub_space_refused: MARKER was created' >&2
  exit 1
fi

printf '#!/usr/bin/env bash\ntouch %s\n' "$MARKER" > "$WORK/touch-marker.sh"
chmod 0755 "$WORK/touch-marker.sh"
printf 'CMD_VERSION=%s(%s)\n' '$' "$WORK/touch-marker.sh" > "$WORK/cmdsub-nospace.env"
expect_status cmdsub_nospace_refused 1 $'error: invalid pin file line 1\n' bash "$SUT" CMD_VERSION "$WORK/cmdsub-nospace.env"
if [ -e "$MARKER" ]; then
  echo 'FAIL cmdsub_nospace_refused: MARKER was created' >&2
  exit 1
fi

mkdir -p "$WORK/other-cwd/tools"
printf 'TRIVY_VERSION=99.99.99\n' > "$WORK/other-cwd/tools/tool-versions.env"
WANT_TRIVY="$(bash "$SUT" TRIVY_VERSION "$ROOT/tools/tool-versions.env")"
expect_output other_working_directory "$WANT_TRIVY" run_from_other_dir

FIXTURE="$WORK/fixture-repo"
mkdir -p "$FIXTURE/tools" "$FIXTURE/.github/workflows" "$FIXTURE/nested" "$FIXTURE/docs"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" init -q
cp "$SUT" "$FIXTURE/tools/tool-pin.sh"
cp "$HERE/tool-pin_test.sh" "$FIXTURE/tools/tool-pin_test.sh"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add tools/tool-pin.sh tools/tool-pin_test.sh
expect_pass fixture_clean check_pin_file_mentions "$FIXTURE"

printf '%s tools/%s\n' '.' 'tool-versions.env' > "$FIXTURE/planted.sh"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add planted.sh
expect_refusal planted_dot_sh 'planted.sh:1:' check_pin_file_mentions "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f planted.sh

printf '      - run: %s "%sROOT/tools/%s"\n' 'source' '$' 'tool-versions.env' > "$FIXTURE/.github/workflows/planted.yml"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add .github/workflows/planted.yml
expect_refusal planted_source_yml '.github/workflows/planted.yml:1:' check_pin_file_mentions "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f .github/workflows/planted.yml

printf 'run: %s ./tools/%s\n' '.' 'tool-versions.env' > "$FIXTURE/planted.yaml"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add planted.yaml
expect_refusal planted_dot_yaml 'planted.yaml:1:' check_pin_file_mentions "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f planted.yaml

printf 'all:\n\t@%s tools/%s\n' '.' 'tool-versions.env' > "$FIXTURE/Makefile"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add Makefile
expect_refusal planted_makefile 'Makefile:2:' check_pin_file_mentions "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f Makefile

printf 'all:\n\t%s ../tools/%s\n' 'source' 'tool-versions.env' > "$FIXTURE/nested/Makefile"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add nested/Makefile
expect_refusal planted_nested_makefile 'nested/Makefile:2:' check_pin_file_mentions "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f nested/Makefile

PLANTED_MENTIONS=(
  "planted_var_prefix|planted.sh|1|. \"\$repo_root\"/tools/tool-versions.env"
  "planted_dirname|planted.sh|1|. \"\$(dirname \"\$0\")/tool-versions.env\""
  'planted_or_exit|planted.sh|1|. tools/tool-versions.env|| exit 1'
  'planted_escaped_dot|planted.sh|1|\. tools/tool-versions.env'
  "planted_eval_cat|planted.sh|1|eval \"\$(cat tools/tool-versions.env)\""
  "planted_export_xargs|planted.sh|1|export \$(grep -v '^#' tools/tool-versions.env | xargs)"
  'planted_set_a|planted.sh|1|set -a; . ./tools/tool-versions.env; set +a'
  "planted_workflow_expr|.github/workflows/planted.yml|1|. \${{ github.workspace }}/tools/tool-versions.env"
  'planted_dockerfile|Dockerfile|1|RUN . tools/tool-versions.env'
  $'planted_continuation|planted.sh|2|. \\\n  tools/tool-versions.env'
)
for planted_case in "${PLANTED_MENTIONS[@]}"; do
  case_name="${planted_case%%|*}"
  case_rest="${planted_case#*|}"
  case_path="${case_rest%%|*}"
  case_rest="${case_rest#*|}"
  case_line="${case_rest%%|*}"
  case_body="${case_rest#*|}"
  mkdir -p "$(dirname "$FIXTURE/$case_path")"
  printf '%s\n' "$case_body" > "$FIXTURE/$case_path"
  GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add "$case_path"
  expect_refusal "$case_name" "$case_path:$case_line:" check_pin_file_mentions "$FIXTURE"
  GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f "$case_path"
done

printf '  # . tools/tool-versions.env\n' > "$FIXTURE/planted.sh"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add planted.sh
expect_pass comment_line_allowed check_pin_file_mentions "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f planted.sh

mkdir -p "$FIXTURE/docs"
printf '. tools/tool-versions.env\n' > "$FIXTURE/docs/notes.md"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add docs/notes.md
expect_pass markdown_file_allowed check_pin_file_mentions "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f docs/notes.md

mkdir -p "$FIXTURE/.github/workflows"
printf '      - tools/tool-versions.env\n' > "$FIXTURE/.github/workflows/docs.yml"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add .github/workflows/docs.yml
expect_pass listed_line_at_listed_path check_pin_file_mentions "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f .github/workflows/docs.yml

mkdir -p "$FIXTURE/.github/workflows"
printf '      - tools/tool-versions.env\n' > "$FIXTURE/.github/workflows/other.yml"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add .github/workflows/other.yml
expect_refusal listed_line_other_path '.github/workflows/other.yml:1:' check_pin_file_mentions "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f .github/workflows/other.yml

printf 'PIN_FILE="%s{1:-tools/tool-versions.env}" ; . tools/tool-versions.env\n' '$' > "$FIXTURE/tools/tool-pins.sh"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add tools/tool-pins.sh
expect_refusal listed_line_appended 'tools/tool-pins.sh:1:' check_pin_file_mentions "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f tools/tool-pins.sh

printf '. tools/tool-versions.env\n' > "$FIXTURE/other_test.sh"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add other_test.sh
expect_refusal root_other_test_refused 'other_test.sh:1:' check_pin_file_mentions "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f other_test.sh

printf '. tools/tool-versions.env\n' > "$FIXTURE/tools/other_test.sh"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add tools/other_test.sh
expect_refusal tools_other_test_refused 'tools/other_test.sh:1:' check_pin_file_mentions "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f tools/other_test.sh

printf 'FOO=1 # tools/tool-versions.env\n' > "$FIXTURE/planted.sh"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add planted.sh
expect_refusal trailing_comment_mention_refused 'planted.sh:1:' check_pin_file_mentions "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f planted.sh

printf '. tools/tool-versions.env\nsource tools/tool-versions.env\n' > "$FIXTURE/planted.sh"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" add planted.sh
expect_status multiple_hits_first_reported 1 'planted.sh:1: . tools/tool-versions.env' check_pin_file_mentions "$FIXTURE"
expect_status multiple_hits_second_reported 1 'planted.sh:2: source tools/tool-versions.env' check_pin_file_mentions "$FIXTURE"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$FIXTURE" rm -q -f planted.sh

expect_pass repository_pin_file_mentions check_pin_file_mentions "$ROOT"

echo 'tool-pin: all planted cases pass'
