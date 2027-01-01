# ADR-0100 — Established parsers for repository checks

* Status: Accepted
* Date: 2026-12-29
* Deciders: @lusoris
* Amends: [ADR-0001](0001-pure-stdlib.md)

## Context

[ADR-0001](0001-pure-stdlib.md) keeps every client module on the standard
library, so an application that imports a client gets no extra dependencies.

The module `tools/go` is different. It is never published, no client imports
it, and it already pins formatters, security scanners and a YAML parser.

One of its checks looks for `make` targets that the guides name but the
`Makefile` does not define. Its first version read Markdown and shell line by
line. Review found eight wrong results: valid commands reported as errors, and
wrong targets missed in quoted blocks, continued lines and after redirections.

## Decision

Checks in `tools/go` may import an established parser for a format they read.
Two are added, for the package `tools/go/guiderefs` only:

* `github.com/yuin/goldmark` (MIT) reads Markdown.
* `mvdan.cc/sh/v3` (BSD-3-Clause) reads shell commands.

The `depguard` rule in `.golangci.yml` lists both for that package. Every other
file keeps the rule of ADR-0001, and client modules stay free of dependencies.

The rule targets of the `Makefile` come from GNU Make itself: the check runs
`make -pRrnq` and reads the rule database it prints. That needs `make` on the
machine, and no further import.

A further parser needs its own line in that rule and an entry in this record.

## Consequences

* The check follows the Markdown and shell grammar and holds no copy of it.
* Renovate moves both versions with the other tools of this module.
* The tools module downloads more code in CI. Users of the clients see no
  change.

## Alternatives considered

* Fix each of the eight cases by hand. Rejected: every fix adds a piece of a
  parser that already exists and is maintained elsewhere.
* Read the rule lines of the `Makefile` as text. Rejected: review found four
  wrong results, such as a target-specific variable counted as a rule and a
  continued target list that was missed.
* Drop the check. Rejected: a wrong command in a guide would again be found
  only by a reader who tries it.
