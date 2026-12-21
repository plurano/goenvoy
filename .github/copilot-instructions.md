<!-- markdownlint-disable MD013 MD041 -->
<!-- Compiled automatically by praetorctl compile-context from AGENTS.md. DO NOT EDIT DIRECTLY. -->

<!-- markdownlint-capture -->
<!-- markdownlint-disable MD013 -->
# plurano/goenvoy Agent Operating Harness

Before concluding any turn:

```bash
make verify-all
```

`make verify-all` = repository-owned gate; adoption kept it unread + unexecuted. Steps live in `Makefile`: read there, never restate. Footer commands = project markers only.
Pass = exit 0. Signed Ed25519 Exit-0 receipt only from `praetorctl gate run`; report no receipt it did not mint. Fail -> SARIF diagnostic distillation (<= 1500 tokens).

## Core Directives & Invariants

Adopted check = coverage state + catalog path; else audit scanner; else `unknown`. Gates = (repository-owned `make verify-all` (unread) + repository-owned `lefthook.yml` (unread)); edits not reflected. Adopted-check cells credit generated gates only.

| Invariant | Rule | Adopted check | On fail |
| :--- | :--- | :--- | :--- |
| **HISS-01** control flow | recursion prohibited; call graph = DAG; Go, C/C++: zero `goto` | `praetorctl audit` HISS scan: Go `goto`, recursion + plain-function call cycles; Rust, Python direct recursion; C `goto` | advisory |
| **HISS-02** loops, I/O | scalar upper bound on every loop; explicit deadline on every I/O call; Go: I/O takes `context.Context` deadline | `praetorctl audit` HISS scan: unbounded loop shapes in Go, C, Rust, Python; I/O deadlines unchecked | advisory |
| **HISS-03** memory | Go, Rust, C/C++: zero heap allocation in hot simulation/tick loops | unknown | advisory |
| **HISS-04** complexity | McCabe cyclomatic <= 10, cognitive <= 12, statements <= 45; func LOC <= 60 (audit ceiling) | `praetorctl audit` HISS scan: function length only; other caps need repository linter | advisory |
| **HISS-05** scoping | declare every identifier in smallest lexical scope serving it | unknown | advisory |
| **HISS-06** concurrency | explicit scalar upper bound on every worker pool + concurrent fan-out | unknown | advisory |
| **HISS-07** errors | every error handled or wrapped with context; Go: zero unchecked `error` return; Rust: zero `.unwrap()` / `.expect()` outside tests | `praetorctl audit` HISS scan: partial in Go, Rust, Python | advisory |
| **HISS-08** determinism | zero dynamic code execution (`eval` / `exec`); C/C++: zero banned libc (`gets` / `strcpy` / `sprintf`); a process signal's target is bounded above 1 (`killpg`, `kill(-pid)`, Go `syscall.Kill`) | `praetorctl audit` HISS scan: C banned calls, Python `eval` / `exec`, Go `syscall.Kill` / `unix.Kill` | advisory |
| **HISS-09** reference safety | Go, Rust: `// SAFETY:` proof before every `unsafe` block | `praetorctl audit` HISS scan: Go, Rust `unsafe` without proof; C, Python unchecked | advisory |
| **HISS-10** warnings | zero warnings: compiler, linter, format sweeps | unknown | advisory |
| **HISS-11** supply chain | pinned lockfiles; zero floating tags; signed provenance | unknown | advisory |
| **HISS-12** secrets | zero credentials in Git history | unknown | advisory |
| **HISS-13** debt ratchet | recorded infractions never grow vs committed baseline | `praetorctl audit` ratchet vs `.standards-baseline.json` | advisory |
| **HISS-14** append-only ABI | public API append-only; breaking change = `!` subject + `Migration:` footer | unknown | advisory |
| **HISS-15** 3D testing | positive + negative + boundary tests, every public interface | unknown | advisory |
| **HISS-16** context integrity | single canonical `AGENTS.md`; vendor files compiled via `praetorctl compile-context` | unknown | advisory |
| **HISS-17** state ledger | turn start `praetorctl state status`; turn end `praetorctl state sync .` | unknown | advisory |
| **HISS-18** CI efficiency | diff-aware gating via `praetorctl ci filter` | unknown | advisory |
| **HISS-19** reuse before writing | one behavior = one implementation; extend or call existing code | unknown | advisory |
| **HISS-20** replayable evidence | every enforcement claim backed by fixtures replayed both directions | unknown | advisory |
| **HISS-21** platform neutrality | gates, hooks, emitted templates run on Linux, macOS, Windows, or skip with stated reason | unknown | advisory |

