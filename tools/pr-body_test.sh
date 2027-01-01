#!/usr/bin/env bash
# Why: planted PR bodies exercise template acceptance and rejection without forge access.
set -euo pipefail

if (( BASH_VERSINFO[0] < 4 || (BASH_VERSINFO[0] == 4 && BASH_VERSINFO[1] < 4) )); then
  echo "pr-body_test.sh: needs bash >= 4.4 (mapfile, local -n); macOS: install a current bash" >&2
  exit 2
fi

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=tools/testlib.sh
# shellcheck disable=SC1091
. "$HERE/testlib.sh"
REPO_ROOT="$(cd "$HERE/.." && pwd)"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
CHECK="$HERE/pr-body.sh"
TEMPLATE="$REPO_ROOT/.github/pull_request_template.md"

# Why: derive a valid body from the live template so template wording stays the fixture source.
filled() {
  # shellcheck disable=SC2016
  sed \
    -e 's/^Brief description of the change\.$/Adds a client method./' \
    -e 's/^- \[ \] `arr\/\.\.\.`/- [x] `arr\/...`/' \
    -e 's/^- \[ \] Bug fix/- [x] Bug fix/' \
    -e '/^## Checklist$/,$ s/^- \[ \] /- [x] /' \
    "$TEMPLATE" > "$1"
}

# Why: create the passing source body used by independent mutations below.
BODY="$WORK/filled.md"
filled "$BODY"

# Why: test template defaults, line normalization, and accepted agent footer content.
expect_status 'unfilled template rejected' 1 'Description is empty' bash "$CHECK" "$TEMPLATE"
expect_pass 'filled template accepted' bash "$CHECK" "$BODY"

