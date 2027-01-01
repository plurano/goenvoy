---
service: Audiobookshelf
url: https://api.audiobookshelf.org/
last_verified: 2026-11-10
---

# Upstream API — Audiobookshelf

- **Canonical docs:** <https://api.audiobookshelf.org/>
- **Pinned server:** v2.37.2 (commit edb1f7e)
- **Last verified:** 2026-11-10

## What this API does

Audiobookshelf — audiobook + podcast server. Bearer token. Pinned server: v2.37.2 (commit edb1f7e).

## Listening sessions

`GET /api/sessions` answers admins only; everyone else gets 404. It returns one page of the sessions of all users, finished ones included, with `total`, `numPages`, `page`, `itemsPerPage` and `sessions`.

| Query parameter | Meaning | Default |
| :--- | :--- | :--- |
| `page` | page to read, starting at 0 | `0` |
| `itemsPerPage` | rows on a page | `10` |
| `sort` | `displayTitle`, `duration`, `playMethod`, `startTime`, `currentTime`, `timeListening`, `updatedAt` or `createdAt` | `updatedAt` |
| `desc` | `1` reverses the order | ascending |
| `user` | UUID of one user; the server ignores any other value and sends all users | all users |

Source: `getAllWithUserData` in [`server/controllers/SessionController.js`](https://github.com/advplyr/audiobookshelf/blob/edb1f7efc92ecacdef51aafb4d9d5054ce10604f/server/controllers/SessionController.js) at the pinned commit.

## Related

- Service module: see `mediaserver/audiobookshelf` in the monorepo tree.
- Internal notes: the service's `AGENTS.md` lists auth model, pagination, and known quirks.

> Refreshed by `/audit-service-docs`. Do not hand-edit `last_verified` — run the skill.
