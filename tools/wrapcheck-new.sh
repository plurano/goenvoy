#!/usr/bin/env bash
# Check that the Go lines changed since BASE wrap every error they return from another package.
# Usage: tools/wrapcheck-new.sh [BASE]   (BASE defaults to origin/main)
# wrapcheck runs without the goenvoy package exemption of .golangci.yml on every module with a
# changed Go file, tools/go included, and tools/go/genericwrap filters each module's JSON report to
# issues whose return, assignment, copy, guard or deferred function changed and adds its own generic-call findings.
# Only added or changed lines count, so a change that only deletes lines (such as a removed guard) is not seen.
set -euo pipefail

readonly MAX_MODULES=400
# Why: module-dirs.sh takes at most 4096 paths.
readonly MAX_PATHS=4096
# Why: git quotes a name holding a control character, a double quote or a backslash in diff headers, so this check refuses such names.
readonly QUOTED_NAME='[[:cntrl:]"\\]'

root=$(git rev-parse --show-toplevel)
cd "$root"
base="${1:-origin/main}"
case "$base" in -*) printf 'wrapcheck-new: base %q: want a revision, not an option\n' "$base" >&2; exit 2 ;; esac
if ! merge_base=$(git merge-base "$base" HEAD); then
  echo "wrapcheck-new: no merge base between $base and HEAD" >&2
  exit 2
fi

# Why: -z keeps a name git quotes (a non-ASCII byte, a tab) verbatim; untracked files count as changed, so a new file is checked before its first commit.
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
list="$tmp/list"
git diff -z --name-only --diff-filter=d "$merge_base" -- '*.go' >"$list"
git ls-files -z --others --exclude-standard -- '*.go' >>"$list"
changed=()
tooling=0
while IFS= read -r -d '' path; do
  if [ "${#changed[@]}" -ge "$MAX_PATHS" ]; then
    echo "wrapcheck-new: too many changed Go files (max $MAX_PATHS)" >&2
    exit 2
  fi
  if [[ "$path" =~ $QUOTED_NAME ]]; then
    printf 'wrapcheck-new: %q holds a control character, a double quote or a backslash, which git quotes in diff headers; this check refuses such names, rename it\n' "$path" >&2
    exit 2
  fi
  if [[ "$path" == tools/go/* ]]; then
    tooling=1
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
# Why: module-dirs.sh leaves out tools/go, the repository's tooling module, whose errors wrapcheck covers too.
if [ "$tooling" -eq 1 ]; then
  modules+=(tools/go)
fi
if ! go -C "$root/tools/go" build -o "$tmp/genericwrap" ./genericwrap; then
  echo "wrapcheck-new: cannot build tools/go/genericwrap" >&2
  exit 2
fi
args=(-C "$root" -base "$merge_base")
for ((i = 0; i < ${#modules[@]}; i++)); do
  mod="${modules[$i]}"
  echo "==> wrapcheck $mod"
  if ! (cd "$mod" && golangci-lint run --config="$root/.golangci-wrapcheck.yml" \
    --output.json.path="$tmp/wrapcheck-$i.json" --path-mode=abs --issues-exit-code=0 \
    --max-issues-per-linter=0 --max-same-issues=0 ./...); then
    echo "wrapcheck-new: golangci-lint failed in $mod" >&2
    exit 2
  fi
  args+=(-wrapcheck "$tmp/wrapcheck-$i.json")
done
echo "==> genericwrap"
rc=0
"$tmp/genericwrap" "${args[@]}" || rc=$?
if [ "$rc" -eq 0 ]; then
  echo "wrapcheck-new: every error returned on a changed line is wrapped (${#modules[@]} module(s) linted)"
  exit 0
fi
if [ "$rc" -eq 1 ]; then
  echo "wrapcheck-new: found an error returned unwrapped on a changed line; wrap it with fmt.Errorf(\"<module>: <op>: %w\", err)" >&2
  exit 1
fi
echo "wrapcheck-new: genericwrap failed (exit $rc)" >&2
exit 2
