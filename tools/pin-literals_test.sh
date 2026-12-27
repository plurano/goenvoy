#!/usr/bin/env bash
# Exercise shared pin literal checks against tracked fixture files.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=/dev/null
. "$HERE/testlib.sh"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
mkdir -p "$WORK/tools" "$WORK/nested"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$WORK" init -q
cat > "$WORK/tools/tool-versions.env" <<'PINS'
TOOL_VERSION=2.47.6
IMAGE_DIGEST=sha256:abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890
PINS
printf 'clean\n' > "$WORK/example.txt"
printf 'tool 2.47.6\n' > "$WORK/nested/CHANGELOG.md"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$WORK" add tools/tool-versions.env example.txt nested/CHANGELOG.md
SUT=(bash "$HERE/pin-literals.sh" "$WORK/tools/tool-versions.env" "$WORK")
expect_pass clean "${SUT[@]}"
printf '{"tool": "2.47.6"}\n' > "$WORK/.release-please-manifest.json"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$WORK" add .release-please-manifest.json
expect_pass root_manifest_version "${SUT[@]}"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$WORK" rm -q -f .release-please-manifest.json
printf '{"IMAGE_DIGEST": "abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890"}\n' > "$WORK/.release-please-manifest.json"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$WORK" add .release-please-manifest.json
expect_refusal root_manifest_digest '.release-please-manifest.json:1: IMAGE_DIGEST literal duplicated' "${SUT[@]}"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$WORK" rm -q -f .release-please-manifest.json
printf '{"tool": "2.47.6"}\n' > "$WORK/nested/.release-please-manifest.json"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$WORK" add nested/.release-please-manifest.json
expect_refusal nested_manifest_version 'nested/.release-please-manifest.json:1: TOOL_VERSION literal duplicated' "${SUT[@]}"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$WORK" rm -q -f nested/.release-please-manifest.json
printf '{"tool": "2.47.6"}\n' > "$WORK/.release-please-manifest.json.bak"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$WORK" add .release-please-manifest.json.bak
expect_refusal manifest_backup_version '.release-please-manifest.json.bak:1: TOOL_VERSION literal duplicated' "${SUT[@]}"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$WORK" rm -q -f .release-please-manifest.json.bak
printf '{"version": "v2.47.6"}\n' > "$WORK/example.txt"
expect_pass version_without_tool "${SUT[@]}"
printf '{"version": "v2.47.6", "digest": "abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890"}\n' > "$WORK/example.txt"
expect_refusal digest_without_tool 'example.txt:1: IMAGE_DIGEST literal duplicated' "${SUT[@]}"
printf 'first\ntool version 2.47.6\n' > "$WORK/example.txt"
expect_refusal version 'example.txt:2: TOOL_VERSION literal duplicated' "${SUT[@]}"
printf 'Tool header\nother\nversion 2.47.6\n' > "$WORK/example.txt"
expect_refusal tool_other_line 'example.txt:3: TOOL_VERSION literal duplicated' "${SUT[@]}"
printf 'version 2.47.6\nother\ntool footer\n' > "$WORK/example.txt"
expect_refusal tool_later_line 'example.txt:1: TOOL_VERSION literal duplicated' "${SUT[@]}"
printf 'first\ntool version 2.47.6\nsecond tool version 2.47.6\n' > "$WORK/example.txt"
if two_lines_out="$("${SUT[@]}" 2>&1)"; then
  printf 'FAIL two_lines_first_reported: accepted\n%s\n' "$two_lines_out" >&2
  exit 1
fi
if [ "${two_lines_out%%$'\n'*}" != 'example.txt:2: TOOL_VERSION literal duplicated outside tools/tool-versions.env' ]; then
  printf 'FAIL two_lines_first_reported: got first line %s\n' "${two_lines_out%%$'\n'*}" >&2
  exit 1
fi
echo 'ok   two_lines_first_reported: first reported line is example.txt:2'
printf 'abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890\n' > "$WORK/example.txt"
expect_refusal digest 'example.txt:1: IMAGE_DIGEST literal duplicated' "${SUT[@]}"
printf 'tool 12.47.60\n' > "$WORK/example.txt"
expect_pass longer_number "${SUT[@]}"
printf 'Use tool 2.47.6.\n' > "$WORK/example.txt"
expect_refusal sentence_end 'example.txt:1: TOOL_VERSION literal duplicated' "${SUT[@]}"
printf 'see tool .2.47.6 and v2.47.6, too\n' > "$WORK/example.txt"
expect_refusal punctuation_around 'example.txt:1: TOOL_VERSION literal duplicated' "${SUT[@]}"
printf 'tool 2.47.6.1 and 1.2.47.6\n' > "$WORK/example.txt"
expect_pass longer_version "${SUT[@]}"
printf 'OSV_SCANNER_VERSION=2.47.6\n' > "$WORK/tools/tool-versions.env"
for spelling in osv-scanner osv_scanner OSVScanner 'OSV scanner'; do
  printf '%s 2.47.6\n' "$spelling" > "$WORK/example.txt"
  expect_refusal "osv_spelling_${spelling// /_}" 'example.txt:1: OSV_SCANNER_VERSION literal duplicated' "${SUT[@]}"
