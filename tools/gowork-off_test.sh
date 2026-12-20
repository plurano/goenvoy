#!/usr/bin/env bash
# Planted cases for Makefile builds ignoring a developer's local go.work.
set -euo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/.." && pwd)"
# shellcheck source=tools/testlib.sh disable=SC1091
. "$HERE/testlib.sh"

WORK="$(mktemp -d)"
trap 'rm -rf -- "$WORK"' EXIT

FIXTURE="$WORK/fixture"
WORKFILE="$FIXTURE/go.work"
mkdir -p "$FIXTURE/m"
printf 'go 1.21\n\nuse ./m\n' >"$WORKFILE"
printf 'module example.invalid/m\n\ngo 1.26.12\n' >"$FIXTURE/m/go.mod"
printf 'package m\n' >"$FIXTURE/m/m.go"

expect_refusal 'planted stale go.work is rejected by Go' 'go.work' \
  timeout 120 env GOWORK="$WORKFILE" GOTOOLCHAIN=local GOFLAGS= GOPROXY=off \
  go -C "$FIXTURE/m" list ./...

expect_output 'Makefile disables a local go.work' off \
  timeout 120 env GOWORK="$WORKFILE" GOTOOLCHAIN=local GOFLAGS= GOPROXY=off \
  make --no-print-directory -s -C "$ROOT" gowork-probe

timeout 120 sed '/^export GOWORK := off$/d' "$ROOT/Makefile" >"$WORK/Makefile"
expect_output 'removing the Makefile override exposes the planted go.work' "$WORKFILE" \
  timeout 120 env GOWORK="$WORKFILE" GOTOOLCHAIN=local GOFLAGS= GOPROXY=off \
  make --no-print-directory -s -C "$ROOT" -f "$WORK/Makefile" gowork-probe

echo 'gowork-off_test: all planted cases pass'
