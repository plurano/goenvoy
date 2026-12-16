# AGENTS — metadata/video/omdb

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://www.omdbapi.com/>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-video-omdb.md](../../../docs/upstream/metadata-video-omdb.md)

## Auth model

API key passed as `apikey` query parameter.

## Known quirks

- Transport errors (`http.Client.Do`), response read/decode errors: fixed text, class word `canceled`, `deadline`, `timeout`, `connection failed`, `protocol error`.
  - Kept: context cancel; context, OS deadline; EOF, unexpected EOF; errno match (`ECONNREFUSED`, `ECONNRESET`, `EHOSTUNREACH`, `ENETUNREACH`, `ETIMEDOUT`); first `net.Error` timeout and temporary flags, falling back to `Timeout` alone.
  - Rebuilt dial and syscall errors use their own bounded causes (listed errno, OS deadline or timeout flag). DNS flags stay separately reachable. All text is fixed.
  - `Unwrap() error` returns nil, sole cause or fixed-order join. Each traversal visits at most 64 nodes.
  - Classifier: foreign method panic -> `recover`, `connection failed`, no causes.
- Returns HTTP 200 with `{"Response":"False","Error":"..."}` on lookup misses; client surfaces it as `APIError`.