done
printf 'OSV_VERSION=2.47.6\n' > "$WORK/example.txt"
expect_refusal osv_short_var 'example.txt:1: OSV_SCANNER_VERSION literal duplicated' "${SUT[@]}"
printf 'ARG OSV_VERSION=2.47.6\n' > "$WORK/example.txt"
expect_refusal osv_arg_var 'example.txt:1: OSV_SCANNER_VERSION literal duplicated' "${SUT[@]}"
printf 'MKDOCS_MATERIAL_VERSION=2.47.6\n' > "$WORK/tools/tool-versions.env"
printf 'Built with Material for MkDocs 2.47.6.\n' > "$WORK/example.txt"
expect_refusal material_for_mkdocs 'example.txt:1: MKDOCS_MATERIAL_VERSION literal duplicated' "${SUT[@]}"
printf 'MKDOCS_VERSION=2.47.6\n' > "$WORK/example.txt"
expect_refusal mkdocs_short_var 'example.txt:1: MKDOCS_MATERIAL_VERSION literal duplicated' "${SUT[@]}"
printf 'material theme 2.47.6\n' > "$WORK/example.txt"
expect_refusal last_word_only 'example.txt:1: MKDOCS_MATERIAL_VERSION literal duplicated' "${SUT[@]}"
printf 'clean\n' > "$WORK/example.txt"
printf 'TRIVY_VERSION=2.47.6\n' > "$WORK/tools/tool-versions.env"
printf '2.47.6\n' > "$WORK/.trivy-version"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$WORK" add .trivy-version
expect_refusal trivy_version_file '.trivy-version:1: TRIVY_VERSION literal duplicated' "${SUT[@]}"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$WORK" rm -q -f .trivy-version
CHECKOUT="$WORK/trivy-checkout"
mkdir -p "$CHECKOUT/tools"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$CHECKOUT" init -q
printf 'TRIVY_VERSION=2.47.6\n' > "$CHECKOUT/tools/tool-versions.env"
printf '2.47.6\n' > "$CHECKOUT/version.txt"
GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 git -C "$CHECKOUT" add tools/tool-versions.env version.txt
expect_pass checkout_dir_name bash "$HERE/pin-literals.sh" "$CHECKOUT/tools/tool-versions.env" "$CHECKOUT"
rm -rf "$CHECKOUT"
printf 'FOO__BAR_VERSION=2.47.6\n' > "$WORK/tools/tool-versions.env"
printf '{"version": "v2.47.6"}\n' > "$WORK/example.txt"
expect_pass empty_word_dropped "${SUT[@]}"
printf 'clean\n' > "$WORK/example.txt"
printf 'TOOL_PIN=2.47.6\n' > "$WORK/tools/tool-versions.env"
expect_status unsuffixed_version_pin 1 'version pin TOOL_PIN must end with _VERSION' "${SUT[@]}"
printf '_VERSION=2.47.6\n' > "$WORK/tools/tool-versions.env"
expect_status nameless_version_pin 1 'version pin _VERSION must name a tool before _VERSION' "${SUT[@]}"
printf '___VERSION=2.47.6\n' > "$WORK/tools/tool-versions.env"
expect_status underscore_only_version_pin 1 'version pin ___VERSION must name a tool before _VERSION' "${SUT[@]}"
printf 'ARCHIVE_SHA256=0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef\n' > "$WORK/tools/tool-versions.env"
printf 'sum=90123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef.\n' > "$WORK/example.txt"
expect_refusal bare_digest 'example.txt:1: ARCHIVE_SHA256 literal duplicated' "${SUT[@]}"
printf 'clean\n' > "$WORK/example.txt"
printf 'TOOL_VERSION="2.47.6"\n' > "$WORK/tools/tool-versions.env"
expect_refusal quoted_value 'unsupported pin value for TOOL_VERSION' "${SUT[@]}"
printf 'TOOL_VERSION=2.47.6 # note\n' > "$WORK/tools/tool-versions.env"
expect_refusal trailing_comment 'unsupported pin value for TOOL_VERSION' "${SUT[@]}"
: > "$WORK/tools/tool-versions.env"
expect_refusal empty 'pin file' "${SUT[@]}"
expect_pass repository bash "$HERE/pin-literals.sh"
echo 'pin-literals: all planted cases pass'
