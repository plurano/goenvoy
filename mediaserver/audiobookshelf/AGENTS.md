# AGENTS — mediaserver/audiobookshelf

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://api.audiobookshelf.org/>
- Pinned server: v2.37.2 (commit `edb1f7efc92ecacdef51aafb4d9d5054ce10604f`)
- Last verified: 2026-11-10
- Details: [docs/upstream/mediaserver-audiobookshelf.md](../../docs/upstream/mediaserver-audiobookshelf.md)

## Auth model

- Bearer token in `Authorization: Bearer <token>` header.
- Auth exception: `New(baseURL, token, opts...)` accepts empty `token` (`""`) so unauthenticated callers can invoke `Login(ctx, username, password)` (`POST /login` with `X-Return-Tokens: true`) or `GetStatus(ctx)` (`GET /status`).
- `Logout(ctx)` posts to `/logout`.

## Root routes vs `/api` routes

- Root routes (no `/api` prefix, mounted in `server/Server.js`): `POST /login`, `POST /logout`, `GET /status`.
- All other endpoints use `/api` prefix (`server/routers/ApiRouter.js`).
- `GetServerInfo` (`GET /api/server`) is deprecated because Audiobookshelf v2.37.2 has no `/api/server` route; use `GetStatus` (`GET /status`).

## Pagination

- `GetLibraryItemsWithOptions` (`GET /api/libraries/:id/items`) supports query parameters `limit`, `page`, `sort`, `desc` (`0`/`1`), `filter`, `minified` (`0`/`1`), `collapseseries` (`0`/`1`), and `include`.
- Sessions (`GET /api/sessions`, admin only, 404 otherwise; `server/controllers/SessionController.js`): 0-based `page`, `itemsPerPage` (server default 10), `sort` (server default `updatedAt`), `desc=1`, `user`. Rows = all users, playing + finished.
  - `GetSessions` = server default page: <= 10 rows, least recently updated first. Signature kept for callers.
  - `GetSessionsPage` = one page + total + page count. Server ignores non-UUID `user` -> sends all users: row of another user -> `ErrUserFilterIgnored`. Checked on rows, not on echo field: pinned server echoes `userId`, documented 2.2.3 response `userFilter`.
  - `GetAllSessions` = every page, 100 rows each, <= 1000 pages, `sort=createdAt`: `updatedAt` moves while a session plays, rows would jump pages. Duplicate IDs dropped. Missing `total`/`numPages`/`sessions`, rows with equal `createdAt` swapped between pages (one sort key only), repeated page, falling total, short total or bound hit -> `ErrIncompleteSessions`, no rows. Limit: deletion + new session between two pages keep total -> 1 row can be missing, no error.
