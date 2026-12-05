#!/usr/bin/env bash
set -euo pipefail

if (( BASH_VERSINFO[0] < 4 || (BASH_VERSINFO[0] == 4 && BASH_VERSINFO[1] < 4) )); then
  echo "pr-body.sh: needs bash >= 4.4 (mapfile, local -n); macOS: install a current bash" >&2
  exit 2
fi
export LC_ALL=C
if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  echo "pr-body: usage: bash tools/pr-body.sh <body-file> [<template-file>]" >&2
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

FOUND=0
for line in "${TPL[@]}"; do
  [[ $line == '## '* ]] || continue
  found=0
  for body_line in "${BODY[@]}"; do
    if [[ $body_line == "$line" ]]; then found=1; break; fi
  done
  ((found)) || fail "missing heading $line"
done
mapfile -t description < <(section Description BODY)
has_description=0
for line in "${description[@]}"; do
  [[ -n ${line//[[:space:]]/} && $line != 'Brief description of the change.' ]] && has_description=1
done
((has_description)) || fail 'Description is empty'
mapfile -t modules < <(section 'Module(s) Affected' BODY)
has_module=0
for line in "${modules[@]}"; do [[ $line =~ ^-\ \[[xX]\]\ .+ ]] && has_module=1; done
((has_module)) || fail 'no module ticked'
mapfile -t change_types < <(labels 'Type of Change')
mapfile -t type_section < <(section 'Type of Change' BODY)
has_type=0
for line in "${type_section[@]}"; do
  if [[ $line =~ ^-\ \[[xX]\]\ (.*)$ ]]; then
    text=${BASH_REMATCH[1]}
    for label in "${change_types[@]}"; do [[ $text == "$label"* ]] && has_type=1; done
  fi
done
((has_type)) || fail 'no template change type ticked'
mapfile -t checklist_labels < <(labels Checklist)
mapfile -t checklist < <(section Checklist BODY)
for label in "${checklist_labels[@]}"; do
  found=0
  for line in "${checklist[@]}"; do
    if [[ $line == '- [ ] '* ]]; then text=${line:6}
    elif [[ $line == '- [x] '* || $line == '- [X] '* ]]; then text=${line:6}
    else continue; fi
    if [[ $text == "$label"* ]]; then found=1; break; fi
  done
  ((found)) || fail "checklist item missing: $label"
done
exit "$FOUND"