## Operational Rules

1. **Act on verified state.** Read source files, run real commands before hypothesis or edit. Never guess flag names, library signatures, repo configuration from memory.

2. **Lead with output.** Direct answers, diffs, commands. No filler preamble, no "Based on", no restatement, no chatter.

3. **Context transpiler first.** Never edit `CLAUDE.md`, `.cursor/rules/hiss-invariants.mdc`, `.github/copilot-instructions.md`, `.windsurfrules`, `.gemini/GEMINI.md`, `.codex/rules.md` manually. All agent instruction updates -> `AGENTS.md`, then:

   ```bash
   praetorctl compile-context
   ```

   - `AGENTS.md` = agent-only text -> caveman (internal register). `praetorctl compile-context --verify` + `praetorctl audit` run caveman lint; findings fail gate; no opt-out. Check first: `praetorctl caveman check --kind=context AGENTS.md`.

4. **SARIF diagnostic distillation.** Compiler/linter errors -> distill to $\le 1,500$ tokens ($< 60$ lines): top 3 root-cause failures with file/line pointers; full SARIF logs -> ephemeral storage.

5. **No evasion.** Never attempt `--no-verify`, `LEFTHOOK=0`, or modifying `.git/hooks`. Adoption installed no hooks here (`lefthook.yml` not praetor-written, or `git-hooks` declined). Adoption adds no server-side `praetorctl` gate run. Scaffolded CI: `.github/workflows/praetor-docs.yml` runs step `Stop on a draft pull request`, `node tools/markdownlint/verify.mjs ${BASE:+--changed-since "$BASE"}`, step `Verify figures`; `.github/workflows/praetor-api.yml` runs step `Stop on a draft pull request`, `go run tools/apicompat/gate/main.go -base="$BASE"`.

6. **Anti-loop interception.** Same AST diff + error category repeats $\ge 3$ times -> halt immediately. Re-evaluate design; no micro-textual retries.

## Text Register

