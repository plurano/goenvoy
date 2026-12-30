#!/usr/bin/env bash
# Planted cases for exact module tag lookup and wiring.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=tools/testlib.sh disable=SC1091
. "$HERE/testlib.sh"

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1

FIXTURE="$WORK/fixture"
mkdir -p "$FIXTURE"
git -C "$FIXTURE" init -q
printf 'fixture\n' >"$FIXTURE/file"
git -C "$FIXTURE" add file
git -C "$FIXTURE" -c user.name=fixture -c user.email=fixture@example.invalid commit -q -m initial
for tag in \
  metadata/v1.0.0 \
  metadata/v1.4.5 \
  metadata/v1.10.0 \
  metadata/video/tvmaze/v1.30.0 \
  meta/v9.0.0 \
  arr/sonarr/v2.0.0 \
  fixture/stable/v2.9.0-rc.1 \
  fixture/stable/v2.9.0 \
  fixture/rc/v2.9.0-rc.2 \
  fixture/rc/v2.9.0-rc.10 \
  fixture/higher/v2.9.0 \
  fixture/higher/v2.10.0-rc.1 \
  fixture/mixed/v2.9.0-alpha.1 \
  fixture/mixed/v2.9.0-alpha.beta \
  fixture/odd/v2 \
  fixture/odd/v1.0.0 \
  fixture/invalid/v2; do
  git -C "$FIXTURE" tag "$tag"
done

# module_tag ARGS: runs the module-tag command in the fixture repository.
module_tag() {
  (cd "$FIXTURE" && bash "$HERE/module-tag.sh" "$@")
}

# legacy_first_tag: prints the first result from the old parent-module lookup.
legacy_first_tag() {
  (cd "$FIXTURE" && git tag --list --sort=-v:refname "metadata/v*" | sed -n '1p')
}

expect_output "planted: old lookup crosses module boundary" "metadata/video/tvmaze/v1.30.0" legacy_first_tag
expect_output "latest metadata" "metadata/v1.10.0" module_tag latest metadata
expect_output "latest ./metadata/" "metadata/v1.10.0" module_tag latest ./metadata/
expect_output "latest nested module" "metadata/video/tvmaze/v1.30.0" module_tag latest metadata/video/tvmaze
expect_output "latest meta" "meta/v9.0.0" module_tag latest meta
expect_output "latest module without tag" "" module_tag latest arr/radarr
expect_output "stable wins over same-version prerelease" "fixture/stable/v2.9.0" module_tag latest fixture/stable
expect_output "numeric prerelease ordering" "fixture/rc/v2.9.0-rc.10" module_tag latest fixture/rc
expect_output "higher prerelease wins over lower stable" "fixture/higher/v2.10.0-rc.1" module_tag latest fixture/higher
expect_output "text prerelease identifier outranks numeric" "fixture/mixed/v2.9.0-alpha.beta" module_tag latest fixture/mixed
expect_output "non-version tag is ignored" "fixture/odd/v1.0.0" module_tag latest fixture/odd
expect_output "only non-version tags leave no latest" "" module_tag latest fixture/invalid

# Why: a repository suffix setting must not override the module tag order.
git -C "$FIXTURE" config --add versionsort.suffix ''
expect_output "local suffix setting cannot reorder stable tag" "fixture/stable/v2.9.0" module_tag latest fixture/stable

expect_status "usage: no arguments" 2 usage module_tag
expect_status "usage: missing module" 2 usage module_tag latest
expect_status "usage: extra argument" 2 usage module_tag latest a b
expect_status "usage: unknown subcommand" 2 usage module_tag newest metadata
expect_status "usage: current directory" 2 usage module_tag latest .
expect_status "usage: absolute path" 2 usage module_tag latest /metadata
expect_status "usage: parent path" 2 usage module_tag latest ../metadata

REPO_ROOT="$HERE/.."
WIRED_FILES=(
  .github/workflows/ci.yml
  tools/release-check.sh
  tools/gen-release-please.sh
)
for file in "${WIRED_FILES[@]}"; do
  if ! grep -Eq 'tools/module-tag\.sh"?[[:space:]]+latest' "$REPO_ROOT/$file"; then
    printf 'FAIL wiring: %s does not use module-tag latest\n' "$file" >&2
    exit 1
  fi
done

CHECK_FILES=("${WIRED_FILES[@]}" .claude/skills/bump-module.md)
for file in "${CHECK_FILES[@]}"; do
  if grep -Eq 'git tag.*(--list|[[:space:]]-l([[:space:]]|$))' "$REPO_ROOT/$file"; then
    printf 'FAIL wiring: %s retains a broad git tag lookup\n' "$file" >&2
    exit 1
  fi
  if grep -Eq 'for-each-ref.*refs/tags/|refs/tags/.*for-each-ref' "$REPO_ROOT/$file"; then
    printf 'FAIL wiring: %s retains an inline for-each-ref lookup\n' "$file" >&2
    exit 1
  fi
done
if ! grep -Fq 'bash tools/module-tag.sh latest <module>' "$REPO_ROOT/.claude/skills/bump-module.md"; then
  printf 'FAIL wiring: bump-module skill does not document module-tag lookup\n' >&2
  exit 1
fi
if ! grep -Eq 'git fetch --tags.*bash tools/module-tag\.sh latest <module>' "$REPO_ROOT/.claude/skills/bump-module.md"; then
  printf 'FAIL wiring: bump-module skill does not fetch tags before its module-tag lookup\n' >&2
  exit 1
fi
echo "ok   wiring: release paths use module-tag lookup"
