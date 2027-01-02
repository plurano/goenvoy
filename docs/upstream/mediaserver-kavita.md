---
service: Kavita
url: https://wiki.kavitareader.com/guides/api/
last_verified: 2026-11-10
---

# Upstream API — Kavita

- **Canonical docs:** <https://wiki.kavitareader.com/guides/api/>
- **Last verified:** 2026-11-10

## What this API does

Kavita — comics/manga/books server. Each request carries the API key in the `X-Api-Key` header.

## Sign-in

Kavita accepts the `X-Api-Key` header since version 0.8.9. Versions 0.8.8 and older refuse it, so this client needs 0.8.9 or later. The other way, `POST /api/Plugin/authenticate`, takes the key as a query parameter, where it can end up in access logs and error texts; the client does not use it.

The client refuses a redirect to another scheme, host or port, because Go would send the header along. If a proxy moves HTTP to HTTPS, use the HTTPS address as the base URL.

## Routes that are easy to mix up

| Purpose | Route |
| :--- | :--- |
| All libraries | `GET /api/Library/libraries` |
| One library | `GET /api/Library?libraryId=1` |
| Reading lists | `POST /api/ReadingList/lists` |
| Version of the server, admins only | `GET /api/Server/server-info-slim` |

## What each method gets, by role and version

Measured with version 0.8.9 and 0.9.2, once with the key of an admin and once with the key of a normal user who can access one of two libraries. A status outside the 2xx range becomes an `APIError`, and so does 204 where the method returns data. An empty list is no error.

| Method | Admin | Normal user, 0.8.9 | Normal user, 0.9.2 |
| :--- | :--- | :--- | :--- |
| `Authenticate` | no error | no error | no error |
| `GetLibraries` | all libraries | libraries with access, all fields | libraries with access, all fields |
| `GetLibrary`, library with access | all fields | 403 | `id`, `name` and `type` only |
| `GetLibrary`, library without access | does not apply | 403 | 404 |
| `GetLibrary`, unknown ID | 204 | 403 | 404 |
| `GetOneSeries`, unknown ID | 204 on 0.8.9, 404 on 0.9.2 | 204 | 404 |
| `GetVolumes`, unknown series ID | empty list | empty list | 404 |
| `GetChapter`, unknown ID | 204 | 204 | 404 |
| `GetSeries`, `GetCollections`, `GetReadingLists`, `Search` | no error | no error | no error |
| `GetUsers`, `GetServerInfo`, `ScanLibrary` | allowed | 403 | 403 |

Not measured, but in the server code of both versions: `Search` gets status 400 when the user has no library at all.

## Series of one library

`POST /api/Series/v2` takes a filter object, `SeriesFilterV2Dto`, in the request body. The library is a filter statement; the object has no `libraryId` field, and the server ignores keys it does not know.

```json
{
  "id": 0,
  "statements": [{ "comparison": 0, "field": 19, "value": "1" }],
  "combination": 1,
  "entityType": 0,
  "limitTo": 0
}
```

`field` 19 is `Libraries`, `comparison` 0 is `Equal`, and `combination` 1 is `And`. The optional query parameters `PageNumber` and `PageSize` select a page; without them the server returns all rows that match. It leaves out series that the user may not see or has collapsed into a related series.

Sources at commit `7acdd6beb24dac96c775f9f88b48868234e19efe` (API version 0.9.2.2): [`openapi.json`](https://github.com/Kareadita/Kavita/blob/7acdd6beb24dac96c775f9f88b48868234e19efe/openapi.json) for the fields, and `ApplyLibraryFilter` in [`SeriesRepository.cs`](https://github.com/Kareadita/Kavita/blob/7acdd6beb24dac96c775f9f88b48868234e19efe/Kavita.Database/Repositories/SeriesRepository.cs) for the behaviour.

## Related

- Service module: see `mediaserver/kavita` in the monorepo tree.
- Internal notes: the service's `AGENTS.md` lists auth model, pagination, and known quirks.

> Refreshed by `/audit-service-docs`. Do not hand-edit `last_verified` — run the skill.
