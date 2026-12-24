#!/usr/bin/env bash
# Exercise tools/doc-links.sh on planted repositories, one link form each.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=/dev/null
. "$HERE/testlib.sh"
WORK="$(mktemp -d)"
trap 'rm -rf -- "$WORK"' EXIT

# Why: build a repository with one upstream page and one planted file, then report the checker's exit status.
run_case() {
  local file="$1" text="$2" repo="$WORK/repo"
  rm -rf -- "$repo"
  mkdir -p "$repo/docs/upstream" "$repo/docs/adr" "$repo/$(dirname "$file")"
  printf '# Page\n' > "$repo/docs/upstream/arr-good.md"
  printf '.workingdir/\n' > "$repo/.gitignore"
  printf '%b\n' "$text" > "$repo/$file"
  printf '.*\n' > "$repo/.lycheeignore"
  git -C "$repo" init -q
  git -C "$repo" add -A
  mkdir "$repo/.workingdir"
  printf 'private\n' > "$repo/.workingdir/STATE.md"
  status=0
  bash "$HERE/doc-links.sh" "$repo" > "$WORK/out" 2>&1 || status=$?
}

want() {
  local expected="$1" name="$2"
  run_case "$3" "$4"
  if [ "$status" -ne "$expected" ]; then
    printf 'FAIL %s: exit %s, want %s\n' "$name" "$status" "$expected" >&2
    cat "$WORK/out" >&2
    exit 1
  fi
}

# Links that lead to a missing file.
want 1 without_docs_folder docs/a.md '[x](upstream/arr-nope.md)'
want 1 dot_step docs/a.md '[x](./upstream/arr-nope.md)'
want 1 parent_step docs/adr/a.md '[x](../upstream/arr-nope.md)'
want 1 sibling_page docs/upstream/arr-good.md '[x](arr-nope.md)'
want 1 definition docs/a.md '[x]\n\n[x]: upstream/arr-nope.md'
want 1 image docs/a.md '![x](upstream/arr-nope.png)'
want 1 step_inside_path README.md '[x](docs/./upstream/arr-nope.md)/../../..'
want 1 steps_in_anchor README.md '[x](docs//upstream/arr-nope.md#/../../..)'
want 1 letter_case README.md '[x](docs/Upstream/arr-nope.md)'
want 1 character_reference README.md '[x](docs&#47;upstream/arr-nope.md)'
want 1 percent_encoding README.md '[x](docs/%75pstream/arr-nope.md)'
want 1 next_line docs/a.md '[x](\nupstream/arr-nope.md)'
want 1 next_quoted_line docs/a.md '> [x](\n> upstream/arr-nope.md)'
want 1 untracked_target README.md '[x](.workingdir/STATE.md)'

want 1 hidden_folder .github/a.md '[x](upstream/arr-nope.md)'

# Links with the wrong number of steps to a page that exists.
want 1 wrong_depth docs/adr/a.md '[x](docs/upstream/arr-good.md)'
want 1 folder_wrong_depth docs/adr/a.md '[x](../docs/upstream)'
want 1 angled_with_space docs/adr/a.md '[x](<wrong ../docs/upstream/arr-good.md >)'
want 1 mdc_file rules/a.mdc '[x](docs/upstream/arr-good.md)'
want 1 html_attribute docs/adr/a.md '<a href="docs/upstream/arr-good.md">x</a>'
want 1 html_spaces docs/adr/a.md '<a href = "docs/upstream/arr-good.md" >x</a>'
want 1 html_space_after docs/adr/a.md '<a title="t" href= "docs/upstream/arr-good.md" >x</a>'
want 1 html_next_line docs/adr/a.md 'See <a href=\n"docs/upstream/arr-good.md">x</a>'
want 1 html_block docs/adr/a.md '<div>\n<a href=\n"docs/upstream/arr-good.md">x</a>\n</div>'
want 1 html_image docs/a.md '<img src = "docs/upstream/x.png">'

# Links that lead out of the repository, to a file that exists on this machine.
want 1 above_repository README.md '[x](../tracked)'
want 1 above_repository_encoded README.md '[x](%2e%2e/tracked)'
want 1 above_repository_html README.md '<a href="../files">x</a>'
want 1 back_by_name README.md '[x](../repo/docs/upstream/arr-good.md)'
want 1 system_file README.md '![x](../../../../../../etc/passwd)'
want 1 system_file_address README.md '[x](file:///etc/passwd)'

