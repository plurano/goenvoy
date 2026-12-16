# AGENTS — metadata/game/screenscraper

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://www.screenscraper.fr/webapi2.php>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-game-screenscraper.md](../../../docs/upstream/metadata-game-screenscraper.md)

## Auth model

Developer credentials (`devid`, `devpassword`) passed as query parameters; optional user credentials (`ssid`, `sspassword`) raise per-user quotas.

- Transport errors (`http.Client.Do`), response read/decode errors: fixed text, class word `canceled`, `deadline`, `timeout`, `connection failed`, `protocol error`.
  - Kept: context cancel; context, OS deadline; EOF, unexpected EOF; errno match (`ECONNREFUSED`, `ECONNRESET`, `EHOSTUNREACH`, `ENETUNREACH`, `ETIMEDOUT`); first `net.Error` timeout and temporary flags, falling back to `Timeout` alone.
  - Rebuilt dial and syscall errors with own bounded causes (listed errno, OS deadline, timeout flag). DNS flags separately reachable. Fixed text.
  - Extracted dial and syscall errors without context deadline or sibling causes. Dial without original `Temporary` answer. Request error with context deadline, `Temporary` answer and all matched listed errnos.
  - `Unwrap() error` returns nil, sole cause or fixed-order join. Each traversal visits at most 64 nodes.
  - Classifier: foreign method panic -> `recover`, `connection failed`, no causes.
- Response body close errors: fixed class, rebuilt causes, bounded `errors.Is` for caller sentinels. Identity before `Unwrap`. Custom `Is` only after complete walk without identity match.
