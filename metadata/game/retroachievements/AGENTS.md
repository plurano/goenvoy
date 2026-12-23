# AGENTS — metadata/game/retroachievements

> Per-service notes. Read [../../AGENTS.md](../../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://api-docs.retroachievements.org/>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-game-retroachievements.md](../../../docs/upstream/metadata-game-retroachievements.md)

## Auth model

Web API key passed as `y` query parameter.

- Transport, response read/decode errors: shared classifier, see [scope](../../AGENTS.md#transport-classifier-scope).
  - Plain read/decode failures leave joined close flags reachable.
- Response body close errors: fixed class, rebuilt causes, bounded `errors.Is` for caller sentinels. Identity before `Unwrap`. Custom `Is` only after complete walk without identity match.
