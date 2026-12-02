# AGENTS — arr/whisparr

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://wiki.servarr.com/whisparr>
- Last verified: 2026-11-10
- Details: [docs/upstream/arr-whisparr.md](../../docs/upstream/arr-whisparr.md)

## Auth model

API key passed as `X-Api-Key` header via `arr.BaseClient`.

## Pagination

Paged endpoints (queue, history, wanted, blocklist, log) take `page` and `pageSize` query params.

## API notes

Queue management: `GetQueueWithOptions` and `DeleteQueueItemWithOptions` support advanced filtering, nested inclusion, and extended deletion flags across v2 (Sonarr-based) and v3 (Radarr-based) clients.
Manual import: `GetManualImportCandidates` and `SendManualImport` cover v2 (Sonarr-based, series/episodes/no indexerFlags) and v3 (Radarr-based, movie/indexerFlags).
Bulk inventory IDs: v2 `GetAllSeries` (`1x GET /api/v3/series`) + `GetEpisodes` (`1x GET /api/v3/episode?seriesId=` per series; unfiltered `GET /api/v3/episode` -> `400` without `seriesId`/`episodeIds`/`episodeFileId`) map `Series.TvdbID`, `Episode.TvdbID`, + `Actor.TpdbID` from Whisparr SkyHook `ForeignId` (`https://api.whisparr.com/v3/site/{id}`), never TheTVDB; v3 `GetAllMovies` (`1x GET /api/v3/movie`) decodes `TmdbID`, `ImdbID`, `TpdbID`, + Whisparr-Eros 3.6.x `PerformerForeignIDs`.

## Known quirks

- Ships V2 (Eros) and V3 client variants — V2 endpoints live in `eros.go`.
- V2 `Series.TvdbID` + `Episode.TvdbID` under shared `tvdb:` namespace -> collision with Sonarr IDs; v2 `Series.ApplyChanges` copies `TvdbId` on `PUT /api/v3/series/{id}` (preserve `Series.TvdbID`), whereas `EpisodeController.SetEpisodeMonitored` on `PUT /api/v3/episode/{id}` updates only `Monitored`.
- V3 `Movie.ApplyChanges` on `PUT /api/v3/movie/{id}` (`UpdateMovie`) copies only `Path`, `QualityProfileId`, `Monitored`, `RootFolderPath`, `Tags`, + `AddOptions`; omitted/zero metadata fields (`ForeignID`, `StashID`, `TmdbID`, `ImdbID`, `TpdbID`, `PerformerForeignIDs`, `Credits`, `ItemType`) leave stored `MovieMetadata` intact (still preserve editable fields + `Tags` on read-modify-write).
- V3 `Movie.PerformerForeignIDs` = `nil` when omitted or SQL `NULL` (pre-3.6 / pinned v3.1.0, unrefreshed pre-migration-016 rows); `[]string{}` on bulk SkyHook `MapMovie` rows + after refresh with zero Stash-linked cast; StashDB UUIDs only (non-Stash TMDb/TPDB cast omitted -> use `GetCredits`; `GetMovie` skips `Credits` hydration).
- V2 `EpisodeResource` (Whisparr 2.3.x) sends `releaseDate` (string `YYYY-MM-DD`) + `runtime` (minutes), never `airDate` / `episodeNumber` -> read `Episode.ReleaseDate` + `Episode.Runtime`; `AirDate` + `EpisodeNumber` stay for append-only API, empty/zero on v2.
