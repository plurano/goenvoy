#!/usr/bin/env bash
# Writes the current title and body of the pull request a workflow run checks.
#   usage: tools/pr-text.sh REPOSITORY REF TITLE_FILE BODY_FILE
#   REF:   refs/pull/N/merge of a pull request event, or the merge queue
#          branch refs/heads/gh-readonly-queue/BASE/pr-N-SHA.
#   needs: gh with a token that reads pull requests, jq, timeout
# Why: an event file keeps the text of its own moment, so a late run of an
# older edit would pass a title that is gone, and a merge group carries none.
set -euo pipefail

if [ $# -ne 4 ]; then
  echo "usage: ${0##*/} REPOSITORY REF TITLE_FILE BODY_FILE" >&2
  exit 2
fi
REPOSITORY="$1"
REF="$2"
TITLE_FILE="$3"
BODY_FILE="$4"
GH="${GH_BIN:-gh}"
ATTEMPTS=3

if [[ "$REF" =~ ^refs/pull/([1-9][0-9]*)/merge$ ]]; then
  number="${BASH_REMATCH[1]}"
elif [[ "$REF" =~ ^refs/heads/gh-readonly-queue/.+/pr-([1-9][0-9]*)-[0-9a-f]{40}$ ]]; then
  number="${BASH_REMATCH[1]}"
else
  echo "error: $REF names no pull request" >&2
  exit 1
fi

for ((attempt = 1; attempt <= ATTEMPTS; attempt++)); do
  if answer="$(timeout 30 "$GH" api "repos/$REPOSITORY/pulls/$number")" \
    && jq -e --argjson n "$number" '.number == $n and (.title | type == "string" and . != "")' <<< "$answer" > /dev/null 2>&1; then
    jq -r '.title' <<< "$answer" > "$TITLE_FILE"
    jq -r '.body // ""' <<< "$answer" > "$BODY_FILE"
    echo "read the current text of pull request $number"
    exit 0
  fi
  if ((attempt < ATTEMPTS)); then sleep "${PR_TEXT_PAUSE:-5}"; fi
done
echo "error: no text of pull request $number after $ATTEMPTS attempts" >&2
exit 1
