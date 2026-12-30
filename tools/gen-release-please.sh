#!/usr/bin/env bash
# Regenerate release-please-config.json and .release-please-manifest.json
# from the current set of go.mod files + existing git tags.
#
# tools/release-as.txt, when present, forces a module version: one
# "<module directory> <X.Y.Z>" per line, # starts a comment line. Versions
# must fit the module path and be at least the newest tag; equality is allowed
# while an entry awaits removal after release. Each module may appear once.
#
# Run from repo root: tools/gen-release-please.sh
set -euo pipefail

if [ "${BASH_VERSINFO[0]}" -lt 4 ]; then
  echo "gen-release-please.sh: needs bash >= 4 (mapfile); macOS: install a current bash" >&2
  exit 2
fi

CONFIG=release-please-config.json
MANIFEST=.release-please-manifest.json
RELEASE_AS=tools/release-as.txt

# Why: sort in byte order so CI and local runs agree.
mapfile -t MODS < <(git ls-files -- '*go.mod' ':(exclude)tools/go/*' | while IFS= read -r f; do dirname "$f"; done | LC_ALL=C sort)

declare -A FORCED=()

# is_lower <a> <b>: true when version a comes before version b.
# Why: sort -V puts `~` before the end of a version, so 2.9.0-rc.1 is lower than 2.9.0.
is_lower() {
  local tilde='~' # Why: a bare ~ in the replacement expands to the home directory.
  local a="${1/-/$tilde}" b="${2/-/$tilde}"
  [ "$a" != "$b" ] && [ "$(printf '%s\n' "$a" "$b" | LC_ALL=C sort -V | sed -n '1p')" = "$a" ]
}

# Why: reject invalid forced versions before creating either output file.
validate_forced_version() {
  local mod="$1" ver="$2" rest="$3" path latest newest major
  if [ -n "$rest" ] || ! [[ $ver =~ ^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
    echo "gen-release-please.sh: $RELEASE_AS: want <module directory> <X.Y.Z>, got: $mod $ver $rest" >&2
    return 1
  fi
  major="${BASH_REMATCH[1]}"
  if ! printf '%s\n' "${MODS[@]}" | grep -Fx -- "$mod" >/dev/null; then
    echo "gen-release-please.sh: $RELEASE_AS: no such module: $mod" >&2
    return 1
  fi
  if [ -n "${FORCED[$mod]:-}" ]; then
    echo "gen-release-please.sh: $RELEASE_AS: $mod is listed twice" >&2
    return 1
  fi
  latest=$(bash tools/module-tag.sh latest "$mod") || return 1
  if [ -n "$latest" ]; then
    newest="${latest##*/v}"
    if is_lower "$ver" "$newest"; then
      echo "gen-release-please.sh: $RELEASE_AS: $mod $ver is lower than its newest tag $latest" >&2
      return 1
    fi
  fi
  path=$(awk '$1 == "module" { print $2; exit }' "$mod/go.mod")
  if [[ $path =~ /v([0-9]+)$ ]]; then
    if [ "$major" != "${BASH_REMATCH[1]}" ]; then
      echo "gen-release-please.sh: $RELEASE_AS: $mod $ver does not fit module path $path" >&2
      return 1
    fi
  elif [ "$major" != 0 ] && [ "$major" != 1 ]; then
    echo "gen-release-please.sh: $RELEASE_AS: $mod $ver does not fit module path $path" >&2
    return 1
  fi
  FORCED[$mod]=$ver
}

if [ -f "$RELEASE_AS" ]; then
  while read -r mod ver rest || [ -n "$mod" ]; do
    case $mod in '' | '#'*) continue ;; esac
    validate_forced_version "$mod" "$ver" "$rest"
  done < "$RELEASE_AS"
fi

TMP_CONFIG=$(mktemp .release-please-config.XXXXXX)
TMP_MANIFEST=$(mktemp .release-please-manifest.XXXXXX)
trap 'rm -f "$TMP_CONFIG" "$TMP_MANIFEST"' EXIT

# --- config ---
{
  cat <<'EOF'
{
  "$schema": "https://raw.githubusercontent.com/googleapis/release-please/main/schemas/config.json",
  "release-type": "go",
  "bump-minor-pre-major": true,
  "bump-patch-for-minor-pre-major": false,
  "include-v-in-tag": true,
  "separate-pull-requests": false,
  "tag-separator": "/",
  "skip-github-release": true,
  "pull-request-header": "## Description\n\nRelease pull request opened by release-please. The release notes below list each module version and the Conventional Commit subjects it ships; release-please wrote the version bumps and changelogs from those subjects.\n\n## Module(s) Affected\n\nThe modules named in the release notes below.\n\n## Type of Change\n\nRelease: version bumps and changelogs only.\n\n## Checklist\n\n- [ ] Required status checks pass (`CI success`, `Go API Compatibility` and the rest of the `main` ruleset); the ruleset blocks the merge until they do.",
  "changelog-sections": [
    { "type": "feat", "section": "Features" },
    { "type": "fix", "section": "Bug Fixes" },
    { "type": "perf", "section": "Performance" },
    { "type": "refactor", "section": "Code Refactoring" },
    { "type": "deps", "section": "Dependencies" },
    { "type": "docs", "section": "Documentation", "hidden": true },
    { "type": "test", "section": "Tests", "hidden": true },
    { "type": "ci", "section": "CI", "hidden": true },
    { "type": "build", "section": "Build", "hidden": true },
    { "type": "chore", "section": "Chores", "hidden": true },
    { "type": "style", "section": "Style", "hidden": true },
    { "type": "revert", "section": "Reverts", "hidden": true }
  ],
  "packages": {
EOF

  last=$((${#MODS[@]} - 1))
  for i in "${!MODS[@]}"; do
    mod="${MODS[$i]}"
    sep=","
    [ "$i" -eq "$last" ] && sep=""
    force=""
    [ -n "${FORCED[$mod]:-}" ] && force=", \"release-as\": \"${FORCED[$mod]}\""
    printf '    "%s": { "package-name": "goenvoy/%s", "component": "%s"%s }%s\n' \
      "$mod" "$mod" "$mod" "$force" "$sep"
  done

  cat <<'EOF'
  }
}
EOF
} > "$TMP_CONFIG"

# --- manifest (latest tag per module, stripped of leading 'v') ---
{
  echo '{'
  last=$((${#MODS[@]} - 1))
  for i in "${!MODS[@]}"; do
    mod="${MODS[$i]}"
    sep=","
    [ "$i" -eq "$last" ] && sep=""
    latest=$(bash tools/module-tag.sh latest "$mod")
    if [ -n "$latest" ]; then
      ver="${latest##*/v}"
    else
      ver="0.0.0"
    fi
    # Why: a checkout without the newest tags would put back an older version.
    recorded=""
    [ ! -f "$MANIFEST" ] || recorded=$(awk -F'"' -v mod="$mod" '$2 == mod { print $4 }' "$MANIFEST")
    if [ -n "$recorded" ] && is_lower "$ver" "$recorded"; then
      echo "gen-release-please.sh: $MANIFEST records $mod $recorded, newest local tag gives $ver; run git fetch --tags" >&2
      exit 1
    fi
    printf '  "%s": "%s"%s\n' "$mod" "$ver" "$sep"
  done
  echo '}'
} > "$TMP_MANIFEST"

mv "$TMP_CONFIG" "$CONFIG"
mv "$TMP_MANIFEST" "$MANIFEST"

echo "wrote $CONFIG and $MANIFEST (${#MODS[@]} packages)"
