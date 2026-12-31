# AGENTS — mediaserver/kavita

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://wiki.kavitareader.com/guides/api/>
- Last verified: 2026-11-10
- Details: [docs/upstream/mediaserver-kavita.md](../../docs/upstream/mediaserver-kavita.md)

## Auth model

Bearer JWT in `Authorization` header; obtained via `/api/Plugin/authenticate` with API key.

## Series by library

- `GetSeries` -> `POST /api/Series/v2`, body = `SeriesFilterV2Dto` (`openapi.json`). No `libraryId` field there: server ignores unknown keys -> series of all libraries.
- Library = statement `{comparison: 0 (Equal), field: 19 (Libraries), value: "<id>"}`, `combination: 1` (And).
- No `PageNumber`/`PageSize` query -> server returns all rows (`UserParams`: page size = `int.MaxValue`).
