#!/usr/bin/env bash
# Why: sort version lines by SemVer precedence; needs: jq.
set -euo pipefail

jq -Rrn '
  "(0|[1-9][0-9]*)" as $number
  | "(0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*)" as $identifier
  | ("^v?(?<core>" + $number + "\\." + $number + "\\." + $number + ")"
     + "(-(?<pre>" + $identifier + "(\\." + $identifier + ")*))?"
     + "(\\+[0-9A-Za-z-]+(\\.[0-9A-Za-z-]+)*)?\\z") as $version
  | try (
      [inputs | . as $line
       | (capture($version) // error("semver-sort.sh: invalid version: \($line | @json)"))
       | {line: $line, key: [
           (.core | split(".") | map(tonumber)),
           (if .pre == null then 1 else 0 end),
           ((.pre // "") | split(".")
             | map(if test("^[0-9]+$") then tonumber else . end))
         ]}]
      | sort_by(.key) | .[].line
    ) catch (. + "\n" | halt_error(1))
'