# Why: module scope covers client files and their upstream pages, but excludes unrelated paths and prefix collisions.
CHANGED="$WORK/changed.txt"
printf '%s\n' arr/sonarr/sonarr.go docs/upstream/arr-sonarr.md > "$CHANGED"
expect_pass 'module files and upstream page in scope' bash "$CHECK" --changed-files "$CHANGED" "$BODY"
printf '%s\n' .github/workflows/ci.yml >> "$CHANGED"
expect_status 'scope creep rejected' 1 '.github/workflows/ci.yml lies outside the ticked modules' bash "$CHECK" --changed-files "$CHANGED" "$BODY"
printf '%s\n' arrx/a.go > "$CHANGED"
expect_status 'module prefix boundary enforced' 1 'arrx/a.go lies outside the ticked modules' bash "$CHECK" --changed-files "$CHANGED" "$BODY"
printf '%s\n' docs/upstream/metadata-video-omdb.md > "$CHANGED"
expect_status 'other upstream page rejected' 1 'docs/upstream/metadata-video-omdb.md lies outside the ticked modules' bash "$CHECK" --changed-files "$CHANGED" "$BODY"
# Why: exact service selections cover their upstream page without granting sibling or longer-name scope.
# shellcheck disable=SC2016
sed 's|^- \[x\] `arr/\.\.\.`|- [x] `arr/sonarr`|' "$BODY" > "$WORK/sonarr.md"
printf '%s\n' docs/upstream/arr-radarr.md > "$CHANGED"
expect_status 'service excludes sibling upstream page' 1 'docs/upstream/arr-radarr.md lies outside the ticked modules' bash "$CHECK" --changed-files "$CHANGED" "$WORK/sonarr.md"
printf '%s\n' docs/upstream/arr-sonarrx.md > "$CHANGED"
expect_status 'service upstream page boundary enforced' 1 'docs/upstream/arr-sonarrx.md lies outside the ticked modules' bash "$CHECK" --changed-files "$CHANGED" "$WORK/sonarr.md"
printf '%s\n' arr/sonarr/go.mod docs/upstream/arr-sonarr.md > "$CHANGED"
if scope_output=$(bash "$CHECK" --changed-files "$CHANGED" "$WORK/sonarr.md" 2>&1); then scope_status=0; else scope_status=$?; fi
expect_pass 'service body check ran' test "$scope_status" -eq 0
expect_pass 'service module and its upstream page in scope' test "${scope_output#*lies outside the ticked modules}" = "$scope_output"
# shellcheck disable=SC2016
sed 's|^- \[x\] `arr/\.\.\.`|- [x] `metadata/game/steam`|' "$BODY" > "$WORK/steam.md"
printf '%s\n' docs/upstream/metadata-game-steam.md > "$CHANGED"
if scope_output=$(bash "$CHECK" --changed-files "$CHANGED" "$WORK/steam.md" 2>&1); then scope_status=0; else scope_status=$?; fi
expect_pass 'nested service body check ran' test "$scope_status" -eq 0
expect_pass 'nested service upstream page in scope' test "${scope_output#*lies outside the ticked modules}" = "$scope_output"
printf '%s\n' .github/workflows/ci.yml > "$CHANGED"
sed 's/^- \[ \] Repository-wide/- [x] Repository-wide/' "$BODY" > "$WORK/repo-wide.md"
expect_pass 'repository-wide scope accepted' bash "$CHECK" --changed-files "$CHANGED" "$WORK/repo-wide.md"
# Why: only a repository-wide label at the start of the entry grants unrestricted scope.
sed 's/^- \[x\] Repository-wide (tools, CI, docs)$/- [x] Repository-wide/' "$WORK/repo-wide.md" > "$WORK/repo-wide-bare.md"
expect_pass 'bare repository-wide scope accepted' bash "$CHECK" --changed-files "$CHANGED" "$WORK/repo-wide-bare.md"
# shellcheck disable=SC2016
sed 's|^- \[x\] `arr/\.\.\.`$|- [x] `arr/...` (not Repository-wide)|' "$BODY" > "$WORK/repo-wide-note.md"
expect_status 'repository-wide mention grants no scope' 1 '.github/workflows/ci.yml lies outside the ticked modules' bash "$CHECK" --changed-files "$CHANGED" "$WORK/repo-wide-note.md"
sed 's/^- \[x\] Repository-wide (tools, CI, docs)$/- [x] Repository-widely/' "$WORK/repo-wide.md" > "$WORK/repo-widely.md"
expect_status 'repository-wide label boundary enforced' 1 '.github/workflows/ci.yml lies outside the ticked modules' bash "$CHECK" --changed-files "$CHANGED" "$WORK/repo-widely.md"
# Why: NUL records preserve quotes, backslashes, embedded newlines, and boundaries before unrelated paths.
printf '%s\0' 'arr/a"b.go' 'arr/c\d.go' > "$CHANGED"
expect_pass 'NUL paths with quotes and backslashes in scope' bash "$CHECK" --changed-files "$CHANGED" "$BODY"
printf '%s\0' 'arr/a"b.go' 'arr/c\d.go' .github/workflows/ci.yml > "$CHANGED"
expect_status 'NUL scope creep rejected' 1 '.github/workflows/ci.yml lies outside the ticked modules' bash "$CHECK" --changed-files "$CHANGED" "$BODY"
printf '%s\0' $'arr/new\nline.go' > "$CHANGED"
expect_pass 'NUL path with an embedded newline in scope' bash "$CHECK" --changed-files "$CHANGED" "$BODY"
# Why: control characters in an offending path must not split its diagnostic across lines.
printf '%s\0' $'other/a\nb.go' > "$CHANGED"
if scope_output=$(bash "$CHECK" --changed-files "$CHANGED" "$BODY" 2>&1); then scope_status=0; else scope_status=$?; fi
expect_pass 'NUL newline path rejected' test "$scope_status" -eq 1
expect_pass 'NUL newline path has one escaped diagnostic' test "$scope_output" = 'FAIL pr-body: other/a\nb.go lies outside the ticked modules; tick its module or Repository-wide'
# Why: a carriage return in a NUL record remains part of its directory name.
printf '%s\0' $'arr\r/file.go' > "$CHANGED"
expect_status 'NUL carriage-return directory rejected' 1 'arr\r/file.go lies outside the ticked modules' bash "$CHECK" --changed-files "$CHANGED" "$BODY"
# Why: whitespace-only NUL records name real files rather than blank lines.
printf '%s\0' ' ' > "$CHANGED"
expect_status 'NUL space-only path rejected' 1 'FAIL pr-body:   lies outside the ticked modules' bash "$CHECK" --changed-files "$CHANGED" "$BODY"
# shellcheck disable=SC2016
sed 's|^- \[x\] `arr/\.\.\.`|- [x] `tools`|' "$BODY" > "$WORK/tools.md"
printf '%s\n' tools/tool-versions.env > "$CHANGED"
if scope_output=$(bash "$CHECK" --changed-files "$CHANGED" "$WORK/tools.md" 2>&1); then scope_status=0; else scope_status=$?; fi
expect_pass 'tools body check ran' test "$scope_status" -eq 0
expect_pass 'tools without ellipsis in scope' test "${scope_output#*lies outside the ticked modules}" = "$scope_output"

# Why: diagnostics name only the first twenty offending paths and count every remaining path once.
: > "$CHANGED"
expected_scope=''
for ((index = 1; index <= 25; index++)); do
  printf 'other/file-%s.go\n' "$index" >> "$CHANGED"
  if ((index <= 20)); then
    expected_scope+="FAIL pr-body: other/file-$index.go lies outside the ticked modules; tick its module or Repository-wide"$'\n'
  fi
