# AGENTS — metadata/music/audiodb

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://www.theaudiodb.com/free_music_api>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-music-audiodb.md](../../../docs/upstream/metadata-music-audiodb.md)

## Auth model

API key is embedded in the URL path (`/api/v1/json/<key>/<endpoint>`).

- Transport errors (`http.Client.Do`), response read/decode errors: fixed text, class word `canceled`, `deadline`, `timeout`, `connection failed`, `protocol error`.
  - Kept: context cancel; context, OS deadline; EOF, unexpected EOF; errno match (`ECONNREFUSED`, `ECONNRESET`, `EHOSTUNREACH`, `ENETUNREACH`, `ETIMEDOUT`); first `net.Error` timeout and temporary flags, falling back to `Timeout` alone.
  - Rebuilt dial and syscall errors with own bounded causes (listed errno, OS deadline, timeout flag). DNS flags separately reachable. Fixed text.
  - Extracted dial and syscall errors without context deadline or sibling causes. Dial without original `Temporary` answer. Request error with context deadline, `Temporary` answer and all matched listed errnos.
  - `Unwrap() error` returns nil, sole cause or fixed-order join. Each traversal visits at most 64 nodes.
  - Classifier: foreign method panic -> `recover`, `connection failed`, no causes.
