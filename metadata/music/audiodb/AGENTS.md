# AGENTS — metadata/music/audiodb

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://www.theaudiodb.com/free_music_api>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-music-audiodb.md](../../../docs/upstream/metadata-music-audiodb.md)

## Auth model

API key is embedded in the URL path (`/api/v1/json/<key>/<endpoint>`).

- Transport errors (`http.Client.Do`), response read/decode errors: fixed text, class word `canceled`, `deadline`, `timeout`, `connection failed`, `protocol error`.
  - Kept: context cancel; context, OS deadline; EOF, unexpected EOF; errno match (`ECONNREFUSED`, `ECONNRESET`, `EHOSTUNREACH`, `ENETUNREACH`, `ETIMEDOUT`); rebuilt DNS, dial, syscall errors (bools, fixed text only); first net.Error `Timeout`, `Temporary` answers.
  - Classifier: traversal max 64 causes; foreign method panic -> `recover`, `connection failed`, no causes.