done
expected_scope+='FAIL pr-body: ... and 5 more'
expect_status 'scope diagnostics capped' 1 '... and 5 more' bash "$CHECK" --changed-files "$CHANGED" "$BODY"
if scope_output=$(bash "$CHECK" --changed-files "$CHANGED" "$BODY" 2>&1); then scope_status=0; else scope_status=$?; fi
expect_pass 'capped scope status is 1' test "$scope_status" -eq 1
expect_pass 'exactly twenty named paths and one summary' test "$scope_output" = "$expected_scope"

# Why: changed-file input preserves the usage contract and has a bounded, CRLF-tolerant read.
: > "$CHANGED"
expect_pass 'empty changed-file list accepted' bash "$CHECK" --changed-files "$CHANGED" "$BODY"
expect_status 'missing changed-file list rejected' 2 "pr-body: cannot read $WORK/missing.txt" bash "$CHECK" --changed-files "$WORK/missing.txt" "$BODY"
expect_status 'changed-files flag without value rejected' 2 'pr-body: usage' bash "$CHECK" --changed-files
expect_status 'changed-files flag without body rejected' 2 'pr-body: usage' bash "$CHECK" --changed-files "$CHANGED"
expect_status 'directory changed-file list rejected' 2 "pr-body: cannot read $WORK" bash "$CHECK" --changed-files "$WORK" "$BODY"
printf 'arr/sonarr/sonarr.go\r\n\r\n  \r\ndocs/upstream/arr-sonarr.md\r\n' > "$CHANGED"
expect_pass 'CRLF changed-file list accepted' bash "$CHECK" --changed-files "$CHANGED" "$BODY"
for ((index = 0; index < 20000; index++)); do printf '\n'; done > "$CHANGED"
expect_pass 'changed-file list at line limit accepted' bash "$CHECK" --changed-files "$CHANGED" "$BODY"
printf '\n' >> "$CHANGED"
expect_status 'changed-file list over limit rejected' 2 "pr-body: cannot read $CHANGED" bash "$CHECK" --changed-files "$CHANGED" "$BODY"
for ((index = 0; index < 20000; index++)); do printf '\0'; done > "$CHANGED"
expect_pass 'NUL changed-file list at record limit accepted' bash "$CHECK" --changed-files "$CHANGED" "$BODY"
printf '\0' >> "$CHANGED"
expect_status 'NUL changed-file list over limit rejected' 2 "pr-body: cannot read $CHANGED" bash "$CHECK" --changed-files "$CHANGED" "$BODY"

# Why: scope uses visible checked boxes and the first code span, with category slashes mapped to upstream-page hyphens.
# shellcheck disable=SC2016
sed 's|^- \[x\] `arr/\.\.\.`|- [X] `metadata/video/...`|' "$BODY" > "$WORK/nested-module.md"
printf '%s\n' metadata/video/omdb/omdb.go docs/upstream/metadata-video-omdb.md > "$CHANGED"
expect_pass 'uppercase nested module scope accepted' bash "$CHECK" --changed-files "$CHANGED" "$WORK/nested-module.md"
# shellcheck disable=SC2016
sed 's|^- \[x\] `arr/\.\.\.`|- [x] `arr/...` and `metadata/...`|' "$BODY" > "$WORK/two-spans.md"
expect_status 'only first backtick span grants scope' 1 'metadata/video/omdb/omdb.go lies outside the ticked modules' bash "$CHECK" --changed-files "$CHANGED" "$WORK/two-spans.md"
sed 's/^- \[ \] Repository-wide/<!-- - [x] Repository-wide/; s/(tools, CI, docs)$/(tools, CI, docs) -->/' "$BODY" > "$WORK/hidden-wide.md"
printf '%s\n' .github/workflows/ci.yml > "$CHANGED"
expect_status 'hidden repository-wide box grants no scope' 1 '.github/workflows/ci.yml lies outside the ticked modules' bash "$CHECK" --changed-files "$CHANGED" "$WORK/hidden-wide.md"

sed 's/$/\r/' "$BODY" > "$WORK/crlf.md"
expect_pass 'CRLF body accepted' bash "$CHECK" "$WORK/crlf.md"
sed 's/- \[x\] /- [X] /g' "$BODY" > "$WORK/uppercase.md"
expect_pass 'uppercase checkboxes accepted' bash "$CHECK" "$WORK/uppercase.md"
cat "$BODY" > "$WORK/summary.md"
cat >> "$WORK/summary.md" <<'EOF'
## Summary by CodeRabbit

- New features
EOF
expect_pass 'CodeRabbit summary accepted' bash "$CHECK" "$WORK/summary.md"

# Why: ensure type selection and module selection are independently enforced.
sed -e 's/- \[x\] Bug fix/- [ ] Bug fix/' \
  -e 's/- \[ \] New feature \/ API endpoint/- [x] New feature \/ API endpoint (additive client fields)/' \
  "$BODY" > "$WORK/additive.md"
