# AGENTS — metadata

> Per-category conventions for **metadata/** modules. Read repo-root [AGENTS.md](../AGENTS.md) + [docs/principles.md](../docs/principles.md) first.

## What this category is

Clients for external metadata providers: movies, TV, anime, music, games, books, tracking services, adult content. Consumed by media managers, enrichment pipelines, custom automation. Grouped by media type so caller interested in "movie posters" avoids paging through "game cover art".

## Shared types (in `metadata/`)

Category root ([metadata/types.go](types.go)) defines types shared across sub-categories — `Rating`, `Image`, `Person`, `Episode`, `Season`. Service sub-modules (e.g. `metadata/video/tmdb`) **may** import `metadata` for these types but not each other.

Shared helpers beside `BaseClient`: [metadata/oauth.go](oauth.go) `OAuthState[CB]` (client secret, token pair, token callback under one lock; held as a named field, not embedded) and [metadata/request.go](request.go) `PostAs[T]` (one POST plus decode) and `PageParams` (page + limit query).

## Sub-categories

| Sub-category | Services | Typical auth |
| --- | --- | --- |
| [video/](video/) | TMDB, TVDB, TVmaze, Fanart.tv, OMDb, OpenSubtitles | API key (header or query) |
| [anime/](anime/) | AniList, MAL, AniDB, Kitsu | API key / OAuth / GraphQL-bearer |
| [music/](music/) | MusicBrainz, Discogs, Spotify, Deezer, Last.fm, AudioDB | API key / OAuth / none |
| [tracking/](tracking/) | Trakt, SIMKL, Letterboxd, ListenBrainz | OAuth 2.0 / Bearer / Token |
| [book/](book/) | Open Library, Google Books | API key / none |
| [game/](game/) | IGDB, RAWG, Steam, SteamGridDB, Hasheous, LaunchBox, MobyGames, RetroAchievements, ScreenScraper | API key / OAuth (IGDB via Twitch) |
| [adult/](adult/) | ThePornDB, StashDB | Bearer token |

## Shared conventions in this category

- Response body cap: 32 MiB default; `WithMaxResponseBytes(n)` override, nonpositive values keep default.
- **Auth diversity**: no single auth pattern. Each service documents own pattern in its `AGENTS.md`.
- **Base-URL shape**: full upstream base, service-specific. Most use `https://api.<provider>.tld/v<n>`.
- **Pagination**: varies wildly — page+pageSize, cursor, offset+limit, Link header. Document per service.
- **Error body**: JSON envelope per provider — TMDB/TVDB have well-defined shapes; others vary.
- **Rate limits**: non-negligible for most — see each service `AGENTS.md`. Clients currently do **not** implement built-in retry/backoff; callers must add own `http.Client` / middleware.
- **Date format**: RFC 3339 preferred; some providers use `YYYY-MM-DD` only. Parse defensively.

### Transport classifier scope

- Clients: metadata `BaseClient`, `googlebooks`, `mobygames`, `rawg`, `retroachievements`, `screenscraper`, `steam`, `audiodb`, `deezer`, `lastfm`, `omdb`, `mediaserver/navidrome`, `mediaserver/jellyfin` (`GetQuickConnectState`, `AuthorizeQuickConnect` only).
  - Outside scope: raw `http.Client.Do` calls in `tpdb`, `kitsu`, `mal`.
  - Transport errors (`http.Client.Do`), response read/decode errors: fixed text, class word `canceled`, `deadline`, `timeout`, `connection failed`, `protocol error`.
  - `errors.Is` matches any value identical to any visited node, plus `syscall.Errno.Is` aliases of visited errnos.
  - Private matcher hides foreign nodes from formatting, `Unwrap` and `errors.As`. Public causes may retain `context.Canceled`, `io.EOF`, platform-defined errnos and nested `os.ErrDeadlineExceeded`. TLS trust errors via `errors.As`: rebuilt verification wrapper and x509 values, defined reason only, no server text or certificate contents.
  - Decode causes via `errors.As`: `*json.SyntaxError` keeps `Offset`. Custom decoder anywhere in destination or 256-entry limit reached -> zero offset, no type matches. Trusted: `time.Time`, `json.RawMessage`. Unlike earlier releases, type matches only for destination types (plus `float64` overflow for `any`). Unnamed struct or array in printed type, printed walk >64 nodes -> no match. Stop at named types and interfaces. `*json.UnmarshalFieldError`, `*json.InvalidUnmarshalError`: `Type` only. `*json.UnmarshalTypeError`: also `Offset`, exact `Value` only (`bool`, `number`, `string`, `array`, `object`, `null`). Preserve typed nil JSON matches and first platform-defined errno via `As` only.
  - Complete walk allows custom `Is` matches even after flag panic. First matches for `net.Error`, `Timeout` and `Temporary` stay independent across request, read, decode and close errors.
  - Body close errors joined by `mobygames`, `rawg`, `retroachievements`, `screenscraper`, `steam`, `deezer` only. Plain read/decode failures leave joined close flags reachable. `BaseClient`, `googlebooks`, `audiodb`, `lastfm`, `mediaserver/navidrome`, `mediaserver/jellyfin` discard close errors. `omdb` decodes after successful `DoRawURL` only.
  - Custom `As` projections get independent bounded walks. Projected network causes add no request `Is` matches.
  - Cyclic or over-bound walk skips foreign methods after traversal. Flags only from visited standard leaves (errno, DNS, OS or context deadline).
  - Rebuilt dial and syscall errors keep visited branch matches (safe errnos, OS deadline) independently of immediate timeout answers. Rebuilt DNS errors keep own flags and branch-local context deadline.
  - Extracted dial and syscall errors exclude context deadline and unrelated siblings. Dial keeps immediate `Temporary` answer on complete walks.
  - `Unwrap() error` returns nil, sole cause or join. Visited errnos in walk order before `Is`-only matches. Each traversal visits at most 64 nodes.
  - Typed nils retain safe methods. Guard nil `Unwrap`, flags and ancestor flags after dropped nil. Panic -> identity only. Other foreign method panic -> `connection failed`, no public causes.

## Modules in this category

34 service modules total. See each sub-category directory (links above) for full list.

## When adding a new service here

Use `/add-service-client metadata/<sub-category> <service> <docs-url>`.

Must-haves at file creation:

- `doc.go` — one-sentence package comment.
- `types.go` — request/response types + `APIError`.
- `<service>.go` — `New` + `Option`s + `do` helper.
- `<service>_test.go` — table-driven tests, `httptest` only.
- `example_test.go` — runnable godoc example.
- `AGENTS.md` — per-service conventions (copy [_meta/service-agents-template.md](../_meta/service-agents-template.md)).

If new service belongs to sub-category already existing, drop it there. If genuinely new (e.g. "podcast metadata"), create new sub-category directory and open PR introducing it — mention sub-category choice in PR description for review.
