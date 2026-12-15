# AGENTS — metadata/game/mobygames

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://www.mobygames.com/info/api>
- Last verified: 2026-04-15
- Details: [docs/upstream/metadata-game-mobygames.md](../../../docs/upstream/metadata-game-mobygames.md)

## Auth model

API key passed as `api_key` query parameter.

- Transport errors (`http.Client.Do`), response read/decode errors: fixed text, class word `canceled`, `deadline`, `timeout`, `connection failed`, `protocol error`.
  - Kept: context cancel; context, OS deadline; EOF, unexpected EOF; errno match (`ECONNREFUSED`, `ECONNRESET`, `EHOSTUNREACH`, `ENETUNREACH`, `ETIMEDOUT`); rebuilt DNS, dial, syscall errors (bools, fixed text only); first net.Error `Timeout`, `Temporary` answers.
  - Classifier: traversal max 64 causes; foreign method panic -> `recover`, `connection failed`, no causes.