expect_pass 'additive change type accepted' bash "$CHECK" "$WORK/additive.md"
sed 's/- \[x\] Bug fix/- [x] Chore/' "$BODY" > "$WORK/no-type.md"
expect_status 'non-template change type rejected' 1 'no template change type ticked' bash "$CHECK" "$WORK/no-type.md"
# shellcheck disable=SC2016
sed 's/- \[x\] `arr\/\.\.\.`/- [ ] `arr\/...`/' "$BODY" > "$WORK/no-module.md"
expect_status 'unticked module rejected' 1 'no module ticked' bash "$CHECK" "$WORK/no-module.md"
# Why: a ticked box followed only by whitespace names no module.
# shellcheck disable=SC2016
awk '$0 == "- [x] `arr/...`" { $0 = "- [x]  " } { print }' "$BODY" > "$WORK/blank-module.md"
expect_status 'whitespace-only module rejected' 1 'no module ticked' bash "$CHECK" "$WORK/blank-module.md"
# shellcheck disable=SC2016
awk '$0 == "- [x] `arr/...`" { $0 = "- [x] \t" } { print }' "$BODY" > "$WORK/tab-module.md"
expect_status 'tab-only module rejected' 1 'no module ticked' bash "$CHECK" "$WORK/tab-module.md"

# Why: check required headings, checklist content, and empty descriptions.
sed '/^## Checklist$/,$d' "$BODY" > "$WORK/no-checklist.md"
expect_status 'missing checklist heading rejected' 1 'missing heading ## Checklist' bash "$CHECK" "$WORK/no-checklist.md"
# shellcheck disable=SC2016
sed '/`go\.work` updated if new module added/d' "$BODY" > "$WORK/no-go-work.md"
# shellcheck disable=SC2016
expect_status 'missing go.work item rejected' 1 'checklist item missing: `go.work` updated if new module added' bash "$CHECK" "$WORK/no-go-work.md"
sed 's/^Adds a client method\.$/   /' "$BODY" > "$WORK/blank-description.md"
expect_status 'whitespace description rejected' 1 'Description is empty' bash "$CHECK" "$WORK/blank-description.md"

# Why: keep one Renovate fixture frame for each rejected update shape.
renovate_body() {
  local output=$1 header=$2 row=$3 summary=$4 extra=${5-}
  {
    printf '%s\n' \
      'This PR contains the following updates:' \
      '' \
      "$header" \
      '| --- | --- | --- | --- |' \
      "$row" \
      '' \
      '### Release Notes' \
      '' \
      '<details>' \
      "<summary>$summary</summary>"
    if [[ -n $extra ]]; then printf '%s\n' "$extra"; fi
    printf '%s\n' \
      '</details>' \
      '' \
      '---' \
      '### Configuration' \
      'Schedule: Branch creation - At any time.' \
      '- [ ] <!-- rebase-check -->If you want to rebase/retry this PR, check this box' \
      '<!--renovate-debug:planted-->'
  } > "$output"
}
# shellcheck disable=SC2016
renovate_body "$WORK/renovate-go.md" \
  '| Package | Change | Age | Confidence |' \
  '| github.com/golusoris/goenvoy/arr/v2 | `v2.6.3` -> `v2.7.0` |  |  |' \
  'golusoris/goenvoy (github.com/golusoris/goenvoy/arr/v2)'
expect_status 'Renovate Go update rejected' 1 'missing heading ## Description' bash "$CHECK" "$WORK/renovate-go.md"
# shellcheck disable=SC2016
renovate_body "$WORK/renovate-node.md" \
  '| Package | Type | Update | Change |' \
  '| node |  | minor | `26.13.0` -> `26.14.0` |' \
  'nodejs/node (node)' \
  '### [`v26.14.0`]'
expect_status 'Renovate node update rejected' 1 'missing heading ## Module(s) Affected' bash "$CHECK" "$WORK/renovate-node.md"

# Why: short agent checklists must report each omitted required item.
cat > "$WORK/agent-short.md" <<'EOF'
## Description
Adds a client method.

## Module(s) Affected
- [x] `arr/whisparr`

## Type of Change
- [x] New feature / API endpoint (additive client fields)
- [x] Documentation

## Checklist
- [x] Tests pass (`make test-all`).
- [x] Lint passes (`make lint-all`).
- [x] Race tests pass for the whisparr module.

