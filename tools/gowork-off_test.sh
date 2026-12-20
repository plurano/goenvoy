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
  timeout 120 env -u MAKEFLAGS -u MAKEOVERRIDES -u MFLAGS -u MAKELEVEL \
  GOWORK="$WORKFILE" GOTOOLCHAIN=local GOFLAGS= GOPROXY=off \
  make --no-print-directory -s -C "$ROOT" gowork-probe

expect_output 'Makefile disables a local go.work under make -e' off \
  timeout 120 env -u MAKEFLAGS -u MAKEOVERRIDES -u MFLAGS -u MAKELEVEL \
  GOWORK="$WORKFILE" GOTOOLCHAIN=local GOFLAGS= GOPROXY=off \
  make -e --no-print-directory -s -C "$ROOT" gowork-probe

expect_output 'Makefile disables a command-line GOWORK assignment' off \
  timeout 120 env -u MAKEFLAGS -u MAKEOVERRIDES -u MFLAGS -u MAKELEVEL \
  GOTOOLCHAIN=local GOFLAGS= GOPROXY=off \
  make --no-print-directory -s -C "$ROOT" GOWORK="$WORKFILE" gowork-probe

timeout 120 sed '/^override export GOWORK := off$/d' "$ROOT/Makefile" >"$WORK/Makefile"
expect_output 'removing the Makefile override exposes the planted go.work' "$WORKFILE" \
  timeout 120 env -u MAKEFLAGS -u MAKEOVERRIDES -u MFLAGS -u MAKELEVEL \
  GOWORK="$WORKFILE" GOTOOLCHAIN=local GOFLAGS= GOPROXY=off \
  make --no-print-directory -s -C "$ROOT" -f "$WORK/Makefile" gowork-probe

# Why: without override, make -e lets the environment value beat the Makefile assignment.
timeout 120 sed 's/^override export GOWORK := off$/export GOWORK := off/' "$ROOT/Makefile" >"$WORK/Makefile.no-override"
expect_output 'export without override exposes the planted go.work under make -e' "$WORKFILE" \
  timeout 120 env -u MAKEFLAGS -u MAKEOVERRIDES -u MFLAGS -u MAKELEVEL \
  GOWORK="$WORKFILE" GOTOOLCHAIN=local GOFLAGS= GOPROXY=off \
  make -e --no-print-directory -s -C "$ROOT" -f "$WORK/Makefile.no-override" gowork-probe

echo 'gowork-off_test: all planted cases pass'
