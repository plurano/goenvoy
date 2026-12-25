#!/usr/bin/env bash
# CodeQL check for a credential in a request URL that reaches an error (query in tools/codeql/src).
#   usage: tools/codeql.sh test         compare the fixtures with their `$ Alert` marks
#          tools/codeql.sh learn        the same, and rewrite the .expected files
#          tools/codeql.sh scan SARIF   scan the tracked non-test Go files of every module; a result fails the run
# CODEQL names the CLI, by default codeql on PATH. Without it or timeout(1) the run is skipped by name;
# CODEQL_REQUIRED=1 makes that a failure.
set -euo pipefail

usage() { sed -n 's/^#   usage: /usage: /p; s/^#  \{8,\}/       /p' "$0" >&2; exit 2; }

mode="${1:-}"
case "$mode:$#" in
  test:1 | learn:1) ;;
  scan:2) case "$2" in /*) sarif="$2" ;; *) sarif="$PWD/$2" ;; esac ;;
  *) usage ;;
esac

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
codeql="${CODEQL:-codeql}"
for tool in "$codeql" timeout; do
  command -v "$tool" >/dev/null && continue
  if [ "${CODEQL_REQUIRED:-0}" = 1 ]; then
    echo "codeql.sh: $tool not found" >&2
    exit 1
  fi
  echo "codeql.sh: $mode skipped, $tool not found; the CI workflow security-scan.yml runs it" >&2
  exit 0
done
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
# Why: the database names files by their real path, and TMPDIR is a symlink on macOS.
work="$(cd "$work" && pwd -P)"
limits=(--threads=4 --ram=8000)
export GOWORK=off

# Why: the test extractor needs a go.mod, and one in the tree would count as a released module.
cp -R "$root/tools/codeql" "$work/pack"
cd "$work/pack"
timeout 300 "$codeql" pack ci src >&2

if [ "$mode" = scan ]; then
  mkdir "$work/tree"
  # Why: only tracked files, so a private folder adds no result; the fixtures hold planted leaks.
  git -C "$root" ls-files -z -- ':!tools/codeql/test' | tar -C "$root" --null -T - -cf - | tar -C "$work/tree" -xf -
  # Why: CodeQL reads a module whose imports do not resolve without types, and then finds no leak there.
  (cd "$work/tree" && find . -name go.mod | while IFS= read -r mod; do
    (cd "${mod%/*}" && timeout 300 go build -o /dev/null ./... >&2)
    find "${mod%/*}" -name '*.go' ! -name '*_test.go'
  done) | sed 's|^\./||' | sort -u >"$work/want"
  timeout 900 "$codeql" database create "$work/db" --language=go \
    --source-root="$work/tree" "${limits[@]}" >&2
  # Why: a file that was not extracted has no results, and the scan would pass without reading it.
  unzip -Z1 "$work/db/src.zip" | sed "s|^${work#/}/tree/||" | sort >"$work/got"
  missing="$(comm -23 "$work/want" "$work/got")"
  if [ ! -s "$work/want" ] || [ -n "$missing" ]; then
    printf 'codeql.sh: CodeQL did not read:\n%s\n' "${missing:-any Go file}" >&2
    exit 1
  fi
  timeout 600 "$codeql" database analyze "$work/db" src "${limits[@]}" \
    --format=sarif-latest --sarif-category=codeql --output="$sarif" >&2
  bash "$root/tools/semgrep-filter.sh" "$sarif"
  echo "codeql: no finding"
  exit 0
fi

timeout 300 "$codeql" pack ci --additional-packs=. test >&2
for dir in test/*/; do
  # Why: without a query reference CodeQL runs no test there, and still passes.
  ls "$dir"*.qlref >/dev/null
  # Why: CodeQL also extracts a fixture that does not compile, and then misses cases.
  (cd "$dir" && go mod init fixture 2>/dev/null && go vet ./...)
done
[ "$mode" = test ] || limits+=(--learn)
# Why: fixtures that panic are test files, and the extractor skips those by default.
export CODEQL_EXTRACTOR_GO_OPTION_EXTRACT_TESTS=true
rc=0
timeout 600 "$codeql" test run --additional-packs=. "${limits[@]}" test || rc=$?
[ "$mode" = test ] || for file in test/*/*.expected; do cp -- "$file" "$root/tools/codeql/$file"; done
# Why: --learn accepts a mark without a result and a query that does not compile, and the next test would then pass.
if grep -rnE -A20 '^(testFailures|ERROR:)' --include='*.expected' --include='*.actual' test >&2; then
  echo "codeql.sh: the query does not compile, or results and marks differ" >&2
  exit 1
fi
exit "$rc"