## Summary by CodeRabbit
- New Features
EOF
expect_status 'agent missing tests checklist' 1 'checklist item missing: New functionality has tests' bash "$CHECK" "$WORK/agent-short.md"
# shellcheck disable=SC2016
expect_status 'agent missing example checklist' 1 'checklist item missing: `example_test.go` updated if public API changed' bash "$CHECK" "$WORK/agent-short.md"
# shellcheck disable=SC2016
expect_status 'agent missing go.work checklist' 1 'checklist item missing: `go.work` updated if new module added' bash "$CHECK" "$WORK/agent-short.md"

# Why: command shape and file-size limits fail with usage or read diagnostics.
expect_status 'no arguments rejected' 2 'pr-body: usage' bash "$CHECK"
expect_status 'too many arguments rejected' 2 'pr-body: usage' bash "$CHECK" "$BODY" "$TEMPLATE" "$TEMPLATE"
expect_status 'missing body rejected' 2 'pr-body: cannot read' bash "$CHECK" "$WORK/missing.md"
seq 20001 > "$WORK/too-many-lines.md"
expect_status 'body over line limit rejected' 2 'pr-body: cannot read' bash "$CHECK" "$WORK/too-many-lines.md"
cp "$BODY" "$WORK/limit-body.md"
line_count=$(wc -l < "$WORK/limit-body.md")
for ((index = line_count; index < 20000; index++)); do printf '\n' >> "$WORK/limit-body.md"; done
expect_pass 'body at line limit accepted' bash "$CHECK" "$WORK/limit-body.md"
cp "$TEMPLATE" "$WORK/large-template.md"
line_count=$(wc -l < "$WORK/large-template.md")
for ((index = line_count; index < 501; index++)); do printf '\n' >> "$WORK/large-template.md"; done
expect_status 'template over line limit rejected' 2 'pr-body: cannot read' bash "$CHECK" "$BODY" "$WORK/large-template.md"

# Why: script-relative template lookup must work outside a Git working tree.
# shellcheck disable=SC2016
expect_pass 'default template outside Git tree' bash -c 'cd "$1" && bash "$2" "$3"' _ "$WORK" "$CHECK" "$BODY"

# Why: assemble shared notes-driven body structure once for positive and negative Renovate cases.
renovate_notes_body() {
  local output=$1 notes=$2
  {
    printf '%s\n' \
      '## Description' \
      '' \
      'Renovate proposes this dependency update.' \
      '' \
      '## Pre-Merge Verification Checklist' \
      '' \
      '- [ ] Local verification passed' \
      '' \
      'This PR contains the following updates:' \
      ''
    printf '%s\n' "$notes"
    printf '%s\n' '### Release Notes'
  } > "$output"
}
# Why: exercise the configured Renovate notes with a concrete module directory.
renovate_notes=$(jq -r '.prBodyNotes | join("\n\n")' "$REPO_ROOT/renovate.json" | sed 's|{{#if packageFileDir}}{{packageFileDir}}{{else}}(repository root){{/if}}|arr/lidarr|g')
renovate_notes_body "$WORK/renovate-notes.md" "$renovate_notes"
expect_pass 'Renovate notes accepted' bash "$CHECK" "$WORK/renovate-notes.md"
# Why: Renovate's root marker covers root files only; grouped updates keep each ticked directory in scope.
sed 's|arr/lidarr|(repository root)|g' "$WORK/renovate-notes.md" > "$WORK/renovate-root.md"
printf '%s\n' .node-version > "$CHANGED"
expect_pass 'Renovate repository root file in scope' bash "$CHECK" --changed-files "$CHANGED" "$WORK/renovate-root.md"
printf '%s\n' arr/x.go > "$CHANGED"
expect_status 'Renovate repository root excludes subdirectories' 1 'arr/x.go lies outside the ticked modules' bash "$CHECK" --changed-files "$CHANGED" "$WORK/renovate-root.md"
sed 's|(repository root)|(repository root)/...|' "$WORK/renovate-root.md" > "$WORK/renovate-not-root.md"
printf '%s\n' .node-version > "$CHANGED"
expect_status 'only exact repository root marker grants root scope' 1 '.node-version lies outside the ticked modules' bash "$CHECK" --changed-files "$CHANGED" "$WORK/renovate-not-root.md"
# shellcheck disable=SC2016
sed 's|arr/lidarr|.github/workflows|; /^- \[x\] `.github\/workflows`$/a\
- [x] `.github/actions/install-release-tools`' "$WORK/renovate-notes.md" > "$WORK/renovate-multiple.md"
printf '%s\n' .github/workflows/ci.yml .github/actions/install-release-tools/action.yml > "$CHANGED"
expect_pass 'Renovate multiple ticked directories in scope' bash "$CHECK" --changed-files "$CHANGED" "$WORK/renovate-multiple.md"
# Why: Renovate writes notes once per package version, so a group that spans directories ticks only some of them (PR 511).
printf '%s\n' arr/lidarr/go.mod metadata/tracking/trakt/go.mod > "$CHANGED"
expect_status 'Renovate group without its own tick rejected' 1 'metadata/tracking/trakt/go.mod lies outside the ticked modules' bash "$CHECK" --changed-files "$CHANGED" "$WORK/renovate-notes.md"
for group in 'github actions' 'goenvoy modules' 'go directive'; do
  group_notes=$(jq -r --arg group "$group" '[.packageRules[] | select(.groupName == $group) | .prBodyNotes // [] | .[]] | join("\n\n")' "$REPO_ROOT/renovate.json")
  renovate_notes_body "$WORK/renovate-group.md" "$renovate_notes"$'\n\n'"$group_notes"
  expect_pass "Renovate group '$group' covers every directory" bash "$CHECK" --changed-files "$CHANGED" "$WORK/renovate-group.md"
