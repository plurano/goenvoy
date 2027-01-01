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

## Routes that are easy to mix up

| Purpose | Route |
| :--- | :--- |
| All libraries | `GET /api/Library/libraries` |
| One library | `GET /api/Library?libraryId=1` |
| Reading lists | `POST /api/ReadingList/lists` |
| Version of the server, admins only | `GET /api/Server/server-info-slim` |

## What users who are not admins get

Checked with version 0.8.9 and 0.9.2, once with the key of an admin and once with the key of a normal user.

| Request | Admin | Normal user, 0.8.9 | Normal user, 0.9.2 |
| :--- | :--- | :--- | :--- |
| All libraries | all fields | all fields, only libraries with access | all fields, only libraries with access |
| One library | all fields | 403 | `id`, `name` and `type` only |
| Unknown library | 204 | 403 | 404 |
| Unknown chapter | 204 | 204 | 404 |
| Unknown series | 204 on 0.8.9, 404 on 0.9.2 | 204 | 404 |
| Users, server version, library scan | allowed | 403 | 403 |

An answer with status 204 has no body. The client turns it into an `APIError`, like any status outside the 2xx range.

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
