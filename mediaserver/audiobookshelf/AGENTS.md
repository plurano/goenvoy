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
  - `GetSessionsPage` = one page + total + page count. Server ignores non-UUID `user` -> sends all users: row of another user -> `ErrUserFilterIgnored`. Rows checked first. No rows + total > 0 (page past end): echo must name the user, `userId` (pinned server) or `userFilter` (documented 2.2.3 response), else same error.
  - `GetAllSessions` = every page, 100 rows each, <= 1000 pages, `sort=createdAt`: `updatedAt` moves while a session plays, rows would jump pages. Duplicate IDs dropped. Missing `total`/`numPages`/`sessions`, rows with equal `createdAt` swapped between pages (one sort key only), repeated page, falling total, short total or bound hit -> `ErrIncompleteSessions`, no rows. Limit: each deletion + new session pair between two pages keeps total -> 1 row per pair can be missing, no error.
