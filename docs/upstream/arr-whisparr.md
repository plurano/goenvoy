---
service: Whisparr
url: https://wiki.servarr.com/whisparr
last_verified: 2026-11-10
---

# Upstream API — Whisparr

- **Canonical docs:** <https://wiki.servarr.com/whisparr>
- **Last verified:** 2026-11-10

## What this API does

Whisparr (v2/v3 Eros) — adult video automation.

## Endpoints

- `GET /api/v3/manualimport` — lists manual import candidates (v2 series/episodes, v3 movie).
- `POST /api/v3/command` (`name: ManualImport`) — queues manual import command.
- `GET /api/v3/episode` (`seriesId` or `episodeIds`) and `GET /api/v3/episode/{id}` — v2 returns `EpisodeResource` with `releaseDate` (date string) and `runtime` (minutes); Whisparr 2.3.x sends no `airDate` or `episodeNumber`.

## Related

- Service module: see `arr/whisparr` in the monorepo tree.
- Internal notes: the service's `AGENTS.md` lists auth model, pagination, and known quirks.

> Refreshed by `/audit-service-docs`. Do not hand-edit `last_verified` — run the skill.
