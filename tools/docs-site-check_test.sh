#!/usr/bin/env bash
# Why: prove docs-site-check skips safely and rejects a broken docs link in a strict build.
set -euo pipefail

HERE="$(cd "${BASH_SOURCE[0]%/*}" && pwd)"
ROOT="$(cd "$HERE/.." && pwd)"
# shellcheck source=tools/testlib.sh disable=SC1091
. "$HERE/testlib.sh"
# Why: CI requires the real build; skip cases must run in optional mode.
required="${DOCS_SITE_REQUIRED:-0}"
unset DOCS_SITE_REQUIRED
bash_bin="$(command -v bash)"

WORK="$(timeout 30 mktemp -d)"
trap 'timeout 30 rm -rf -- "$WORK"' EXIT
NO_DOCKER="$WORK/no-docker"
FAKE_DOCKER="$WORK/fake-docker"
timeout 30 mkdir -p "$NO_DOCKER"
timeout_bin="$(command -v timeout)"
timeout 30 ln -s "$timeout_bin" "$NO_DOCKER/timeout"

expect_status 'missing Docker is a named skip' 0 'skipped, no Docker daemon' \
	timeout 30 env PATH="$NO_DOCKER" DOCKER_BIN="$WORK/not-executable" \
		"$(command -v bash)" "$HERE/docs-site-check.sh"

expect_status 'required Docker turns missing Docker into failure' 1 'DOCS_SITE_REQUIRED=1' \
	timeout 30 env PATH="$NO_DOCKER" DOCKER_BIN="$WORK/not-executable" DOCS_SITE_REQUIRED=1 \
		"$bash_bin" "$HERE/docs-site-check.sh"

NO_TIMEOUT="$WORK/no-timeout"
timeout 30 mkdir -p "$NO_TIMEOUT"
printf '%s\n' '#!/usr/bin/env bash' 'exit 0' >"$NO_TIMEOUT/fakedocker"
timeout 30 chmod +x "$NO_TIMEOUT/fakedocker"
expect_status 'missing timeout is a named failure' 1 'timeout(1) not found' \
	timeout 30 env PATH="$NO_TIMEOUT" DOCKER_BIN="$NO_TIMEOUT/fakedocker" \
		"$bash_bin" "$HERE/docs-site-check.sh"

NO_DOCKER_NO_TIMEOUT="$WORK/no-docker-no-timeout"
timeout 30 mkdir -p "$NO_DOCKER_NO_TIMEOUT"
expect_status 'missing Docker skips before missing timeout' 0 'skipped, no Docker daemon' \
	timeout 30 env -u DOCKER_BIN PATH="$NO_DOCKER_NO_TIMEOUT" \
		"$bash_bin" "$HERE/docs-site-check.sh"

printf '%s\n' '#!/usr/bin/env bash' 'exit 1' >"$FAKE_DOCKER"
timeout 30 chmod +x "$FAKE_DOCKER"
# Why: mkdocs-build.sh needs an executable DOCKER_BIN path; a bare name must reach it resolved, so the fake sees "run".
BARE_DIR="$WORK/bare-docker"
timeout 30 mkdir -p "$BARE_DIR"
# shellcheck disable=SC2016 # Why: the fake script text expands its own arguments when it runs.
printf '%s\n' '#!/usr/bin/env bash' 'printf "%s\n" "$1" >>"${0%/*}/calls"' 'exit 0' >"$BARE_DIR/fakedocker"
timeout 30 chmod +x "$BARE_DIR/fakedocker"
# Why: the fake builds no site, so the build must fail; the call log shows whether the fake ran.
expect_refusal 'a fake docker build without a site fails' 'produced no index.html' \
	timeout 60 env PATH="$BARE_DIR:$PATH" DOCKER_BIN=fakedocker bash "$HERE/docs-site-check.sh"
expect_pass 'a bare DOCKER_BIN name reaches the build resolved' timeout 30 grep -qx run "$BARE_DIR/calls"

# Why: a relative Docker path must stay valid after the wrapper changes directories.
RELATIVE_DIR="$WORK/relative-docker"
timeout 30 mkdir -p "$RELATIVE_DIR"
# shellcheck disable=SC2016 # Why: the fake script text expands its own arguments when it runs.
printf '%s\n' '#!/usr/bin/env bash' 'printf "%s\n" "$1" >>"${0%/*}/calls"' 'exit 0' >"$RELATIVE_DIR/fakedocker"
timeout 30 chmod +x "$RELATIVE_DIR/fakedocker"
expect_refusal 'a relative DOCKER_BIN path reaches the build resolved' 'produced no index.html' \
	timeout 60 env -C "$RELATIVE_DIR" DOCKER_BIN=./fakedocker bash "$HERE/docs-site-check.sh"
expect_pass 'a relative DOCKER_BIN path reaches the build resolved' timeout 30 grep -qx run "$RELATIVE_DIR/calls"

expect_status 'unresponsive Docker is a named skip' 0 'skipped, no Docker daemon' \
	timeout 30 env DOCKER_BIN="$FAKE_DOCKER" \
		"$bash_bin" "$HERE/docs-site-check.sh"

# Why: command-line variables beat ?= and keep the dry run from resolving the praetor engine.
if ! verify_output="$(timeout 120 env -u MAKEFLAGS -u MAKELEVEL make -n -C "$ROOT" PRAETORCTL=praetorctl verify-all 2>&1)"; then
	printf '%s\n' 'FAIL make -n verify-all failed' "$verify_output" >&2
	exit 1
fi
# Why: match the recipe line, not the bare name, which can occur in a checkout path.
case "$verify_output" in
	*"bash tools/docs-site-check.sh"*) ;;
	*) printf '%s\n' 'FAIL verify-all includes docs-site-check' "$verify_output" >&2; exit 1 ;;
esac
printf '%s\n' 'ok   verify-all includes docs-site-check'

# shellcheck disable=SC2016 # Why: $(MAKE) is the literal Makefile text the sed pattern deletes.
timeout 30 sed '\|@$(MAKE) --no-print-directory docs-site-check|d' "$ROOT/Makefile" >"$WORK/Makefile.no-docs-site-check"
if ! without_check="$(timeout 120 env -u MAKEFLAGS -u MAKELEVEL make -n -C "$ROOT" -f "$WORK/Makefile.no-docs-site-check" PRAETORCTL=praetorctl verify-all 2>&1)"; then
	printf '%s\n' 'FAIL make -n verify-all without docs-site-check failed' "$without_check" >&2
	exit 1
fi
case "$without_check" in
	*"bash tools/docs-site-check.sh"*) printf '%s\n' 'FAIL removing verify-all wiring leaves docs-site-check' "$without_check" >&2; exit 1 ;;
	*) printf '%s\n' 'ok   removing verify-all wiring removes docs-site-check' ;;
esac

resolved=""
docker_name="${DOCKER_BIN:-docker}"
if [[ "$docker_name" == */* ]]; then
	if [[ -x "$docker_name" ]]; then
		resolved="$docker_name"
	fi
