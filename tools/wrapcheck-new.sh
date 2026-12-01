#!/usr/bin/env bash
# Check that the Go lines changed since BASE wrap every error they return from another package.
# Usage: tools/wrapcheck-new.sh [BASE]   (BASE defaults to origin/main)
# Two checks run: wrapcheck without the goenvoy package exemption of .golangci.yml, and
# tools/go/genericwrap for calls with explicit type arguments (arr.GetOne[T]), which wrapcheck skips.
set -euo pipefail

readonly MAX_MODULES=400
# Why: module-dirs.sh takes at most 4096 paths.
readonly MAX_PATHS=4096

root=$(git rev-parse --show-toplevel)
cd "$root"
base="${1:-origin/main}"
if ! merge_base=$(git merge-base "$base" HEAD); then
  echo "wrapcheck-new: no merge base between $base and HEAD" >&2
  exit 2
fi

# Why: -z keeps a name git quotes (a non-ASCII byte, a tab) verbatim; untracked files count as changed, so a new file is checked before its first commit.
list=$(mktemp)
trap 'rm -f -- "$list"' EXIT
git diff -z --name-only --diff-filter=d "$merge_base" -- '*.go' >"$list"
git ls-files -z --others --exclude-standard -- '*.go' >>"$list"
changed=()
while IFS= read -r -d '' path; do
  if [ "${#changed[@]}" -ge "$MAX_PATHS" ]; then
    echo "wrapcheck-new: too many changed Go files (max $MAX_PATHS)" >&2
    exit 2
  fi
  changed+=("$path")
done <"$list"
if [ "${#changed[@]}" -eq 0 ]; then
  echo "wrapcheck-new: no Go file changed since $base"
  exit 0
fi

# Why: command substitution under set -e stops on a module-dirs refusal; process substitution would hide it.
listed=$(bash tools/module-dirs.sh "${changed[@]}")
modules=()
if [ -n "$listed" ]; then
  while IFS= read -r mod; do
    if [ "${#modules[@]}" -ge "$MAX_MODULES" ]; then
      echo "wrapcheck-new: too many modules (max $MAX_MODULES)" >&2
      exit 2
    fi
    modules+=("$mod")
  done <<<"$listed"
fi
failed=0
for mod in "${modules[@]}"; do
  echo "==> wrapcheck $mod"
  if ! (cd "$mod" && golangci-lint run --config="$root/.golangci-wrapcheck.yml" --new-from-rev="$merge_base" ./...); then
    failed=$((failed + 1))
  fi
done
echo "==> genericwrap"
if ! go -C "$root/tools/go" run ./genericwrap -C "$root" -base "$merge_base"; then
  failed=$((failed + 1))
fi
if [ "$failed" -gt 0 ]; then
  echo "wrapcheck-new: $failed check(s) found an error returned unwrapped on a changed line; wrap it with fmt.Errorf(\"<module>: <op>: %w\", err)" >&2
  exit 1
fi
echo "wrapcheck-new: every error returned on a changed line is wrapped (${#modules[@]} module(s) linted)"
