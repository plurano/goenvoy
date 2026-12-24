# AGENTS — metadata/music/deezer

> Per-service notes. Read [../../AGENTS.md](../../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://developers.deezer.com/api>
- Last verified: 2026-04-15
- Details: [docs/upstream/metadata-music-deezer.md](../../../docs/upstream/metadata-music-deezer.md)

## Auth model

Public endpoints: no auth. User-specific endpoints: OAuth2 access token as `access_token` query parameter (set via `NewWithToken`).

- Transport, response read/decode errors: shared classifier, see [scope](../../AGENTS.md#transport-classifier-scope).
  - Plain read/decode failures leave joined close flags reachable.
- Response body close errors: fixed class, rebuilt causes, bounded `errors.Is` for caller sentinels. Identity before `Unwrap`. Custom `Is` only after complete walk without identity match.