done
# Why: prove the configured notes fail closed when the go.work checklist item is removed.
renovate_notes_without_go_work=$(jq -r '.prBodyNotes |= map(sub("\n- \\[ \\] `go.work` updated if new module added"; "")) | .prBodyNotes | join("\n\n")' "$REPO_ROOT/renovate.json" | sed 's|{{#if packageFileDir}}{{packageFileDir}}{{else}}(repository root){{/if}}|arr/lidarr|g')
renovate_notes_body "$WORK/renovate-notes-no-go-work.md" "$renovate_notes_without_go_work"
# shellcheck disable=SC2016
expect_status 'Renovate notes missing go.work rejected' 1 'checklist item missing: `go.work` updated if new module added' bash "$CHECK" "$WORK/renovate-notes-no-go-work.md"

# Why: build release-please bodies from one header file so each case changes one part of the generated shape.
release_body() {
  local output=$1 header=$2 extra=${3:-}
  {
    cat "$header"
    if [[ -n $extra ]]; then printf '%s\n' "$extra"; fi
    printf '%s\n' \
      '---' \
      '' \
      '<details><summary>arr: 2.7.0</summary>' \
      '' \
      '## 2.7.0 (2026-12-05)' \
      '' \
      '### Features' \
      '' \
      '* **arr:** add a shared manual import candidates query' \
      '</details>' \
      '' \
      '---' \
      'This PR was generated with Release Please.'
  } > "$output"
}
RELEASE_HEADER="$WORK/release-header.md"
jq -r '."pull-request-header"' "$REPO_ROOT/release-please-config.json" > "$RELEASE_HEADER"
# Why: the generated release body carries the configured header verbatim and passes without the template rules.
release_body "$WORK/release.md" "$RELEASE_HEADER"
expect_pass 'release-please body accepted' bash "$CHECK" "$WORK/release.md"
printf '%s\n' .release-please-manifest.json > "$CHANGED"
expect_pass 'release-please body exempt from scope' bash "$CHECK" --changed-files "$CHANGED" "$WORK/release.md"
# Why: a pasted header with a wrong change type is no generated body, so the template rules apply.
sed 's/^Release: version bumps and changelogs only\.$/Bug fix (non-breaking change that fixes an issue)/' "$RELEASE_HEADER" > "$WORK/release-header-wrong-type.md"
release_body "$WORK/release-wrong-type.md" "$WORK/release-header-wrong-type.md"
expect_status 'release header with a wrong type rejected' 1 'no module ticked' bash "$CHECK" "$WORK/release-wrong-type.md"
# Why: one changed word in the header ends the exemption.
sed 's/Release pull request opened by release-please\./Release pull request opened by hand./' "$RELEASE_HEADER" > "$WORK/release-header-by-hand.md"
release_body "$WORK/release-by-hand.md" "$WORK/release-header-by-hand.md"
expect_status 'release header opened by hand rejected' 1 'no module ticked' bash "$CHECK" "$WORK/release-by-hand.md"
# Why: a line added before the separator ends the exemption.
release_body "$WORK/release-extra.md" "$RELEASE_HEADER" '- [x] Extra item'
expect_status 'release header with an extra line rejected' 1 'no module ticked' bash "$CHECK" "$WORK/release-extra.md"
# Why: without the separator line the header cannot be told apart from the notes.
grep -vx -- '---' "$WORK/release.md" > "$WORK/release-no-separator.md"
expect_status 'release body without a separator rejected' 1 'no module ticked' bash "$CHECK" "$WORK/release-no-separator.md"
# Why: a checkout without release-please-config.json has no header to match, so the template rules apply.
mkdir -p "$WORK/norelease/tools" "$WORK/norelease/.github"
cp "$CHECK" "$WORK/norelease/tools/pr-body.sh"
cp "$TEMPLATE" "$WORK/norelease/.github/pull_request_template.md"
expect_status 'release body without a config rejected' 1 'no module ticked' bash "$WORK/norelease/tools/pr-body.sh" "$WORK/release.md"
# Why: the forge may deliver the body with CRLF line endings.
sed 's/$/\r/' "$WORK/release.md" > "$WORK/release-crlf.md"
expect_pass 'release-please body with CRLF accepted' bash "$CHECK" "$WORK/release-crlf.md"
# Why: blank lines between the header and the separator carry no header text.
{ cat "$RELEASE_HEADER"; printf '\n'; } > "$WORK/release-header-blank.md"
release_body "$WORK/release-blank.md" "$WORK/release-header-blank.md"
expect_pass 'release body with a blank line before the separator accepted' bash "$CHECK" "$WORK/release-blank.md"
# Why: a present config the checker cannot read must fail closed, not fall through to the template rules.
mkdir -p "$WORK/nojq"
ln -s "$(command -v tr)" "$WORK/nojq/tr"
ln -s "$(command -v dirname)" "$WORK/nojq/dirname"
expect_status 'release config without jq refused' 2 'pr-body: needs jq' env PATH="$WORK/nojq" "$BASH" "$CHECK" "$WORK/release.md"
# Why: the header read stops at 500 lines, the same cap as the template.
header_checkout() {
  local dir=$1 lines=$2
  mkdir -p "$dir/tools" "$dir/.github"
  cp "$CHECK" "$dir/tools/pr-body.sh"
  cp "$TEMPLATE" "$dir/.github/pull_request_template.md"
  jq -n --arg header "$(seq "$lines")" '{"pull-request-header": $header}' > "$dir/release-please-config.json"
  { seq "$lines"; printf '%s\n' '---' 'notes'; } > "$dir/body.md"
}
header_checkout "$WORK/header500" 500
expect_pass 'release header at 500 lines accepted' bash "$WORK/header500/tools/pr-body.sh" "$WORK/header500/body.md"
header_checkout "$WORK/header501" 501
expect_status 'release header over 500 lines refused' 2 'pr-body: cannot read' bash "$WORK/header501/tools/pr-body.sh" "$WORK/header501/body.md"

