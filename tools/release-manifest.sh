#!/usr/bin/env bash
# Guard between the release manifest and the Go module paths, and the tag list
# of a release run.
#   usage: tools/release-manifest.sh check [ROOT]
#          tools/release-manifest.sh tags PATHS_JSON [ROOT]
#          tools/release-manifest.sh title TITLE BODY_FILE CHANGED_FILES [ROOT]
#   check: every manifest entry is a module whose path carries the major of
#          its version (v2 and up end in /vN, v0 and v1 carry no suffix).
#   tags:  prints the JSON array of <path>/v<version> for the released paths
#          release-please reports, after the same check on each of them.
#   title: refuses a breaking pull request title when release-please would
#          raise a changed module to a major its module path does not carry.
#          CHANGED_FILES is a NUL-separated list. A commit override block in
#          the body replaces the title, as it does in release-please.
#   needs: bash >= 4.4 (mapfile -d), jq
set -euo pipefail

if ((BASH_VERSINFO[0] < 4 || (BASH_VERSINFO[0] == 4 && BASH_VERSINFO[1] < 4))); then
  echo "release-manifest.sh: needs bash >= 4.4 (mapfile -d); macOS: install a current bash" >&2
  exit 2
fi

# usage: names the three call forms and stops with status 2.
usage() {
  echo "usage: ${0##*/} check [ROOT] | tags PATHS_JSON [ROOT] | title TITLE BODY_FILE CHANGED_FILES [ROOT]" >&2
  exit 2
}

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MODE="${1:-}"
PATHS='[]'
case "$MODE" in
  check)
    [ $# -le 2 ] || usage
    ROOT="${2:-$REPO_ROOT}"
    ;;
  tags)
    { [ $# -ge 2 ] && [ $# -le 3 ]; } || usage
    PATHS="$2"
    ROOT="${3:-$REPO_ROOT}"
    ;;
  title)
    { [ $# -ge 4 ] && [ $# -le 5 ]; } || usage
    TITLE="$2"
    BODY_FILE="$3"
    CHANGED_FILES="$4"
    ROOT="${5:-$REPO_ROOT}"
    for file in "$BODY_FILE" "$CHANGED_FILES"; do
      if [ ! -f "$file" ] || [ ! -r "$file" ]; then
        echo "error: cannot read $file" >&2
        exit 2
      fi
    done
    ;;
  *) usage ;;
esac

MANIFEST="$ROOT/.release-please-manifest.json"
if [ ! -f "$MANIFEST" ]; then
  echo "error: no release manifest at $MANIFEST" >&2
  exit 1
fi

# check_version PATH VERSION MODULE: fails when VERSION is not X.Y.Z or has a
# major the module path MODULE does not carry.
check_version() {
  local path="$1" version="$2" module="$3" major
  if [[ ! "$version" =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?$ ]]; then
    echo "error: $path: version $version is not X.Y.Z" >&2
    return 1
  fi
  major="${BASH_REMATCH[1]}"
  # Go resolves a v2+ tag only for a module path that ends in the same /vN.
  if [ "$major" -ge 2 ]; then
    if [[ "$module" != */v"$major" ]]; then
      echo "error: $path: version $version needs a module path ending in /v$major, got $module" >&2
      return 1
    fi
  elif [[ "$module" =~ /v[0-9]+$ ]]; then
    echo "error: $path: version $version does not fit the module path $module" >&2
    return 1
  fi
}

# check_path PATH: prints the manifest version of PATH, or names why the
# module cannot be released at that version.
check_path() {
  local path="$1" version module
  if ! version="$(jq -er --arg p "$path" '.[$p] | strings' "$MANIFEST")"; then
    echo "error: $path: not in the release manifest" >&2
    return 1
  fi
  if [ ! -f "$ROOT/$path/go.mod" ]; then
    echo "error: $path: no go.mod" >&2
    return 1
  fi
  module="$(awk '$1 == "module" { print $2; exit }' "$ROOT/$path/go.mod")"
  check_version "$path" "$version" "$module" || return 1
  printf '%s\n' "$version"
}

# release_message: prints the text release-please may read as the commit message
# of the pull request: the first override block of the body when it holds a
# letter, else the title and what stands in the block.
release_message() {
  local body block=''
  body="$(< "$BODY_FILE")"
  if [[ "$body" == *BEGIN_COMMIT_OVERRIDE* ]]; then
    block="${body#*BEGIN_COMMIT_OVERRIDE}"
    block="${block%%BEGIN_COMMIT_OVERRIDE*}"
    block="${block%%END_COMMIT_OVERRIDE*}"
  fi
  # Why: release-please drops a block of blanks alone, and it knows more blanks than this shell.
  if [[ "$block" != *[a-zA-Z]* ]]; then printf '%s\n' "$TITLE"; fi
  printf '%s\n' "$block"
}

# breaking_text TEXT: true when TEXT holds "!" before a colon or number sign, a
# first line that starts with BREAKING CHANGE, or those words on a later line.
# Why: this refuses more than release-please does; a copy of its grammar kept
# accepting messages that release-please reads as breaking.
breaking_text() {
  local mark=$'![ \t\v\f\n]*[:#]' words=$'BREAKING[ \t\v\f\n#-]*CHANGE' below=''
  if [[ "$1" =~ ^[$' \t\v\f\n']*[^$' \t\v\f\n'][^$'\n']*$'\n'(.*)$ ]]; then below="${BASH_REMATCH[1]}"; fi
  [[ "$1" =~ $mark || "$1" =~ ^[^a-zA-Z0-9]*$words || "$below" =~ $words ]]
}

# is_breaking MESSAGE: true when a nested commit of MESSAGE is breaking, or the
# text left when release-please takes the nested commits out.
is_breaking() {
  # Why: release-please ends a line at a lone carriage return too.
  local rest="${1//$'\r'/$'\n'}" outer part
  outer="${rest%%BEGIN_NESTED_COMMIT*}"
  while [[ "$rest" == *BEGIN_NESTED_COMMIT* ]]; do
    rest="${rest#*BEGIN_NESTED_COMMIT}"
    part="${rest%%BEGIN_NESTED_COMMIT*}"
    if breaking_text "${part%%END_NESTED_COMMIT*}"; then return 0; fi
    if [[ "$part" == *END_NESTED_COMMIT* ]]; then outer+="${part#*END_NESTED_COMMIT}"; fi
  done
  breaking_text "$outer"
}

# changed_modules: prints each manifest path that owns a changed file; the
# longest matching path owns the file, as in release-please.
changed_modules() {
  local file module
  local -a modules=() files=()
  mapfile -t modules < <(jq -r 'keys | sort_by(-length)[]' "$MANIFEST")
  if ((${#modules[@]} == 0)); then
    echo "error: the release manifest lists no module" >&2
    return 1
  fi
  mapfile -d '' -t files < "$CHANGED_FILES"
  if ((${#files[@]} == 0)); then
    echo "error: $CHANGED_FILES lists no changed file" >&2
    return 1
  fi
  for file in "${files[@]}"; do
    for module in "${modules[@]}"; do
      if [[ "$file" == "$module"/* ]]; then
        printf '%s\n' "$module"
        break
      fi
    done
  done | LC_ALL=C sort -u
}

# check_breaking PATH: fails when a breaking release of PATH gets a major its
# module path lacks. Versions below 1.0.0 stay below it, and a release-as
# entry sets the version whatever the commit says.
check_breaking() {
  local path="$1" version forced major module
  version="$(jq -r --arg p "$path" '.[$p]' "$MANIFEST")"
  if [[ ! "$version" =~ ^(0|[1-9][0-9]*)\. ]]; then
    echo "error: $path: version $version is not X.Y.Z" >&2
    return 1
  fi
  major="${BASH_REMATCH[1]}"
  # Why: a module deleted by the pull request has no go.mod and gets no release.
  if [ ! -f "$ROOT/$path/go.mod" ]; then return 0; fi
  module="$(awk '$1 == "module" { print $2; exit }' "$ROOT/$path/go.mod")"
  forced="$(jq -r --arg p "$path" '.packages[$p]["release-as"] | strings' "$CONFIG")"
  if [ -n "$forced" ]; then
    check_version "$path" "$forced" "$module"
    return
  fi
  if [ "$major" -eq 0 ]; then return 0; fi
  major=$((major + 1))
  if [[ "$module" == */v"$major" ]]; then return 0; fi
  echo "error: $path: a breaking title releases $major.0.0, but the module path is $module; end the path in /v$major, or put a message without \"!:\" and BREAKING CHANGE between BEGIN_COMMIT_OVERRIDE and END_COMMIT_OVERRIDE in the pull request text" >&2
  return 1
}

if [ "$MODE" = title ]; then
  CONFIG="$ROOT/release-please-config.json"
  if ! jq -e '.packages | objects' "$CONFIG" > /dev/null; then
    echo "error: no release-please packages in $CONFIG" >&2
    exit 1
  fi
  message="$(release_message)"
  if ! is_breaking "$message"; then
    echo "release title: not breaking"
    exit 0
  fi
  changed="$(changed_modules)"
  failed=0
  count=0
  while IFS= read -r path; do
    [ -n "$path" ] || continue
    count=$((count + 1))
    check_breaking "$path" || failed=$((failed + 1))
  done <<< "$changed"
  if [ "$failed" -ne 0 ]; then
    echo "error: $failed of $count changed modules cannot take a breaking title" >&2
    exit 1
  fi
  echo "release title: breaking, $count changed modules can take it"
  exit 0
fi

if [ "$MODE" = check ]; then
  count=0
  failed=0
  while IFS= read -r path; do
    count=$((count + 1))
    check_path "$path" > /dev/null || failed=$((failed + 1))
  done < <(jq -r 'keys[]' "$MANIFEST")
  if [ "$count" -eq 0 ]; then
    echo "error: the release manifest lists no module" >&2
    exit 1
  fi
  if [ "$failed" -ne 0 ]; then
    echo "error: $failed of $count manifest entries do not match their module" >&2
    exit 1
  fi
  echo "release manifest: $count modules, every version matches its module path"
  exit 0
fi

if ! jq -e 'type == "array" and all(.[]; type == "string")' <<< "$PATHS" > /dev/null 2>&1; then
  echo "error: released paths are not a JSON array of strings: $PATHS" >&2
  exit 1
fi
TAGS=()
while IFS= read -r path; do
  version="$(check_path "$path")"
  TAGS+=("$path/v$version")
done < <(jq -r '.[]' <<< "$PATHS")
if [ ${#TAGS[@]} -eq 0 ]; then
  echo '[]'
else
  printf '%s\n' "${TAGS[@]}" | jq -R . | jq -cs .
fi
