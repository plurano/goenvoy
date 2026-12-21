#!/usr/bin/env bash
# Why: run the strict docs build when Docker is available and name a local skip otherwise.
set -euo pipefail

ROOT="$(cd "${BASH_SOURCE[0]%/*}/.." && pwd)"
docker_bin=""

# handle_unavailable_docker fails when DOCS_SITE_REQUIRED=1 and otherwise prints the named skip and exits 0.
handle_unavailable_docker() {
	if [[ "${DOCS_SITE_REQUIRED:-0}" == "1" ]]; then
		printf '%s\n' 'docs-site-check: Docker unavailable and DOCS_SITE_REQUIRED=1' >&2
		exit 1
	fi
	printf '%s\n' 'docs-site-check: skipped, no Docker daemon; CI docs.yml runs the strict MkDocs build' >&2
	exit 0
}

docker_name="${DOCKER_BIN:-docker}"
if [[ "$docker_name" == */* ]]; then
	if [[ -x "$docker_name" ]]; then
		docker_bin="$docker_name"
	fi
elif command -v "$docker_name" >/dev/null; then
	docker_bin="$(command -v "$docker_name")"
fi

if [[ -n "$docker_bin" && "$docker_bin" != /* ]]; then
	docker_bin="$PWD/$docker_bin"
fi

if [[ -z "$docker_bin" ]]; then
	handle_unavailable_docker
fi

if ! command -v timeout >/dev/null; then
	printf '%s\n' 'docs-site-check: timeout(1) not found; install coreutils to run the strict MkDocs build' >&2
	exit 1
fi

if ! timeout 30 "$docker_bin" info >/dev/null 2>&1; then
	handle_unavailable_docker
fi

# Why: mkdocs-build.sh accepts only an executable DOCKER_BIN path, so pass the resolved one.
export DOCKER_BIN="$docker_bin"
cd "$ROOT"
exec timeout 600 bash scripts/ci/mkdocs-build.sh "$@"
