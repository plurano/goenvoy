#!/usr/bin/env bash
# Check tracked files for copies of the shared pin values.
set -euo pipefail
export LC_ALL=C

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ROOT="$(cd "${2:-$REPO_ROOT}" && pwd)"
PIN_FILE="${1:-$ROOT/tools/tool-versions.env}"
PIN_FILE="$(cd "$(dirname "$PIN_FILE")" && pwd)/$(basename "$PIN_FILE")"
LIST="$(mktemp)"
trap 'rm -f "$LIST"' EXIT
git -C "$ROOT" ls-files -z > "$LIST"
pins=0
failed=0

# scan_file reports each line containing a whole version or digest literal.
scan_file() {
  PIN_VALUE="$value" PIN_NAME="$name" PIN_PATH="$file" PIN_DIGEST="$digest" TOOL_RE="$tool_re" awk '
    BEGIN {
      value = ENVIRON["PIN_VALUE"]
      name = ENVIRON["PIN_NAME"]
      path = ENVIRON["PIN_PATH"]
      digest = ENVIRON["PIN_DIGEST"] == "1"
      tool_re = ENVIRON["TOOL_RE"]
      # Why: dedicated version files carry the tool word only in their relative path, and the checkout directory name must not count.
      if (!digest && tolower(path) ~ tool_re) has_tool = 1
    }
    {
      if (!digest && !has_tool && tolower($0) ~ tool_re) has_tool = 1
      line = $0
      offset = 0
      for (i = 0; i <= length($0); i++) {
        pos = index(line, value)
        if (!pos) break
        start = offset + pos
        # Why: a dot continues the number only with a digit on its far side, so "2.47.6." at a sentence end still counts as a copy.
        before = start > 1 ? substr($0, start - 1, 1) : ""
        if (before == "." && substr($0, start - 2, 1) !~ /[0-9]/) before = ""
        after = substr($0, start + length(value), 1)
        if (after == "." && substr($0, start + length(value) + 1, 1) !~ /[0-9]/) after = ""
        if (digest || (before !~ /[0-9.]/ && after !~ /[0-9.]/)) {
          hits[++hit_count] = NR
          break
        }
        offset = start
        line = substr($0, offset + 1)
      }
    }
    END {
      # Why: other products use the same numbers, so a file counts only when its relative path or content holds a word of the tool name.
      if (hit_count > 0 && (digest || has_tool)) {
        for (j = 1; j <= hit_count; j++) {
          printf "%s:%d: %s literal duplicated outside tools/tool-versions.env\n", path, hits[j], name
        }
        exit 1
      }
    }
  ' "$ROOT/$file"
}

mapfile -t pin_lines < "$PIN_FILE"
for line in "${pin_lines[@]}"; do
  case "$line" in
    ''|'#'*) continue ;;
    *=*) name="${line%%=*}"; value="${line#*=}" ;;
    *) printf 'invalid pin file line: %s\n' "$line" >&2; exit 1 ;;
  esac
  case "$name" in ''|*[!A-Za-z0-9_]*) printf 'invalid pin name: %s\n' "$name" >&2; exit 1 ;; esac
  if [ -z "$value" ]; then printf 'empty value in pin file: %s\n' "$name" >&2; exit 1; fi
  pins=$((pins + 1))
  digest=0
  case "$value" in sha256:*) value="${value#sha256:}"; digest=1 ;; esac
  # Why: a checksum pinned without the prefix is still a digest; any copy counts, whatever stands next to it.
  case "$value" in *[!0-9a-f]*) ;; *) if [ "${#value}" -ge 40 ]; then digest=1; fi ;; esac
  if [ -z "$value" ]; then printf 'empty digest in pin file: %s\n' "$name" >&2; exit 1; fi
  # Why: allow-list of value characters; a quoted value or a trailing comment would be searched as written and miss real copies.
  case "$value" in *[!A-Za-z0-9._-]*) printf 'unsupported pin value for %s: only letters, digits, dot, underscore and hyphen\n' "$name" >&2; exit 1 ;; esac
  tool_re=""
  if [ "$digest" -eq 0 ]; then
    case "$name" in
      *_VERSION) tool="${name%_VERSION}" ;;
      *) printf 'version pin %s must end with _VERSION\n' "$name" >&2; exit 1 ;;
    esac
    rest="${tool,,}_"
    while [ -n "$rest" ]; do
      word="${rest%%_*}"
      rest="${rest#*_}"
      if [ -n "$word" ]; then
        tool_re="${tool_re:+$tool_re|}$word"
      fi
    done
    if [ -z "$tool_re" ]; then
      printf 'version pin %s must name a tool before _VERSION\n' "$name" >&2
      exit 1
    fi
  fi
  while IFS= read -r -d '' file; do
    case "$file" in CHANGELOG.md|*/CHANGELOG.md) continue ;; esac
    # Why: release-please writes module versions here, so only digest pins are meaningful in the root manifest.
    if [ "$file" = .release-please-manifest.json ] && [ "$digest" -eq 0 ]; then continue; fi
    [ "$ROOT/$file" != "$PIN_FILE" ] || continue
    [ -f "$ROOT/$file" ] || continue
    if scan_file; then :; else
      status=$?
      if [ "$status" -ne 1 ]; then exit "$status"; fi
      failed=1
    fi
  done < "$LIST"
done
if [ "$pins" -eq 0 ]; then echo 'pin file contains no pins' >&2; exit 1; fi
exit "$failed"
