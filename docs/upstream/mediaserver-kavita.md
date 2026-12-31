---
service: Kavita
url: https://wiki.kavitareader.com/guides/api/
last_verified: 2026-11-10
---

# Upstream API — Kavita

- **Canonical docs:** <https://wiki.kavitareader.com/guides/api/>
- **Last verified:** 2026-11-10

## What this API does

Kavita — comics/manga/books server. Bearer JWT, refresh via /api/Account/refresh-token.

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

`field` 19 is `Libraries`, `comparison` 0 is `Equal`, and `combination` 1 is `And`. The optional query parameters `PageNumber` and `PageSize` select a page; without them the server returns every series.

Sources at commit `7acdd6beb24dac96c775f9f88b48868234e19efe` (API version 0.9.2.2): [`openapi.json`](https://github.com/Kareadita/Kavita/blob/7acdd6beb24dac96c775f9f88b48868234e19efe/openapi.json) for the fields, and `ApplyLibraryFilter` in [`SeriesRepository.cs`](https://github.com/Kareadita/Kavita/blob/7acdd6beb24dac96c775f9f88b48868234e19efe/Kavita.Database/Repositories/SeriesRepository.cs) for the behaviour.

## Related

- Service module: see `mediaserver/kavita` in the monorepo tree.
- Internal notes: the service's `AGENTS.md` lists auth model, pagination, and known quirks.

> Refreshed by `/audit-service-docs`. Do not hand-edit `last_verified` — run the skill.
