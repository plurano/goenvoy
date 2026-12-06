#!/usr/bin/env bash
# Check that the Go lines changed since BASE wrap every error they return from another package.
# Usage: tools/wrapcheck-new.sh [BASE]   (BASE defaults to origin/main)
# Two checks run: wrapcheck without the goenvoy package exemption of .golangci.yml, on every module
# with a changed Go file, tools/go included, and tools/go/genericwrap for calls with explicit type
# arguments (arr.GetOne[T]), which wrapcheck skips.
# Only added or changed lines count, so a change that only deletes lines (such as a removed guard) is not seen.
set -euo pipefail

readonly MAX_MODULES=400
# Why: module-dirs.sh takes at most 4096 paths.
readonly MAX_PATHS=4096
# Why: git quotes a name holding a control character, a double quote or a backslash even with core.quotePath=false, and golangci-lint does not unquote it, so it drops that file's issues.
readonly QUOTED_NAME='[[:cntrl:]"\\]'

# module_patch MOD BASE UNTRACKED: prints the diff of the Go files of MOD since BASE, untracked files included, with names relative to MOD; UNTRACKED is a scratch file.
# Why: golangci-lint --new-from-rev matches issues against the names git quotes (a non-ASCII byte) and drops them; core.quotePath=false keeps such a name verbatim. The changed-file loop refuses the names git still quotes. The fixed prefixes and options keep the patch format independent of the user's diff configuration.
module_patch() {
  local mod="$1" base="$2" untracked="$3" path rc count=0
  local -a diff=(-c core.quotePath=false diff --no-color --no-ext-diff --no-textconv --src-prefix=a/ --dst-prefix=b/)
  git -C "$mod" "${diff[@]}" --relative "$base" -- '*.go' || return 2
  git -C "$mod" ls-files -z --others --exclude-standard -- '*.go' >"$untracked" || return 2
  while IFS= read -r -d '' path; do
    count=$((count + 1))
    if [ "$count" -gt "$MAX_PATHS" ]; then
      echo "wrapcheck-new: too many untracked Go files in $mod (max $MAX_PATHS)" >&2
      return 2
    fi
    rc=0
    git -C "$mod" "${diff[@]}" --no-index -- /dev/null "$path" || rc=$?
    # Why: diff --no-index exits 1 when the files differ; only a status above 1 is an error.
    if [ "$rc" -gt 1 ]; then
      return 2
    fi
  done <"$untracked"
}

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
    printf 'wrapcheck-new: %q holds a control character, a double quote or a backslash, which git quotes and golangci-lint cannot match; rename it\n' "$path" >&2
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
failed=0
for mod in "${modules[@]}"; do
  echo "==> wrapcheck $mod"
  if ! module_patch "$mod" "$merge_base" "$tmp/untracked" >"$tmp/patch"; then
    echo "wrapcheck-new: cannot list the changes of $mod since $base" >&2
    exit 2
  fi
  if ! (cd "$mod" && golangci-lint run --config="$root/.golangci-wrapcheck.yml" --new-from-patch="$tmp/patch" ./...); then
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
