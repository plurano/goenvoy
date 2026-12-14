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
- `DoRaw`, `DoRawURL`, `DoJSON`: transport errors (`http.Client.Do`) drop request URL and `path` query: query may hold API key.
  - Cause rebuilt from URL-free parts only.
  - Dial op, network, DNS text, syscall name: kept only if stdlib word, else `(withheld)`.
  - Addresses: port only if 0-65535; IP, zone withheld.
  - DNS host, DNS server: withheld.
  - Dial, syscall, DNS errors, errno, deadline, cancel, EOF sentinels: rebuilt in original nesting and order. Cause holding several causes: rebuilt as join of kept ones, even one. Any other cause left out, its causes in its place.
  - Errno kept below 1<<16, or `syscall.ECONNREFUSED` (Windows Go: 1<<29 and above); larger errno left out, causes beside it kept.
  - Timeout answer (Timeout method, net.Error lookup), deadline (context, os), cancel, EOF matches: read from original cause, kept on rebuilt one. Rebuilt dial, syscall errors answer Timeout like originals, checked on rebuilt error itself; DNS error keeps own IsTimeout flag; differing answer rides on sanitized wrapper inside. Rebuilt cause without net.Error: sanitized wrapper answers net.Error lookup.
  - Causes read by own walk, 64 causes, 128 visits max (typed nil entries use visits): no errors.As/Is on original, no recover (docs/principles.md: recover only in round trippers, JSON decoders). Either limit reached: classification best effort; causes above unread ones treated like causes above typed nil.
  - Temporary answer: read from original url, dial error, kept on rebuilt one; typed nil below: never asked, equals timeout answer.
  - Typed nil cause, struct embedding a nil or an error with typed nil cause: never unwrapped, withheld. Cause with typed nil below: Timeout, Is methods not called, timeout answer false; stdlib url, dial, syscall errors answered from fields, DNS error from IsTimeout.
  - No cause kept: withheld error with original timeout answer.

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
