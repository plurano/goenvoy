# AGENTS — metadata/music/lastfm

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://www.last.fm/api>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-music-lastfm.md](../../../docs/upstream/metadata-music-lastfm.md)

## Auth model

API key passed as `api_key` query parameter together with `method` against `ws.audioscrobbler.com/2.0/`.

- Transport errors (`http.Client.Do`), response read/decode errors: fixed text, class word `canceled`, `deadline`, `timeout`, `connection failed`, `protocol error`.
  - Kept: context cancel; context, OS deadline; EOF, unexpected EOF; errno match (`ECONNREFUSED`, `ECONNRESET`, `EHOSTUNREACH`, `ENETUNREACH`, `ETIMEDOUT`); rebuilt DNS, dial, syscall errors (bools, fixed text only); first net.Error `Timeout`, `Temporary` answers.
  - Classifier: traversal max 64 causes; foreign method panic -> `recover`, `connection failed`, no causes.
