# AGENTS — metadata/game/steam

> Per-service notes. Read [../../AGENTS.md](../../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://steamcommunity.com/dev>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-game-steam.md](../../../docs/upstream/metadata-game-steam.md)

## Auth model

Store endpoints open; Web API endpoints take Steam Web API key as `key` query parameter.

- Transport, response read/decode errors: shared classifier, see [scope](../../AGENTS.md#transport-classifier-scope).
  - Plain read/decode failures leave joined close flags reachable.
- Response body close errors: fixed class, rebuilt causes, bounded `errors.Is` for caller sentinels. Identity before `Unwrap`. Custom `Is` only after complete walk without identity match.
