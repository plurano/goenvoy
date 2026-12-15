# AGENTS — metadata/music/deezer

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://developers.deezer.com/api>
- Last verified: 2026-04-15
- Details: [docs/upstream/metadata-music-deezer.md](../../../docs/upstream/metadata-music-deezer.md)

## Auth model

Public endpoints: no auth. User-specific endpoints: OAuth2 access token as `access_token` query parameter (set via `NewWithToken`).

- Transport errors (`http.Client.Do`), response read/decode errors: fixed text, class word `canceled`, `deadline`, `timeout`, `connection failed`, `protocol error`.
  - Kept: context cancel; context, OS deadline; EOF, unexpected EOF; errno match (`ECONNREFUSED`, `ECONNRESET`, `EHOSTUNREACH`, `ENETUNREACH`, `ETIMEDOUT`); rebuilt DNS, dial, syscall errors (bools, fixed text only); first net.Error `Timeout`, `Temporary` answers.
  - Classifier: traversal max 64 causes; foreign method panic -> `recover`, `connection failed`, no causes.
