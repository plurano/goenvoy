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
- Transport classifier scope: metadata `BaseClient`, `googlebooks`, `mobygames`, `rawg`, `retroachievements`, `screenscraper`, `steam`, `audiodb`, `deezer`, `lastfm`, `omdb`, `mediaserver/navidrome`.
  - Outside scope: raw `http.Client.Do` calls in `tpdb`, `kitsu`, `mal`.
  - Transport errors (`http.Client.Do`), response read/decode errors: fixed text, class word `canceled`, `deadline`, `timeout`, `connection failed`, `protocol error`.
  - `errors.Is` matches any value identical to any visited node, plus `syscall.Errno.Is` aliases of visited errnos.
  - Private matcher hides foreign nodes from formatting, `Unwrap` and `errors.As`. Public causes may retain `context.Canceled`, `io.EOF`, selected errnos and nested `os.ErrDeadlineExceeded`.
  - Decode causes via `errors.As`: rebuilt `*json.SyntaxError` keeps `Offset`. `*json.UnmarshalTypeError` keeps `Offset`, `Type`, exact `Value` only (`bool`, `number`, `string`, `array`, `object`, `null`). Other values, `Struct`, `Field` empty. `*json.UnmarshalFieldError` and `*json.InvalidUnmarshalError` keep only `Type`. Keep `Type` by default. Nil or non-runtime implementation, unnamed struct in type tree, or walk beyond 64 nodes -> decoder destination type. Stop at named types. No other decode causes exposed.
  - Complete walk allows custom `Is` matches. Caller's first `net.Error` supplies `Timeout` and `Temporary` flags. Without `net.Error`, match each flag independently. Plain decode failures leave joined close flags reachable.
  - Custom `As` results get independent bounded walks before delegation.
  - Cyclic or over-bound walk skips foreign methods after traversal. Flags only from visited standard leaves (errno, DNS, OS or context deadline).
  - Rebuilt dial and syscall errors keep only own bounded causes (safe errno, OS deadline or timeout flag). Fixed text. DNS flags separately reachable.
  - Extracted dial and syscall errors exclude context deadline and sibling causes. Extracted dial errors omit original `Temporary` answer.
  - `Unwrap() error` returns nil, sole cause or fixed-order join. Each traversal visits at most 64 nodes.
  - Classifier: foreign method panic -> `recover`, `connection failed`, no causes.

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
