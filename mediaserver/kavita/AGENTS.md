# AGENTS — mediaserver/kavita

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://wiki.kavitareader.com/guides/api/>
- Last verified: 2026-11-10
- Details: [docs/upstream/mediaserver-kavita.md](../../docs/upstream/mediaserver-kavita.md)

## Auth model

- Every request: header `X-Api-Key: <key>`. Server >= 0.8.9 only; 0.8.8 and older -> 401. No session, no token.
- `Authenticate` = optional key check, `GET /api/Account`.
- Options compared: `POST /api/Plugin/authenticate?apiKey=&pluginName=` works on all versions, but key in URL -> access logs + error texts; JSON body -> 400 (`apiKey`, `pluginName` = query fields). Header picked.

## Routes, fields

- One library: `GET /api/Library?libraryId=`. List: `GET /api/Library/libraries`. `/api/Library/{id}` absent.
- Reading lists: `POST /api/ReadingList/lists`. `GET /api/ReadingList` = one list, needs ID.
- Server info: `GET /api/Server/server-info-slim`, admin only. Version field = `kavitaVersion`.
- Unknown ID -> `APIError` with server status. Library, chapter: 204 empty body; 0.9 non-admin key -> 404. Series: 0.8.9 -> 204, 0.9 -> 404.
- `GetLibrary`, non-admin key: 0.8.9 -> 403; 0.9 -> `id`, `name`, `type` only (`FolderPath`, `LastScanned` empty), library without access -> 404. `GetLibraries` works for every key, all fields.
- Admin key needed: `GetUsers`, `GetServerInfo`, `ScanLibrary`; else 403.
- Search series: ID field = `seriesId`; `Pages`, `Created`, `PagesRead`, `LatestReadDate` not sent.
- Never sent: `folderPath` of library (`folders` -> first one mapped), `normalizedTitle` of collection, `items` of reading list, `os`.

## Series by library

- `GetSeries` -> `POST /api/Series/v2`, body = `SeriesFilterV2Dto` (`openapi.json`). No `libraryId` field there: server ignores unknown keys -> series of all libraries.
- Library = statement `{comparison: 0 (Equal), field: 19 (Libraries), value: "<id>"}`, `combination: 1` (And).
- No `PageNumber`/`PageSize` query -> server returns all rows (`UserParams`: page size = `int.MaxValue`).
