#!/usr/bin/env bash
# Drop nosemgrep-suppressed results and dated per-file exceptions from a Semgrep
# or CodeQL SARIF file in place, then fail when any result is left.
# A Semgrep scan that skipped code fails too.
#   usage: tools/semgrep-filter.sh SARIF [TODAY]   (TODAY defaults to the UTC date)
# An exception past its expiry no longer drops its result, so the finding fails again.
set -euo pipefail

sarif=$1
today=${2:-$(date -u +%F)}

# Why: a file without a run holds no result either, and would pass as a clean scan.
if ! jq -e '(.runs | length) > 0' "$sarif" >/dev/null; then
  echo "scan: $sarif holds no run" >&2
  exit 1
fi

# Why: Semgrep exits 1 on findings even when it could not read a file or a rule ran out of time.
incomplete=$(jq -r '.runs[] | select(.tool.driver.name // "" | test("^semgrep"; "i"))
  | .invocations[]?.toolExecutionNotifications[]? | select(.level == "warning" or .level == "error")
  | .message.text | gsub("\\s+"; " ")' "$sarif")
if [ -n "$incomplete" ]; then
  echo "scan: incomplete, some code was not checked:" >&2
  printf '%s\n' "$incomplete" >&2
  exit 1
fi

# file, full rule id, expiry (inclusive), reason. Category B: 3 days.
exceptions='[]'

jq -r --arg today "$today" --argjson ex "$exceptions" \
  '$ex[] | select(.expires < $today) | "semgrep exception expired \(.expires): \(.file) \(.rule)"' -n >&2

jq --arg today "$today" --argjson ex "$exceptions" '
  ($ex | map(select(.expires >= $today))) as $live
  | .runs[].results |= map(
      select((.suppressions // []) | length == 0)
      | (.locations[0].physicalLocation.artifactLocation.uri // "" | ltrimstr("./")) as $uri
      | .ruleId as $rule
      | select([$live[] | select(.file == $uri and .rule == $rule)] | length == 0)
    )' "$sarif" > "$sarif.tmp"
mv "$sarif.tmp" "$sarif"

left=$(jq '[.runs[].results[]] | length' "$sarif")
if [ "$left" -gt 0 ]; then
  jq -r '.runs[].results[] | "\(.locations[0].physicalLocation.artifactLocation.uri):\(.locations[0].physicalLocation.region.startLine) \(.ruleId)"' "$sarif" >&2
  echo "scan: $left unexcepted result(s)" >&2
  exit 1
fi
