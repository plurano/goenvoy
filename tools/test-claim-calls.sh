#!/usr/bin/env bash
# Why: a test comment should name a call made by Go code in its function.
set -euo pipefail

if (( $# > 1 )) || [[ -z "${1-.}" ]]; then
  printf 'usage: %s [repository-root]\n' "$0" >&2
  exit 2
fi

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)" || exit 2
ROOT="$(git -C "${1-.}" rev-parse --show-toplevel)" || exit 2

# Why: TESTCLAIMCALLS_BIN lets the fixture script build the checker once instead of once per fixture.
BIN="${TESTCLAIMCALLS_BIN-}"
if [[ -z "$BIN" ]]; then
  BUILD="$(mktemp -d)" || exit 2
  trap 'rm -rf "$BUILD"' EXIT
  BIN="$BUILD/testclaimcalls"
  (cd "$HERE/go" && go build -o "$BIN" ./testclaimcalls) || exit 2
fi

# Why: testclaimcalls exits 3 when it printed findings; this script keeps its 0 pass, 1 finding, 2 error contract.
if git -C "$ROOT" ls-files -z --deduplicate -- '*_test.go' | "$BIN" -root "$ROOT"; then
  exit 0
else
  status=("${PIPESTATUS[@]}")
fi
if (( status[0] != 0 )); then exit 2; fi
if (( status[1] == 3 )); then exit 1; fi
exit 2
