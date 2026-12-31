# Contributing

## Conventional commits

All commits and PR titles MUST follow [Conventional Commits](https://www.conventionalcommits.org/):

```text
<type>(<scope>): <subject>

[optional body]

[optional footer(s)]
```

**Types**: `feat`, `fix`, `chore`, `docs`, `refactor`, `test`, `perf`, `build`, `ci`, `revert`.

**Scopes** are module paths: `feat(arr/sonarr):`, `fix(metadata/video/tmdb):`, `chore(tools):`.

## Breaking changes

Append `!` to type and add a `BREAKING CHANGE:` footer plus a `Migration:` block with before/after Go snippets:

```text
feat(arr/sonarr)!: rename GetSeries to ListSeries

BREAKING CHANGE: GetSeries is now ListSeries to match upstream terminology.

Migration:
  // before
  series, err := client.GetSeries(ctx)
  // after
  series, err := client.ListSeries(ctx)
```

The `Migration:` block is **required** for breaking changes. CI (`apidiff`) fails without it.

A breaking subject makes release-please raise the module to its next major version, and Go accepts that only for a module path ending in the same `/vN`. The `PR body` check therefore refuses a `!` title unless every changed module can take it. To ship the change without a new major version, keep the `!` title and put the released subject, without `!`, in the pull request text. The check is stricter than release-please: in that text, a `!` before a colon or `#` counts as breaking anywhere, and so do the words `BREAKING CHANGE` below the first line.

```text
BEGIN_COMMIT_OVERRIDE
fix(mediaserver/jellyfin): keep the Quick Connect secret out of errors
END_COMMIT_OVERRIDE
```

## Review

goenvoy has a single maintainer and no review bot. Pull requests merge once the required checks pass and need no approving review; the `praetor-main-protection` ruleset requires zero approvals, signed commits and linear history. This holds until a second maintainer joins.

## CI gates (per module)

Every PR runs per module in a matrix:

- `golangci-lint run` — 30+ linters (see `.golangci.yml`)
- `gosec` — SARIF to code-scanning
- `govulncheck`
- `go test -race -count=1` — ≥70% coverage per module
- `apidiff` vs the previous `<module>/vX.Y.Z` tag

And repo-wide:

- Conventional-Commits PR title
- CodeQL (`security-extended,security-and-quality`)
- OSSF Scorecard

## Local development

Set up a workspace so direct `go` commands can work across sibling modules.

```bash
go work init && find . -name 'go.mod' -not -path './.workingdir/*' -exec dirname {} \; | xargs go work use
```

Run the full local CI gate:

```bash
make ci-all
```

Run checks for one module from its directory:

```bash
cd arr/sonarr
golangci-lint run --timeout=5m &&
  gosec -exclude-generated -exclude-dir=testdata ./... &&
  govulncheck ./... &&
  go mod tidy -diff &&
  go test -race -count=1 -timeout=5m -coverprofile=coverage.out -covermode=atomic ./... &&
  go build ./...
```

Go commands run by `make` targets and CI build each module standalone against the versions pinned in that module's `go.mod`; CI has no `go.work`. A `go.work` affects direct `go` commands, which you can use to test changes across sibling modules (for example, `arr` with `arr/sonarr`) before release.

See `Makefile` for `test-all`, `lint-all`, `vuln-all`, `gosec-all`, `ci-all`, `fmt-all`, `tidy-all`.

## Adding a new service

Use the Claude Code skill **`/add-service-client`** or follow the manual steps:

1. Create `<category>/<service>/` (e.g. `downloadclient/aria2/`).
2. `go mod init github.com/golusoris/goenvoy/downloadclient/aria2`.
3. Standard files:
   - `doc.go` — package doc comment.
   - `types.go` — request/response types.
   - `<service>.go` — `New` + methods.
   - `<service>_test.go` — `httptest`-based table-driven tests.
   - `example_test.go` — runnable godoc example.
   - `AGENTS.md` — auth model, pagination style, pinned doc URL.
4. Add the module to `go.work`.
5. `cd <category>/<service> && make -f ../../Makefile ci`.

## Code style

- **Pure stdlib.** `depguard` in `.golangci.yml` blocks external imports. See ADR-0001.
- **Functional options.** `Option` type + `With*` constructors.
- **Context propagation.** Every I/O method takes `context.Context` first.
- **Error types.** Each module defines an `APIError` implementing `error`.
- **Tests.** `httptest.NewServer` only — never hit live APIs.
- **Godoc.** All exported identifiers carry a doc comment ending in a period.

## Pre-commit hooks

```bash
pre-commit install
```

Hooks: `gofumpt`, `golangci-lint`, `gitleaks`, conventional-commit check.

## License

By contributing, you agree that your contributions will be licensed under the [MIT License](LICENSE).
