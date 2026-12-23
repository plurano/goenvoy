# AGENTS — metadata/game/rawg

> Per-service notes. Read [../../AGENTS.md](../../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://rawg.io/apidocs>
- Last verified: 2026-04-15
- Details: [docs/upstream/metadata-game-rawg.md](../../../docs/upstream/metadata-game-rawg.md)

## Auth model

API key passed as `key` query parameter.

- Transport, response read/decode errors: shared classifier, see [scope](../../AGENTS.md#transport-classifier-scope).
  - Plain read/decode failures leave joined close flags reachable.
- Response body close errors: fixed class, rebuilt causes, bounded `errors.Is` for caller sentinels. Identity before `Unwrap`. Custom `Is` only after complete walk without identity match.

## Pagination

List endpoints take `page` and `page_size` query params.
