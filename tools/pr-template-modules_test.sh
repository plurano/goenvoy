#!/usr/bin/env bash
# Planted cases for the PR template module boxes against the module tree.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=tools/testlib.sh disable=SC1091
. "$HERE/testlib.sh"

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

FIXTURE="$WORK/fixture"
mkdir -p "$FIXTURE/a/x" "$FIXTURE/b" "$FIXTURE/tools/flaresolverr"
printf 'module example/ax\n\ngo 1.22\n' >"$FIXTURE/a/x/go.mod"
printf 'module example/b\n\ngo 1.22\n' >"$FIXTURE/b/go.mod"
printf 'module example/flaresolverr\n\ngo 1.22\n' >"$FIXTURE/tools/flaresolverr/go.mod"
cp "$HERE/module-dirs.sh" "$FIXTURE/tools/module-dirs.sh"

# write_template FILE NAME...: writes a template whose module section holds one box per NAME.
write_template() {
  local file="$1" name
  shift
  {
    printf '# Pull Request\n\n## Module(s) Affected\n\n'
    for name in "$@"; do
      printf -- "- [ ] \`%s/...\`\n" "$name"
    done
    printf '\n## Type of Change\n\n- [ ] Bug fix\n'
  } >"$file"
}

# check_fixture TEMPLATE: runs the checker on TEMPLATE from the fixture root.
check_fixture() {
  # Why: the checker reads modules from its working directory, so every case runs inside the fixture.
  (cd "$FIXTURE" && bash "$HERE/pr-template-modules.sh" "$1")
}

write_template "$WORK/match.md" a b tools
expect_output 'boxes a, b, tools match' '' check_fixture "$WORK/match.md"

write_template "$WORK/extra.md" a b tools stash
expect_status 'extra box stash' 1 'box stash/... names no top-level module directory' check_fixture "$WORK/extra.md"

write_template "$WORK/nested.md" a b tools a/x
expect_status 'nested box a/x' 1 'box a/x/... names no top-level module directory' check_fixture "$WORK/nested.md"

write_template "$WORK/dup.md" a b tools tools
expect_status 'duplicate box tools' 1 'box tools/... is listed more than once' check_fixture "$WORK/dup.md"

write_template "$WORK/large.md" a b tools
# Why: 2 MB outgrows the 64 KiB pipe buffer, so an early-exit grep behind a pipe would fail this case.
head -c 2000000 /dev/zero | tr '\0' x | fold -w 100 >>"$WORK/large.md"
expect_output 'section found in a 2 MB template' '' check_fixture "$WORK/large.md"

write_template "$WORK/nobox.md" a b
expect_status 'box tools missing' 1 'top-level module directory tools has no box' check_fixture "$WORK/nobox.md"

printf "# Pull Request\n\n## Description\n\n- [ ] \`a/...\`\n" >"$WORK/nosection.md"
expect_status 'template without the section' 1 'has no section' check_fixture "$WORK/nosection.md"

expect_status 'template missing' 1 'not found' check_fixture "$WORK/absent.md"

write_template "$WORK/outside.md" a b
printf -- "- [ ] \`tools/...\`\n" >>"$WORK/outside.md"
expect_status 'box outside the section does not count' 1 'top-level module directory tools has no box' check_fixture "$WORK/outside.md"

printf "# Pull Request\n\n## Module(s) Affected\n\n- [ ] \`a/...\`\n- [ ] \`b/...\`\n- [ ] \`tools/...\`\n\n# Other\n\n- [ ] \`stash/...\`\n" >"$WORK/level1.md"
expect_output 'box after a level-one heading does not count' '' check_fixture "$WORK/level1.md"

# Why: a level-three subheading stays inside the section, so a box below it still counts.
printf "# Pull Request\n\n## Module(s) Affected\n\n- [ ] \`a/...\`\n- [ ] \`b/...\`\n\n### More modules\n\n- [ ] \`tools/...\`\n" >"$WORK/level3.md"
expect_output 'box under a level-three subheading counts' '' check_fixture "$WORK/level3.md"

printf "# Pull Request\n\n## Module(s) Affected\n\n- [ ] \`a/...\`\n- [ ] \`b/...\`\n- [ ] \`tools/...\`\n- [x] \`stash/...\`\n" >"$WORK/ticked-extra.md"
expect_status 'ticked extra box stash' 1 'box stash/... names no top-level module directory' check_fixture "$WORK/ticked-extra.md"

printf "# Pull Request\n\n## Module(s) Affected\n\n- [ ] \`a/...\`\n- [ ] \`b/...\`\n- [X] \`tools/...\`\n" >"$WORK/ticked-valid.md"
expect_output 'ticked box tools counts' '' check_fixture "$WORK/ticked-valid.md"

# check_repository: runs the checker on the real template against the real tree.
check_repository() {
  (cd "$HERE/.." && bash tools/pr-template-modules.sh)
}
expect_output 'real template matches real tree' '' check_repository

echo "pr-template-modules_test: all planted cases pass"