<!-- praetor:register:start -->
Register follows the audience, then the task label of your brief (`register:` in `.standards.yaml`; labels are the router's `target_tasks`).

| Register | Where | Form |
| :--- | :--- | :--- |
| social | forge: issues, PR bodies, review comments, commit bodies | `social-text` skill: BLUF, full sentences, scannable, enough and no more; conventional commit subject unchanged |
| docs | docs/, README, ADR bodies | complete without bloat: newcomer path first, expert reference after; every claim points at a file, command or test; no restated code |
| internal | briefs, agent-to-agent traffic, research fan-outs, workflow returns | `caveman` skill: fragments, no filler, verbatim code/paths/errors; facts, paths, commands, verdict |

- Task rows: social = commit_message_synthesis, waiver_signoff; docs = architecture_synthesis, function_docstrings; every other label and any unlabeled text = internal. Subagent launch brief: `caveman` brief shape with `task:` = routing label.
- Evidence above 58 lines or 1500 tokens leaves the message as a file under `.workingdir/evidence/`; return `evidence: <path> sha256:<12 hex> lines:<n>` and fetch it only when a decision needs it.
- An internal return carries verdict, changed paths, commands run, evidence pointers and open questions, nothing else.
<!-- praetor:register:end -->

## Primary Verification Commands

```bash
# Fast local test suite
# Declared commands only; run them before claiming application verification.
'make' 'verify-all'

# Recompile and verify cross-agent context outputs
praetorctl compile-context --verify

# Audit repository against declared HISS standards
praetorctl audit

# Repository gate; steps live in Makefile
make verify-all
```

<!-- markdownlint-restore -->
<!-- markdownlint-disable MD025 -->
<!-- praetor:harness:end -->

---

# Agent guide — goenvoy

`goenvoy` = multi-module monorepo, pure-stdlib Go HTTP-API clients (arr stack, metadata, download clients, media servers, anime). Module path `github.com/golusoris/goenvoy/<category>/<service>`, tag `<category>/<service>/vX.Y.Z`. Layout: [README.md](../README.md). Full contract: [docs/principles.md](../docs/principles.md). Read per-category `AGENTS.md` for area touched.

## Hard rules

1. Stdlib imports only (ADR-0001); `depguard` enforces. Dependency idea -> ADR first, never a suggestion.
2. Constructor `New(baseURL, apiKey string, opts ...Option) (*Client, error)`, functional options `With*`; exceptions (OAuth2 device code, public-key-only) live in module `AGENTS.md`.
3. Every I/O method: `context.Context` first.
4. Every module: `APIError` (status, message, body) implementing `error`.
5. Every response body closed (`defer resp.Body.Close()`); `bodyclose` enforces.
6. Errors wrap `fmt.Errorf("<module>: <op>: %w", err)`; `wrapcheck` enforces.
7. No secret (API key, bearer, refresh token) in errors, wrapped errors, fixtures.
8. Per module per merged commit: 0 lint, 0 gosec, 0 govulncheck, race green, coverage >= 70%. `//nolint` needs same-line reason.
9. Breaking public API: `Migration:` footer, before/after Go snippets; `apidiff` vs last tag.
10. User input in URL paths -> `url.PathEscape`.
11. Comments: Go doc comment starts with name, ends with period; exported -> required (revive + godot enforce), unexported -> optional. Other comments one-line `// Why:`. No new Markdown docs unless asked.
12. Tests: `httptest` only, never live APIs. New method -> table-driven test + runnable godoc example; upstream bump -> re-record changed endpoints' bodies; mock body = upstream doc/OpenAPI example or scrubbed capture, never invented shape; fault-injection bodies exempt.

## CI gates

Per module: `golangci-lint run` (`.golangci.yml`), `gosec` (SARIF), `govulncheck`, `go test -race -count=1 -cover`, `apidiff`, `go vet`, `go build`. Repo-wide: Conventional Commits PR title, Semgrep, Trivy, gitleaks, OSSF Scorecard.

## Skills, hooks

Skills in `.claude/skills/`: `add-service-client`, `add-service-method`, `bump-module`, `release-module`, `audit-service-docs`.

Hooks (Claude Code) in `.claude/hooks/`; what each blocks or formats: [.claude/hooks/README.md](../.claude/hooks/README.md).

## Questions

- Single session: decision with options, missing context, or hard-to-reverse step without blocking hook -> client structured question tool, recommended option first; never buried in prose. Tool unavailable -> numbered options, recommended first, end turn. Orchestrated session -> orchestrator decision channel.
- No re-ask of question answered this session. Plan approval -> client plan-mode flow, not question tool.

## Per-commit doc-sync

- Module convention, auth, limits or quirks changed (any client work) -> `<module>/AGENTS.md`.
- New module, upstream version bump or upstream API change -> same PR refreshes `docs/upstream/<category>-<service>.md` (`/` in category -> `-`; doc URL, target version, version delta: changelog + OpenAPI entries, breaking changes; `last_verified` only via `/audit-service-docs`) and `<module>/AGENTS.md` (target version, auth, pagination, rate limits, quirks).
- Any client touch -> read both files first (new module: create them); fix disproved assumptions.
- Endpoint variant, auth flow or pagination style picked among options -> options + reason in `<module>/AGENTS.md`.
- No hand edit of `CHANGELOG.md`; release-please notes = Conventional Commit subject; upstream bump subject names old -> new version.
- Bug, audit finding or hypothesis fixed, merged, confirmed or ruled out -> append one line to `.workingdir/STATE.md` same turn (id, status, PR or commit; branch until one exists, PR in later line), never batched to session end, never rewrite file; read it before re-diagnosing. Read-only session -> same line in its return.
- Hardening pass ships full set: code fixes, agent/tooling drift, CI/local-gate parity, upstream-doc refresh, verification summary.