# Names that lychee would read as a mail address or a glob, or would not read as Markdown.
want 1 image_like_mail README.md '![x](nope@2x.png)'
want 1 image_like_mail_folder README.md '[x](docs/nope@2x.png)'
want 1 image_like_mail_reference README.md '![x](nope&#64;2x.png)'
want 1 brackets_in_name 'notes[v2].md' '[x](nope.md)'
want 1 star_in_name 'a*.md' '[x](nope.md)'
want 1 braces_in_name 'a{b,c}.md' '[x](nope.md)'
want 1 upper_case_suffix B.MD '[x](nope.md)'
want 1 long_suffix b.markdown '[x](nope.md)'
want 1 mdc_copy_name a.mdc '[x](a.mdc.md)'

# Good links, and text that is no link. A line that starts with ">" is a quote, so html_quote holds no link in CommonMark.
want 0 good_link docs/a.md '[x](upstream/arr-good.md#page)'
want 0 good_definition docs/a.md '[x]\n\n[x]: upstream/arr-good.md "t"'
want 0 good_html docs/a.md '<a href = "upstream/arr-good.md" >x</a>'
want 0 good_folder docs/adr/a.md '[x](../upstream/)'
want 0 good_mdc rules/a.mdc '[x](../docs/upstream/arr-good.md)'
want 0 good_brackets_in_name 'docs/notes[v2].md' '[x](upstream/arr-good.md)'
want 0 good_at_in_name 'docs/a@2x.md' '[x](a@2x.md)'
want 0 mail_address docs/a.md '[x](mailto:a@example.test)'
want 0 mail_address_in_text docs/a.md 'Write to a@example.test or <b@example.test>.'
want 0 good_from_root docs/a.md '[x](/docs/upstream/arr-good.md)'
want 0 web_address docs/a.md '[x](https://example.test/upstream/arr-nope.md)'
# shellcheck disable=SC2016 # Why: the backticks are Markdown code marks, not a command.
want 0 code docs/a.md '`[x](upstream/arr-nope.md)`'
want 0 html_quote docs/adr/a.md '<a href=\n"docs/upstream/arr-good.md"\n>x</a>'

# Why: a tracked rules/a.mdc.md must be read beside rules/a.mdc, not replaced by its copy.
want_both() {
  run_case rules/a.mdc plain
  printf '[x](nope.md)\n' > "$WORK/repo/rules/a.mdc.md"
  git -C "$WORK/repo" add -A -- rules
  status=0
  bash "$HERE/doc-links.sh" "$WORK/repo" > "$WORK/out" 2>&1 || status=$?
  [ "$status" -eq 1 ] || { printf 'FAIL mdc_beside_md: exit %s, want 1\n' "$status" >&2; exit 1; }
}
want_both

# Why: a missing or different lychee must stop the check, not pass it.
export LYCHEE="$WORK/absent"
want 2 lychee_missing README.md 'plain'
printf '#!/bin/sh\necho "lychee 0.0.1"\n' > "$WORK/other"
chmod 0755 "$WORK/other"
export LYCHEE="$WORK/other"
want 2 lychee_version README.md 'plain'
# shellcheck disable=SC2016 # Why: the planted script expands $1 when it runs.
printf '#!/bin/sh\n[ "$1" = --version ] && echo "lychee %s" && exit 0\nexit 1\n' \
  "$(sed -n 's/^LYCHEE_VERSION=//p' "$HERE/tool-versions.env")" > "$WORK/other"
want 2 lychee_failure README.md 'plain'

# Why: the real lychee runs, but one step of it goes wrong.
stub() {
  {
    printf '#!/bin/sh\ncase "$*" in\n'
    printf '  *--dump-inputs*) %s ;;\n  *json*) %s ;;\nesac\nexec lychee "$@"\n' "$1" "$2"
  } > "$WORK/other"
}
stub 'exit 0' ':'
want 2 lychee_skips_input README.md 'plain'
stub ':' 'exit 1'
want 2 lychee_scan_failure README.md 'plain'
stub ':' 'echo "no report"; exit 0'
want 2 lychee_bad_report README.md 'plain'
stub ':' 'echo "{\"error_map\":{},\"timeout_map\":{},\"success_map\":{},\"excluded_map\":{}}"; exit 2'
want 2 lychee_error_without_link README.md 'plain'

echo 'doc-links: all planted cases pass'
