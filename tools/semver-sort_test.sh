#!/usr/bin/env bash
# Why: planted cases for SemVer ordering and invalid-input refusal.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=tools/testlib.sh disable=SC1091
. "$HERE/testlib.sh"

# sort_versions INPUT: sort the supplied version lines through the shared script.
sort_versions() {
  printf '%s' "$1" | bash "$HERE/semver-sort.sh"
}

expect_output "SemVer clause 11 chain" \
  $'1.0.0-alpha\n1.0.0-alpha.1\n1.0.0-alpha.beta\n1.0.0-beta\n1.0.0-beta.2\n1.0.0-beta.11\n1.0.0-rc.1\n1.0.0' \
  sort_versions $'1.0.0-beta.11\n1.0.0-alpha.beta\n1.0.0\n1.0.0-alpha\n1.0.0-rc.1\n1.0.0-beta.2\n1.0.0-alpha.1\n1.0.0-beta\n'
expect_output "numeric core outranks prerelease state" $'2.9.0\n2.10.0-rc.1' \
  sort_versions $'2.10.0-rc.1\n2.9.0\n'
expect_output "numeric prerelease identifiers" $'1.0.0-rc.2\n1.0.0-rc.10' \
  sort_versions $'1.0.0-rc.10\n1.0.0-rc.2\n'
expect_output "only the first hyphen separates prerelease" $'1.0.0-a\n1.0.0-a-b\n1.0.0-a-b.1\n1.0.0-a-c' \
  sort_versions $'1.0.0-a-c\n1.0.0-a-b.1\n1.0.0-a-b\n1.0.0-a\n'
expect_output "ASCII prerelease ordering" $'1.0.0-9\n1.0.0-A\n1.0.0-a' \
  sort_versions $'1.0.0-a\n1.0.0-9\n1.0.0-A\n'
expect_output "leading v preserved" $'v1.0.0-alpha\n1.0.0\nv2.0.0' \
  sort_versions $'v2.0.0\n1.0.0\nv1.0.0-alpha\n'
expect_output "build metadata does not change precedence" $'1.0.0-alpha+z\n1.0.0+z\n1.0.0+a' \
  sort_versions $'1.0.0+z\n1.0.0-alpha+z\n1.0.0+a\n'
expect_output "empty input" "" sort_versions ""
expect_status "invalid line refuses all output" 1 'not-a-version' \
  sort_versions $'1.0.0\nnot-a-version\n2.0.0\n'
expect_status "leading core zero refused" 1 '01.0.0' sort_versions '01.0.0'
expect_status "leading numeric prerelease zero refused" 1 '1.0.0-01' sort_versions '1.0.0-01'
expect_status "empty prerelease identifier refused" 1 '1.0.0-a..b' sort_versions '1.0.0-a..b'
expect_status "empty build identifier refused" 1 '1.0.0+' sort_versions '1.0.0+'
expect_status "blank line refused" 1 'invalid version' sort_versions $'1.0.0\n\n'
