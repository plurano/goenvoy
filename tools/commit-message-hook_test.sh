#!/usr/bin/env bash
# Planted cases for the commit-msg hook: the run line of lefthook.yml judges a message file.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/.." && pwd)"
WORK="$(mktemp -d "${TMPDIR:-/tmp}/message hook.XXXXXX")"
trap 'rm -rf "$WORK"' EXIT
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1

# Why: read the script the hook runs, so the test cannot drift from lefthook.yml.
BLOCK="$(awk '
  /^[^ #]/ { stage = ($0 ~ /^commit-msg:/); cmd = 0; next }
  stage && /^    [^ ]/ { cmd = ($0 ~ /^    message-policy:/); next }
  stage && (cmd || /^  [^ ]/) { print }
' "$ROOT/lefthook.yml")"
RUN="$(printf '%s\n' "$BLOCK" | awk '
  /^      run: \|$/ { body = 1; next }
  body && !/^        / { exit }
  body { sub(/^        /, ""); print }
')"
[ -n "$RUN" ] || { echo "FAIL: commit-msg / message-policy run script missing in lefthook.yml" >&2; exit 1; }
case "$RUN" in *'{1}'*) ;; *) echo "FAIL: run script has no {1}: $RUN" >&2; exit 1 ;; esac
# Why: any of these keys, on the stage or on the command, can turn the check off.
if printf '%s\n' "$BLOCK" | grep -E '^ +(skip|only|glob|exclude|files|tags|exclude_tags):' >&2; then
  echo "FAIL: commit-msg / message-policy has a key that can skip it" >&2; exit 1
fi
echo "ok   hook run script found, nothing skips it"

# quoted prints a path as lefthook 2.3.3 and later insert it: shell-quoted.
quoted() { printf "'%s'" "$(printf '%s' "$1" | sed "s/'/'\"'\"'/g")"; }
# run_hook runs the hook script in a directory; its second argument replaces {1}.
run_hook() { (cd "$1" && sh -c "${RUN//\{1\}/"$2"}" 2>&1); }

# Why: a stub engine shows the path that arrives, so these cases also run where no engine is installed.
STUB="$WORK/stub"
mkdir -p "$STUB/tools" "$STUB/.config/lefthook"
cp "$ROOT/tools/commit-message-hook.sh" "$STUB/tools/"
# shellcheck disable=SC2016 # Why: the stub expands its own arguments.
printf '%s\n' 'printf "%s|" "$@"' >"$STUB/.config/lefthook/engine.sh"
# shellcheck disable=SC2016 # Why: the names hold shell syntax as plain text.
for name in 'plain' 'a b' 'a$HOME' 'a`true`b' 'a"b' "a'b" 'a\b'; do
  mkdir "$WORK/$name"
  file="$WORK/$name/MSG"
  : >"$file"
  for form in "$file" "$(quoted "$file")"; do
    out="$(run_hook "$STUB" "$form")" || { echo "FAIL path $form: $out" >&2; exit 1; }
    [ "$out" = "forge|check-message|-repo|.|$file|" ] || { echo "FAIL path $form: engine got $out" >&2; exit 1; }
  done
done
echo "ok   path: 7 names arrive unchanged, raw and shell-quoted"
if out="$(run_hook "$STUB" "$WORK/absent")"; then echo "FAIL absent: expected non-zero exit: $out" >&2; exit 1; fi
echo "ok   absent: non-zero for a missing message file"

# Why: the policy exempts one unbreakable word, so the line is words, 72 columns in all.
line72="$(printf 'abcdefg %.0s' $(seq 1 8))abcdefgh"
# write_message writes a signed message with the given body line to a file.
write_message() { # $1 file, $2 body line
  printf 'feat: add example\n\nShort first line.\n%s\n\nSigned-off-by: Example Person <person@example.com>\n' "$2" >"$1"
}
write_message "$WORK/good.txt" "$line72"
write_message "$WORK/wide.txt" "${line72}x"

# Why: engine.sh installs a missing engine from the network; this stub refuses instead and leaves a mark.
mkdir "$WORK/bin"
printf '#!/bin/sh\n: >"%s"\nexit 1\n' "$WORK/install-asked" >"$WORK/bin/go"
chmod +x "$WORK/bin/go"
export PATH="$WORK/bin:$PATH"
if ! out="$(cd "$ROOT" && sh .config/lefthook/engine.sh --print-path 2>&1)"; then
  [ -e "$WORK/install-asked" ] || { echo "FAIL: engine.sh finds no engine: $out" >&2; exit 1; }
  echo 'skip good, wide: the pinned engine is not in the hook cache, as on CI runners; the cases above still ran'
  exit 0
fi

if out="$(run_hook "$ROOT" "$WORK/good.txt")"; then echo "ok   good: exit 0"; else
  echo "FAIL good: expected exit 0: $out" >&2; exit 1
fi
if out="$(run_hook "$ROOT" "$WORK/wide.txt")"; then
  echo "FAIL wide: expected non-zero exit: $out" >&2; exit 1
fi
case "$out" in *"73 columns"*) echo "ok   wide: non-zero, names 73 columns" ;; *)
  echo "FAIL wide: output does not name 73 columns: $out" >&2; exit 1 ;; esac
