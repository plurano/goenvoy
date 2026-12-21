#!/usr/bin/env bash
set -euo pipefail

if (( BASH_VERSINFO[0] < 4 || (BASH_VERSINFO[0] == 4 && BASH_VERSINFO[1] < 4) )); then
  echo "pr-body.sh: needs bash >= 4.4 (mapfile, local -n); macOS: install a current bash" >&2
  exit 2
fi
export LC_ALL=C
changed_files=''
if [[ ${1-} == --changed-files ]]; then
  if (($# < 3)); then
    echo "pr-body: usage: bash tools/pr-body.sh [--changed-files <list>] <body-file> [<template-file>]" >&2
    exit 2
  fi
  changed_files=$2
  shift 2
  if [[ ! -f $changed_files || ! -r $changed_files ]]; then
    echo "pr-body: cannot read $changed_files" >&2
    exit 2
  fi
fi
if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  echo "pr-body: usage: bash tools/pr-body.sh [--changed-files <list>] <body-file> [<template-file>]" >&2
  exit 2
fi
body=$1
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
template=${2:-"$root/.github/pull_request_template.md"}
for file in "$body" "$template"; do
  if [[ ! -f $file || ! -r $file ]]; then
    echo "pr-body: cannot read $file" >&2
    exit 2
  fi
done
mapfile -t BODY < <(tr -d '\r' < "$body")
mapfile -t TPL < <(tr -d '\r' < "$template")
if ((${#BODY[@]} > 20000)); then echo "pr-body: cannot read $body" >&2; exit 2; fi
if ((${#TPL[@]} > 500)); then echo "pr-body: cannot read $template" >&2; exit 2; fi
CHANGED=()
CHANGED_NUL=0
if [[ -n $changed_files ]]; then
  # Why: a NUL byte selects NUL records; otherwise newline records preserve existing callers.
  if ! {
    if IFS= read -r -d '' _ < "$changed_files"; then
      CHANGED_NUL=1
      mapfile -d '' -t -n 20001 CHANGED < "$changed_files"
    else
      mapfile -t -n 20001 CHANGED < "$changed_files"
    fi
  } 2>/dev/null || ((${#CHANGED[@]} > 20000)); then
    echo "pr-body: cannot read $changed_files" >&2
    exit 2
  fi
fi

# Why: trailing blank lines carry no header text on either side of the comparison.
drop_trailing_blank() {
  local -n trimmed=$1
  while ((${#trimmed[@]})) && [[ -z ${trimmed[-1]//[[:space:]]/} ]]; do unset 'trimmed[-1]'; done
}
# Why: release-please writes the configured header verbatim; an exact match proves the body is the generated release body.
release_header_matches() {
  local config=$1 line found=0 index
  local -a header=() head=()
  [[ -f $config ]] || return 1
  if ! command -v jq > /dev/null 2>&1; then echo 'pr-body: needs jq' >&2; exit 2; fi
  mapfile -t -n 501 header < <(jq -r '."pull-request-header" // empty' "$config" 2> /dev/null | tr -d '\r')
  if ((${#header[@]} > 500)); then echo "pr-body: cannot read $config" >&2; exit 2; fi
  for line in "${BODY[@]}"; do
    if [[ $line == '---' ]]; then found=1; break; fi
    head+=("$line")
  done
  ((found)) || return 1
  drop_trailing_blank header
  drop_trailing_blank head
  ((${#header[@]} > 0 && ${#header[@]} == ${#head[@]})) || return 1
  for index in "${!header[@]}"; do
    [[ ${header[index]} == "${head[index]}" ]] || return 1
  done
}
if release_header_matches "$root/release-please-config.json"; then exit 0; fi

# Why: fenced code and HTML comments do not render, so their lines cannot fill a template section.
visible_lines() {
  local line fence='' marker in_comment=0 guard
  for line in "${BODY[@]}"; do
    if [[ -n $fence ]]; then
      if [[ $line =~ ^\ {0,3}(\`{3,}|~{3,})[[:space:]]*$ ]]; then
        marker=${BASH_REMATCH[1]}
        [[ ${marker:0:1} == "${fence:0:1}" && ${#marker} -ge ${#fence} ]] && fence=''
      fi
      continue
    fi
    if ((in_comment)); then
      [[ $line == *'-->'* ]] || continue
      line=${line#*-->}
      in_comment=0
    fi
    # Why: a backtick fence's info string holds no backtick (CommonMark 0.31.2 section 4.5); "```x``` y" is an inline code span.
    # Why: the opener is read before comment markers, so a "<!--" in its info string stays code-block metadata.
    if [[ $line =~ ^\ {0,3}(\`{3,})[^\`]*$ || $line =~ ^\ {0,3}(~{3,}) ]]; then fence=${BASH_REMATCH[1]}; continue; fi
    for ((guard = ${#line}; guard > 0; guard--)); do
      [[ $line == *'<!--'*'-->'* ]] || break
      marker=${line#*<!--}
      line=${line%%<!--*}${marker#*-->}
    done
    if [[ $line == *'<!--'* ]]; then line=${line%%<!--*}; in_comment=1; fi
    printf '%s\n' "$line"
  done
}
mapfile -t VISIBLE < <(visible_lines)

# Why: return one named section while preserving its lines for checks.
section() {
  local name=$1 array_name=$2 active=0 index line
  local -n lines=$array_name
  for index in "${!lines[@]}"; do
    line=${lines[index]}
    if ((active)); then
      [[ $line == '## '* ]] && return 0
      printf '%s\n' "$line"
    elif [[ $line == "## $name" ]]; then active=1; fi
  done
}
# Why: expose checklist labels without their template checkbox prefix.
labels() {
  local name=$1 line
  while IFS= read -r line; do
    [[ $line == '- [ ] '* ]] && printf '%s\n' "${line:6}"
  done < <(section "$name" TPL)
}
# Why: report failed rules and remember the overall result.
fail() { printf 'FAIL pr-body: %s\n' "$1" >&2; FOUND=1; }
# Why: an entry matches a label when it is the label or the label followed by a non-alphanumeric character, so "Bug fixer" is not "Bug fix".
label_matches() { [[ $1 == "$2" || $1 == "$2"[![:alnum:]]* ]]; }

# Why: each root covers its directory, its exact hyphenated upstream .md page, and upstream pages with that root plus a hyphen.
path_in_scope() {
  local path=$1 module_root
  local -n roots=$2
  for module_root in "${roots[@]}"; do
    [[ $path == "$module_root/"* || $path == "docs/upstream/${module_root//\//-}.md" || $path == "docs/upstream/${module_root//\//-}-"* ]] && return 0
  done
  return 1
}
# Why: visible module selections constrain changed paths while keeping failure output bounded.
check_scope() {
  local line text module_root path displayed_path outside=0 root_scope=0
  local -a scope_roots=()
  for line in "${modules[@]}"; do
    [[ $line =~ ^-\ \[[xX]\]\ (.*)$ ]] || continue
    text=${BASH_REMATCH[1]}
    if label_matches "$text" 'Repository-wide (tools, CI, docs)' || label_matches "$text" 'Repository-wide'; then return 0; fi
    if [[ $text =~ \`([^\`]*)\` ]]; then
      # Why: Renovate's exact root marker selects root-level files without granting subdirectory scope.
      if [[ ${BASH_REMATCH[1]} == '(repository root)' ]]; then root_scope=1; continue; fi
      module_root=${BASH_REMATCH[1]%/...}
      [[ -n $module_root ]] && scope_roots+=("$module_root")
    fi
  done
  for path in "${CHANGED[@]}"; do
    if ((CHANGED_NUL)); then
      [[ -n $path ]] || continue
    else
      path=${path%$'\r'}
      [[ -n ${path//[[:space:]]/} ]] || continue
    fi
    if ((root_scope)) && [[ $path != */* ]]; then continue; fi
    path_in_scope "$path" scope_roots && continue
    outside=$((outside + 1))
    if ((outside <= 20)); then
      displayed_path=${path//$'\n'/\\n}
      displayed_path=${displayed_path//$'\r'/\\r}
      fail "$displayed_path lies outside the ticked modules; tick its module or Repository-wide"
    fi
  done
  if ((outside > 20)); then fail "... and $((outside - 20)) more"; fi
  return 0
}

FOUND=0
for line in "${TPL[@]}"; do
  [[ $line == '## '* ]] || continue
  found=0
  for body_line in "${VISIBLE[@]}"; do
    if [[ $body_line == "$line" ]]; then found=1; break; fi
  done
  ((found)) || fail "missing heading $line"
done
mapfile -t description < <(section Description VISIBLE)
has_description=0
for line in "${description[@]}"; do
  [[ -n ${line//[[:space:]]/} && $line != 'Brief description of the change.' ]] && has_description=1
done
((has_description)) || fail 'Description is empty'
mapfile -t modules < <(section 'Module(s) Affected' VISIBLE)
has_module=0
# Why: a ticked entry names a module only when a non-space character follows the box.
for line in "${modules[@]}"; do [[ $line =~ ^-\ \[[xX]\]\ .*[^[:space:]] ]] && has_module=1; done
((has_module)) || fail 'no module ticked'
if [[ -n $changed_files ]]; then check_scope; fi
mapfile -t change_types < <(labels 'Type of Change')
mapfile -t type_section < <(section 'Type of Change' VISIBLE)
has_type=0
for line in "${type_section[@]}"; do
  if [[ $line =~ ^-\ \[[xX]\]\ (.*)$ ]]; then
    text=${BASH_REMATCH[1]}
    for label in "${change_types[@]}"; do label_matches "$text" "$label" && has_type=1; done
  fi
done
((has_type)) || fail 'no template change type ticked'
mapfile -t checklist_labels < <(labels Checklist)
mapfile -t checklist < <(section Checklist VISIBLE)
for label in "${checklist_labels[@]}"; do
  found=0
  for line in "${checklist[@]}"; do
    if [[ $line == '- [ ] '* ]]; then text=${line:6}
    elif [[ $line == '- [x] '* || $line == '- [X] '* ]]; then text=${line:6}
    else continue; fi
    if label_matches "$text" "$label"; then found=1; break; fi
  done
  ((found)) || fail "checklist item missing: $label"
done
exit "$FOUND"