# Why: fenced code does not render, so headings inside a fence cannot fill a section.
{ sed '/^## Checklist$/,$d' "$BODY"; printf '```text\n'; sed -n '/^## Checklist$/,$p' "$BODY"; printf '```\n'; } > "$WORK/fenced-checklist.md"
expect_status 'checklist inside a backtick fence rejected' 1 'missing heading ## Checklist' bash "$CHECK" "$WORK/fenced-checklist.md"
{ sed '/^## Checklist$/,$d' "$BODY"; printf '~~~~\n'; sed -n '/^## Checklist$/,$p' "$BODY"; printf '~~~~\n'; } > "$WORK/tilde-checklist.md"
expect_status 'checklist inside a tilde fence rejected' 1 'missing heading ## Checklist' bash "$CHECK" "$WORK/tilde-checklist.md"
# Why: a fence left open hides every later line, so the check fails closed.
sed 's/^Adds a client method\.$/Adds a client method.\n```go/' "$BODY" > "$WORK/open-fence.md"
expect_status 'unclosed fence rejected' 1 'missing heading ## Module(s) Affected' bash "$CHECK" "$WORK/open-fence.md"
# Why: a shorter or different closing marker does not end the fence, so the rest stays hidden.
# shellcheck disable=SC2016
sed 's/^Adds a client method\.$/Adds a client method.\n````\n```/' "$BODY" > "$WORK/short-close.md"
expect_status 'shorter closing fence rejected' 1 'missing heading ## Module(s) Affected' bash "$CHECK" "$WORK/short-close.md"
# shellcheck disable=SC2016
sed 's/^Adds a client method\.$/Adds a client method.\n```\n~~~/' "$BODY" > "$WORK/other-close.md"
expect_status 'closing fence of the other character rejected' 1 'missing heading ## Module(s) Affected' bash "$CHECK" "$WORK/other-close.md"
# Why: a fenced example inside the description still leaves the visible sections in force.
# shellcheck disable=SC2016
sed 's/^Adds a client method\.$/Adds a client method.\n```text\n## Checklist\n```/' "$BODY" > "$WORK/fenced-example.md"
expect_pass 'fenced example in the description accepted' bash "$CHECK" "$WORK/fenced-example.md"
# Why: three backticks with a backtick later on the line open an inline code span, not a fence.
# shellcheck disable=SC2016
sed 's/^Adds a client method\.$/```make lint-all``` adds a client method./' "$BODY" > "$WORK/inline-code.md"
expect_pass 'inline code span with three backticks accepted' bash "$CHECK" "$WORK/inline-code.md"
# Why: HTML comments do not render, so comment text cannot fill the description or tick a box.
sed 's/^Adds a client method\.$/<!-- Adds a client method. -->/' "$BODY" > "$WORK/comment-description.md"
expect_status 'description inside a comment rejected' 1 'Description is empty' bash "$CHECK" "$WORK/comment-description.md"
# shellcheck disable=SC2016
sed 's/^- \[x\] `arr\/\.\.\.`$/<!--\n- [x] `arr\/...`\n-->/' "$BODY" > "$WORK/comment-module.md"
expect_status 'module ticked inside a multi-line comment rejected' 1 'no module ticked' bash "$CHECK" "$WORK/comment-module.md"
sed 's/^Adds a client method\.$/Adds <!-- a hidden note --> a client method. <!-- second -->/' "$BODY" > "$WORK/inline-comment.md"
expect_pass 'visible text around inline comments accepted' bash "$CHECK" "$WORK/inline-comment.md"
# Why: a comment left open hides every later line, so the check fails closed.
sed 's/^Adds a client method\.$/Adds a client method. <!-- open/' "$BODY" > "$WORK/open-comment.md"
expect_status 'unclosed comment rejected' 1 'missing heading ## Module(s) Affected' bash "$CHECK" "$WORK/open-comment.md"
# Why: a fence info string is code-block metadata, so a comment opener there must not hide the lines after the fence.
# shellcheck disable=SC2016
sed 's/^Adds a client method\.$/Adds a client method.\n```text <!--\nexample\n```/' "$BODY" > "$WORK/fence-info-comment.md"
expect_pass 'comment opener in a backtick fence info string accepted' bash "$CHECK" "$WORK/fence-info-comment.md"
sed 's/^Adds a client method\.$/Adds a client method.\n~~~text <!--\nexample\n~~~/' "$BODY" > "$WORK/tilde-info-comment.md"
expect_pass 'comment opener in a tilde fence info string accepted' bash "$CHECK" "$WORK/tilde-info-comment.md"

