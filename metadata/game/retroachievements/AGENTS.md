# AGENTS — metadata/game/retroachievements

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://api-docs.retroachievements.org/>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-game-retroachievements.md](../../../docs/upstream/metadata-game-retroachievements.md)

## Auth model

Web API key passed as `y` query parameter.

- Transport errors (`http.Client.Do`), response read/decode errors: fixed text, class word `canceled`, `deadline`, `timeout`, `connection failed`, `protocol error`.
  - Kept: context cancel; context, OS deadline; EOF, unexpected EOF; errno match (`ECONNREFUSED`, `ECONNRESET`, `EHOSTUNREACH`, `ENETUNREACH`, `ETIMEDOUT`); rebuilt DNS, dial, syscall errors (bools, fixed text only); first net.Error `Timeout`, `Temporary` answers.
  - Classifier: traversal max 64 causes; foreign method panic -> `recover`, `connection failed`, no causes.
