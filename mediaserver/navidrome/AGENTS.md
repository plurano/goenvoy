# AGENTS — mediaserver/navidrome

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://www.navidrome.org/docs/developers/subsonic-api/>
- Last verified: 2026-11-10
- Details: [docs/upstream/mediaserver-navidrome.md](../../docs/upstream/mediaserver-navidrome.md)

## Auth model

Subsonic-style token auth: `u`, `t` = md5(password+salt), `s` = salt, `v`, `c`, `f=json` query params on every request.

- Transport errors (`http.Client.Do`), response read/decode errors: fixed text, class word `canceled`, `deadline`, `timeout`, `connection failed`, `protocol error`.
  - `errors.Is` matches any value identical to any visited node, plus `syscall.Errno.Is` aliases of visited errnos.
  - Private matcher hides foreign nodes from formatting, `Unwrap` and `errors.As`. Public causes may retain `context.Canceled`, `io.EOF`, platform-defined errnos and nested `os.ErrDeadlineExceeded`. TLS trust errors via `errors.As`: rebuilt verification wrapper and x509 values, defined reason only, no server text or certificate contents.
  - Decode causes via `errors.As`: rebuilt `*json.SyntaxError` keeps `Offset`. `*json.UnmarshalTypeError` keeps `Offset`, `Type`, exact `Value` only (`bool`, `number`, `string`, `array`, `object`, `null`). Other values, `Struct`, `Field` empty. `*json.UnmarshalFieldError` and `*json.InvalidUnmarshalError` keep only `Type`. Keep `Type` by default. Nil or non-runtime implementation, unnamed struct in type tree, or walk beyond 64 nodes -> decoder destination type. Stop at named types and interfaces. Preserve typed nil JSON matches and first platform-defined errno via `As` only.
  - Complete walk allows custom `Is` matches even after flag panic. First matches for `net.Error`, `Timeout` and `Temporary` stay independent across request, read and decode errors.
  - Response body closed on return. Close errors discarded.
  - Custom `As` projections get independent bounded walks. Projected network causes add no request `Is` matches.
  - Cyclic or over-bound walk skips foreign methods after traversal. Flags only from visited standard leaves (errno, DNS, OS or context deadline).
  - Rebuilt dial and syscall errors keep visited branch matches (safe errnos, OS deadline) independently of immediate timeout answers. Rebuilt DNS errors keep own flags and branch-local context deadline.
  - Extracted dial and syscall errors exclude context deadline and unrelated siblings. Dial keeps immediate `Temporary` answer on complete walks.
  - `Unwrap() error` returns nil, sole cause or join. Visited errnos in walk order before `Is`-only matches. Each traversal visits at most 64 nodes.
  - Typed nils retain safe methods. Guard nil `Unwrap`, flags and ancestor flags after dropped nil. Panic -> identity only. Other foreign method panic -> `connection failed`, no public causes.

## Known quirks

- md5: Subsonic protocol requires it; `crypto/md5` call carries `//nolint:gosec` justification.
