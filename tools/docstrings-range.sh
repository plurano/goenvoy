#!/usr/bin/env bash
# Check the staged or working-tree docstring snapshot against pushed and main ranges.
set -euo pipefail

mode=index
case "${1-}" in
  "") ;;
  --worktree) mode=worktree ;;
  *)
    echo "usage: bash tools/docstrings-range.sh [--worktree]" >&2
    exit 2
    ;;
esac

cd "$(git rev-parse --show-toplevel)"

# Why: an unborn HEAD (new repository or orphan branch) has no range to judge, whatever the remote state, so it skips before the origin/HEAD check.
if ! git rev-parse -q --verify "HEAD^{commit}" >/dev/null 2>&1; then
  echo "docstrings-range: HEAD has no commit yet; no range to judge, check skipped" >&2
  exit 0
fi

if ! base_default=$(git symbolic-ref -q --short refs/remotes/origin/HEAD); then
  echo "docstrings-range: refs/remotes/origin/HEAD is not set; run: git remote set-head origin --auto" >&2
  exit 2
fi

index_file=${GIT_INDEX_FILE:-$(git rev-parse --git-path index)}
snapshot_index=$(mktemp "$(git rev-parse --git-path index).XXXXXX")
trap 'rm -f -- "$snapshot_index"' EXIT
# Why: the copy keeps the job clear of the index lock that the parallel gofmt job takes.
# Why: git reads an absent index as empty but refuses a zero-byte one, so the empty temporary file goes.
if [ -f "$index_file" ]; then
  cp -- "$index_file" "$snapshot_index"
else
  rm -f -- "$snapshot_index"
fi
if [ "$mode" = worktree ]; then
  GIT_INDEX_FILE="$snapshot_index" git add -A
fi
tree=$(GIT_INDEX_FILE="$snapshot_index" git write-tree)
head=$(git commit-tree --no-gpg-sign -p HEAD -m "docstrings-range snapshot" "$tree")

status_pushed=0
if branch=$(git symbolic-ref -q --short HEAD); then
  if tip=$(git rev-parse -q --verify "refs/remotes/origin/$branch^{commit}"); then
    if git merge-base --is-ancestor "$tip" HEAD; then
      short_tip=$(git rev-parse --short "$tip")
      echo "docstrings-range: $mode snapshot against origin/$branch $short_tip, the range the pre-push docstrings job judges" >&2
      if sh .config/lefthook/engine.sh docstrings check --base "$tip" --head "$head"; then
        :
      else
        status_pushed=$?
      fi
    fi
  fi
fi

echo "docstrings-range: $mode snapshot against $base_default, the range the pull request judges" >&2
status_main=0
if sh .config/lefthook/engine.sh docstrings check --base "$base_default" --head "$head"; then
  :
else
  status_main=$?
fi
# Why: the main-based range alone passed a change the pushed range refused, and an amended pushed commit is judged by the pre-push job against the main merge base.
if [ "$status_pushed" -ne 0 ]; then
  exit "$status_pushed"
fi
exit "$status_main"