elif command -v "$docker_name" >/dev/null; then
	resolved="$(command -v "$docker_name")"
fi
if [[ -z "$resolved" ]] || ! timeout 30 "$resolved" info >/dev/null 2>&1; then
	if [[ "$required" == "1" ]]; then
		printf '%s\n' 'FAIL real-build cases: no Docker daemon and DOCS_SITE_REQUIRED=1' >&2
		exit 1
	fi
	printf '%s\n' 'skip real-build cases: no Docker daemon'
	exit 0
fi

FIXTURE="$WORK/fixture"
timeout 30 mkdir -p "$FIXTURE"
timeout 30 cp "$ROOT/mkdocs.yml" "$FIXTURE/mkdocs.yml"
timeout 30 cp -R "$ROOT/docs" "$FIXTURE/docs"
# Why: require the fixture wrapper to fail if Docker becomes unavailable after the real-build probe.
expect_pass 'fixture docs build passes strict MkDocs' \
	timeout 600 env DOCS_SITE_REQUIRED=1 bash "$HERE/docs-site-check.sh" --root "$FIXTURE"
printf '%s\n' 'See [m](../metadata/AGENTS.md).' >>"$FIXTURE/docs/index.md"
expect_refusal 'relative link outside docs is rejected' 'not found among documentation files' \
	timeout 600 env DOCS_SITE_REQUIRED=1 bash "$HERE/docs-site-check.sh" --root "$FIXTURE"

printf '%s\n' 'docs-site-check_test: all planted cases pass'
