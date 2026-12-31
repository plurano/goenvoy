# AGENTS — mediaserver/jellyfin

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://api.jellyfin.org/>
- Last verified: 2026-11-10
- Details: [docs/upstream/mediaserver-jellyfin.md](../../docs/upstream/mediaserver-jellyfin.md)

## Auth model

`Authorization: MediaBrowser Client=..., Device=..., DeviceId=..., Version=..., Token=...` header; token is obtained via `AuthenticateByName`, `AuthenticateUserByName`, `AuthenticateWithQuickConnect` (after `InitiateQuickConnect` + `AuthorizeQuickConnect`) or `WithAccessToken`.

`GetQuickConnectState`, `AuthorizeQuickConnect` carry secret or code in query -> `sendQuickConnect`: errors name path only, no `*url.Error`; sanitizer in `quickconnect.go`, scope in [metadata/AGENTS.md](../../metadata/AGENTS.md#transport-classifier-scope). New call with credential in query -> same path, never `get` or `doRequest`.

## Pagination

`GetItemsByParent` and related endpoints take `StartIndex` and `Limit` query params.
