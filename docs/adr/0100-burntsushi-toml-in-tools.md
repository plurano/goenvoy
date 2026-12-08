# ADR-0100 — Read `osv-scanner.toml` with `github.com/BurntSushi/toml`

* Status: Proposed
* Date: 2026-12-08
* Deciders: @lusoris
* Amends: ADR-0001, for the `tools/go` module only

## Context

`tools/go/lintexceptions` lists dated exceptions that expire within 14
days (`make lint-exceptions`, run by `.github/workflows/ci.yml`). One of
its inputs is `tools/go/osv-scanner.toml`, the config that
`tools/osv-scan.sh` hands to OSV Scanner. `leadtime.go` reads that file
with about 280 lines of hand-written TOML scanning, `OSVEntries` through
`osvDecodeBasicEscape`.

Review of PR 428 found three places where that scanner and TOML
disagreed:

* Go's `strconv.Unquote` accepted escapes that TOML forbids.
* Lines inside a multiline string were read as fields, so reason text
  could raise a false duplicate-expiry error.
* Reaching the scan limit was read as an unclosed string, so a long
  single-line string hid the expiry after it.

Each was fixed by hand. Each fix re-implemented one more part of the
TOML grammar, and nothing keeps the next part from going wrong the same
way.

The program that consumes the file, OSV Scanner, decodes it with
`github.com/BurntSushi/toml`. At the pinned version
(`OSV_SCANNER_VERSION=2.7.1` in `tools/tool-versions.env`) its `go.mod`
requires `github.com/BurntSushi/toml v1.6.0`, and
`internal/config/manager.go` calls `toml.DecodeFile`, then refuses
unknown keys through `MetaData.Undecoded`.

ADR-0001 keeps modules on the standard library so that consumers inherit
no dependencies. `tools/go` has no consumers: its `go.mod` header says it
is kept out of the library modules so that consumers never see its
dependencies, and it already requires `go.yaml.in/yaml/v4` for the YAML
inputs of the same report. The `stdlib-only` depguard rule in
`.golangci.yml` still matches every file and denies every `github.com/`
import, and CI has linted `tools/go` with that config since PR 435.

Candidates, checked on 2026-12-08 through the Go module proxy, the GitHub
releases API and `https://api.osv.dev/v1/query`:

| | `github.com/BurntSushi/toml` | `github.com/pelletier/go-toml/v2` |
| --- | --- | --- |
| Version checked | v1.6.0 (2025-12-18) | v2.4.3 (2026-07-05) |
| Licence | MIT (`COPYING`) | MIT (`LICENSE`) |
| Releases | 2 in 2025, none in 2026 | 1 in 2025, 6 in 2026 |
| TOML spec (README) | v1.1.0 | v1.1.0 |
| Dependencies (`go.mod`) | none, `go 1.18` | none, `go 1.21.0` |
| OSV records | none | none |
| Read by OSV Scanner 2.7.1 | yes | no |
| Line of a key | not exported (`keyInfo` in `meta.go`) | `unstable.Parser.Shape` |

## Decision

Replace the hand-written TOML reading in
`tools/go/lintexceptions/leadtime.go` with `github.com/BurntSushi/toml`,
at the version the pinned OSV Scanner requires.

1. Decode with `toml.Decode` into structs that hold the fields the report
   needs, typed as the scanner types them (`internal/config/ignores.go`
   and `overrides.go` at 2.7.1): `IgnoredVulns` (`id`, `effectiveUntil`,
   and the deprecated `ignoreUntil`) and `PackageOverrides` (`name`,
   `effectiveUntil`), with the dates as `time.Time`. The report then
   parses the file exactly as OSV Scanner does. It does not repeat the
   scanner's unknown-key check, which needs every scanner field.
2. Delete the `osv*` scanning functions, and the line-length limit that
   only they needed.
3. Report OSV entries as `tools/go/osv-scanner.toml` plus the rule label,
   without a line number: the library does not export key positions.
4. Allow the import in `tools/go` files only. Exclude those files from the
   `stdlib-only` rule, and add a `tools-go` rule with the same lists plus
   an allow entry for `github.com/BurntSushi/toml`. Both halves matter:
   depguard checks every rule whose `files` match and reports a denial
   from any of them, and in lax mode an allow entry beats a deny entry only
   when its prefix is longer (`importAllowed` in depguard v2.2.1
   `settings.go`). Prove the rule with a planted import in a library
   module, which must stay red.
5. Keep one regression test per PR 428 finding, each failing on
   `leadtime.go` as it stood before that PR:
   * a basic string holding an escape TOML forbids, such as `\a`;
   * an expiry-like line inside a multiline string;
   * a single-line string longer than the old scan limit, followed by an
     expiry.

## Consequences

Positive:

* The TOML grammar lives in the parser OSV Scanner runs, so the report
  accepts exactly the files the scanner accepts.
* About 280 lines of grammar code leave `leadtime.go`, and with them the
  class of review finding they drew.
* Only the library's stable API is used.

Negative:

* `tools/go/go.sum` gains one module.
* The report's Source column loses the line number for OSV entries. The
  Rule column still names the entry by `id` or `name`, and
  `tools/go/osv-scanner.toml` holds no entries today.
* `tools/go/go.mod` and the pinned OSV Scanner can require different
  library versions between updates. Both implement TOML v1.1.0, so a gap
  matters only if one version has a parser bug. Renovate updates both
  (`renovate.json`).

Neutral:

* Library modules are unchanged; depguard still denies the import there.
* ADR-0001 stays in force everywhere outside `tools/go`.

## Alternatives considered

* `github.com/pelletier/go-toml/v2`: same licence, spec and dependency
  count, more releases, and `unstable.Parser.Shape` would keep the line
  numbers. Rejected because it is not the parser OSV Scanner runs, so
  agreement would rest on two implementations of the spec, and because
  the line lookup lives in a package without a compatibility promise
  (`unstable/doc.go`).
* Keep the hand-written reader and add spec-conformance tests. Rejected:
  three spec errors in one review show the grammar itself is the risk,
  and tests would chase the spec one case at a time.
* Restrict the file to a TOML subset and refuse the rest. Rejected: every
  refusal rule is more grammar knowledge kept by hand.