# Why: a ticked entry must be a whole template label, optionally followed by punctuation or a note.
sed 's/- \[x\] Bug fix$/- [x] Bug fixer/' "$BODY" > "$WORK/bug-fixer.md"
expect_status 'change type with a longer word rejected' 1 'no template change type ticked' bash "$CHECK" "$WORK/bug-fixer.md"
# shellcheck disable=SC2016
sed 's/^- \[x\] Lint passes (`make lint-all`)$/- [x] Lint passes (`make lint-all`)ed/' "$BODY" > "$WORK/lint-suffix.md"
# shellcheck disable=SC2016
expect_status 'checklist item with trailing letters rejected' 1 'checklist item missing: Lint passes (`make lint-all`)' bash "$CHECK" "$WORK/lint-suffix.md"
sed 's/- \[x\] Bug fix$/- [x] Bug fix: closes a race in the queue client/' "$BODY" > "$WORK/bug-fix-note.md"
expect_pass 'change type with a note after punctuation accepted' bash "$CHECK" "$WORK/bug-fix-note.md"

# Why: an environment string over 128 KiB stops the step before the checker runs, and the event file keeps the text of an older edit.
workflow="$REPO_ROOT/.github/workflows/pr-body.yml"
if grep -qE 'github\.event\.pull_request\.(body|title)|GITHUB_EVENT_PATH' "$workflow"; then
  echo 'FAIL workflow reads the event text; read the current text with tools/pr-text.sh' >&2
  exit 1
fi
# shellcheck disable=SC2016
expect_pass 'workflow reads the current title and body into files' grep -Fxq '          bash tools/pr-text.sh "$GITHUB_REPOSITORY" "$GITHUB_REF" "$RUNNER_TEMP/pr-title.txt" "$RUNNER_TEMP/pr-body.md"' "$workflow"
# shellcheck disable=SC2016
expect_pass 'workflow checks the title' grep -Fxq '          if ! bash tools/release-manifest.sh title "$title" "$RUNNER_TEMP/pr-body.md" "$RUNNER_TEMP/pr-changed.txt" 2>"$error_file"; then' "$workflow"
# Why: a merge group is a new combination of changes, so a step skipped there would leave that combination unchecked.
if grep -qE '^ *(- )?(if|continue-on-error):' "$workflow"; then
  echo 'FAIL workflow has a step that can be skipped or ignored' >&2
  exit 1
fi
echo 'ok   every workflow step runs on pull requests and merge groups'

# Why: disabling rename detection lists both paths, and NUL records preserve filenames without quoting or splitting.
# shellcheck disable=SC2016
expect_pass 'workflow preserves rename sources and unquoted NUL paths' grep -Fxq '          git -c core.quotepath=off diff -z --no-renames --name-only HEAD^1 HEAD > "$RUNNER_TEMP/pr-changed.txt"' "$workflow"

echo 'pr-body_test: all cases pass'
