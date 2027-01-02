#!/usr/bin/env bash
# Planted cases for tools/pr-text.sh against a stub of gh: both refs yield the
# current text, and a wrong ref or a wrong answer fails.
#   usage: tools/pr-text_test.sh
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=tools/testlib.sh
. "$HERE/testlib.sh"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
SHA=0123456789abcdef0123456789abcdef01234567

# Why: the stub fails as often as the file failures says, then prints the planted answer.
cat > "$WORK/gh" <<'STUB'
#!/usr/bin/env bash
set -euo pipefail
here="$(dirname "$0")"
printf '%s\n' "$*" >> "$here/calls"
left="$(cat "$here/failures")"
if [ "$left" -gt 0 ]; then
  echo "$((left - 1))" > "$here/failures"
  echo 'stub: HTTP 502' >&2
  exit 1
fi
cat "$here/answer"
STUB
chmod 0755 "$WORK/gh"

# read_text FAILURES ANSWER REF: runs the script and prints the last call, the title and the body.
read_text() {
  echo "$1" > "$WORK/failures"
  printf '%s' "$2" > "$WORK/answer"
  rm -f "$WORK/calls" "$WORK/title" "$WORK/body"
  GH_BIN="$WORK/gh" PR_TEXT_PAUSE=0 bash "$HERE/pr-text.sh" owner/name "$3" "$WORK/title" "$WORK/body" > /dev/null || return 1
  printf '%s|%s|%s' "$(tail -n 1 "$WORK/calls")" "$(cat "$WORK/title")" "$(cat "$WORK/body")"
}
# shellcheck disable=SC2016 # Why: the title must reach the file unexpanded.
GOOD='{"number":7,"title":"fix!: $(x) `y`","body":"a\r\nb"}'
# shellcheck disable=SC2016 # Why: the title must reach the file unexpanded.
WANT=$'api repos/owner/name/pulls/7|fix!: $(x) `y`|a\r\nb'
expect_output pull-request "$WANT" read_text 0 "$GOOD" refs/pull/7/merge
expect_output merge-group "$WANT" read_text 0 "$GOOD" "refs/heads/gh-readonly-queue/main/pr-7-$SHA"
expect_output merge-group-slashed-base "$WANT" read_text 0 "$GOOD" "refs/heads/gh-readonly-queue/lts/pr-9/pr-7-$SHA"
expect_output two-failures "$WANT" read_text 2 "$GOOD" refs/pull/7/merge
expect_output no-body 'api repos/owner/name/pulls/7|fix: x|' read_text 0 '{"number":7,"title":"fix: x","body":null}' refs/pull/7/merge
expect_refusal three-failures 'after 3 attempts' read_text 3 "$GOOD" refs/pull/7/merge
expect_refusal other-number 'after 3 attempts' read_text 0 '{"number":8,"title":"fix: x"}' refs/pull/7/merge
expect_refusal empty-answer 'after 3 attempts' read_text 0 '' refs/pull/7/merge
expect_refusal no-title 'after 3 attempts' read_text 0 '{"number":7,"title":""}' refs/pull/7/merge
for ref in refs/heads/main refs/pull/7/head refs/pull/0/merge "refs/heads/pr-7-$SHA" refs/heads/gh-readonly-queue/main/pr-7-abc x/refs/pull/7/merge; do
  expect_refusal "ref $ref" 'names no pull request' read_text 0 "$GOOD" "$ref"
done
expect_status missing-argument 2 'usage' bash "$HERE/pr-text.sh" owner/name refs/pull/7/merge

echo "pull request text: every case behaves as expected"
