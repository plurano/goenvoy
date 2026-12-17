# AGENTS — metadata/game/screenscraper

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://www.screenscraper.fr/webapi2.php>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-game-screenscraper.md](../../../docs/upstream/metadata-game-screenscraper.md)

## Auth model

Developer credentials (`devid`, `devpassword`) passed as query parameters; optional user credentials (`ssid`, `sspassword`) raise per-user quotas.

- Transport errors (`http.Client.Do`), response read/decode errors: fixed text, class word `canceled`, `deadline`, `timeout`, `connection failed`, `protocol error`.
  - `errors.Is` matches any value identical to any visited node, plus `syscall.Errno.Is` aliases of visited errnos.
  - Private matcher hides foreign nodes from formatting, `Unwrap` and `errors.As`. Public causes may retain `context.Canceled`, `io.EOF`, selected errnos and nested `os.ErrDeadlineExceeded`.
  - Decode causes via `errors.As`: rebuilt `*json.SyntaxError` keeps `Offset`. `*json.UnmarshalTypeError` keeps `Offset`, `Type`, exact `Value` only (`bool`, `number`, `string`, `array`, `object`, `null`). Other values, `Struct`, `Field` empty. `*json.UnmarshalFieldError` and `*json.InvalidUnmarshalError` keep only `Type`. Keep `Type` by default. Nil or non-runtime implementation, unnamed struct in type tree, or walk beyond 64 nodes -> decoder destination type. Stop at named types. No other decode causes exposed.
  - Complete walk allows custom `Is` matches. Caller's first `net.Error` supplies `Timeout` and `Temporary` flags. Without `net.Error`, match each flag independently. Plain decode failures leave joined close flags reachable.
  - Custom `As` results get independent bounded walks before delegation.
  - Cyclic or over-bound walk skips foreign methods after traversal. Flags only from visited standard leaves (errno, DNS, OS or context deadline).
  - Rebuilt dial and syscall errors keep only own bounded causes (safe errno, OS deadline or timeout flag). Fixed text. DNS flags separately reachable.
  - Extracted dial and syscall errors exclude context deadline and sibling causes. Extracted dial errors omit original `Temporary` answer.
  - `Unwrap() error` returns nil, sole cause or fixed-order join. Each traversal visits at most 64 nodes.
  - Classifier: foreign method panic -> `recover`, `connection failed`, no causes.
- Response body close errors: fixed class, rebuilt causes, bounded `errors.Is` for caller sentinels. Identity before `Unwrap`. Custom `Is` only after complete walk without identity match.
