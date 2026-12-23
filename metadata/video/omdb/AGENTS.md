# AGENTS — metadata/video/omdb

> Per-service notes. Read [../../AGENTS.md](../../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://www.omdbapi.com/>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-video-omdb.md](../../../docs/upstream/metadata-video-omdb.md)

## Auth model

API key passed as `apikey` query parameter.

## Known quirks

- BaseClient (metadata v1.4.5): direct `ErrResponseTooLarge` wrapper kept as is. OMDb classifier on other request, read and decode errors.
- Transport, response read/decode errors: shared classifier, see [scope](../../AGENTS.md#transport-classifier-scope).
  - Decode only after successful `DoRawURL`. No close error joined to decode failure.
- Returns HTTP 200 with `{"Response":"False","Error":"..."}` on lookup misses; client surfaces it as `APIError`.
