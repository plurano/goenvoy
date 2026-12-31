#!/bin/sh
# Judges the commit message file whose path arrives on standard input.
# Why: lefthook inserts {1} raw or shell-quoted, depending on its version; the here-document in lefthook.yml expands neither.
set -eu

path="$(cat)"
if [ ! -f "$path" ]; then
  # Why: newer lefthook writes a path with special characters as 'a'"'"'b'.
  path="$(printf '%s\n' "$path" | sed -e "s/^'//" -e "s/'\$//" -e "s/'\"'\"'/'/g")"
fi
[ -f "$path" ] || { echo "commit-message-hook: no message file at $path" >&2; exit 1; }
exec sh .config/lefthook/engine.sh forge check-message -repo . "$path"
