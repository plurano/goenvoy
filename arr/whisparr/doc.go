// Package whisparr provides clients for the Whisparr v2 and v3 APIs.
//
// Whisparr v2 is Sonarr-based and models content as series (sites) with
// episodes (scenes). Whisparr v3 is Radarr-based and models content as
// individual movies/scenes with full performer and studio management.
//
// Use [Client] for Whisparr v2 instances and [ClientV3] for v3
// instances. Both wrap [arr.BaseClient] and expose typed methods for
// their respective resources.
//
// Identifier namespaces, bulk inventory limits, and write semantics:
//   - In Whisparr v2, [Series.TvdbID] and [Episode.TvdbID] retain Sonarr's
//     tvdbId JSON key ([v2 OpenAPI schema]) and [Actor.TpdbID] carries tpdbId,
//     all populated from numeric ForeignId values returned by
//     https://api.whisparr.com/v3/site/{id} in [v2 SkyHookProxy.cs]
//     (MapSeries, MapEpisode, MapActors), never from TheTVDB; REST responses
//     omit Episode.ExternalId ([v2 EpisodeResource.cs]). Multi-service callers
//     must scope positive values to a Whisparr/TPDB namespace so they do not
//     collide with Sonarr TheTVDB IDs. [Client.GetAllSeries] issues one
//     GET /api/v3/series call; [Client.GetEpisodes] issues one
//     GET /api/v3/episode?seriesId= call per series because upstream rejects
//     unfiltered GET /api/v3/episode requests with HTTP 400 unless seriesId,
//     episodeIds, or episodeFileId is supplied ([v2 EpisodeController.cs]).
//     [Client.UpdateSeries] runs [v2 Series.ApplyChanges], which copies TvdbId
//     from the PUT body, so callers must preserve [Series.TvdbID] from a prior
//     read; [Client.UpdateEpisode] invokes SetEpisodeMonitored
//     ([v2 EpisodeController.cs]), which updates only Monitored and ignores
//     omitted tvdbId.
//   - In Whisparr v3, [ClientV3.GetAllMovies] issues one GET /api/v3/movie call.
//     [Movie.ForeignID], [Movie.StashID], [Movie.TmdbID], [Movie.ImdbID], and
//     [Movie.TpdbID] ([Eros migration 011]) exist in both the pinned v3.1.0
//     [v3 OpenAPI schema] and Whisparr-Eros 3.6.x ([Eros MovieResource.cs]).
//     [Movie.ForeignID] stores "<tmdbId>", "tpdbid:<tpdbId>" (or legacy
//     "tpdbId:<tpdbId>" before [Eros migration 247] when a lowercase twin
//     prevented backfill), or "<stashId>" ([Eros SkyHookProxy.cs]).
//   - Cast fields differ by server generation: inline [Movie.Credits] exists in
//     the pinned v3.1.0 schema, whereas Whisparr-Eros 3.6.x drops
//     MovieMetadata.Credits ([Eros migration 018]), renames the lookup-only
//     field to searchCredits ([Eros MovieResource.cs]), and adds
//     [Movie.PerformerForeignIDs] ([Eros migration 016]).
//     [Movie.PerformerForeignIDs] decodes as nil when omitted or SQL NULL
//     (pre-3.6 servers and pre-migration-016 rows before per-item refresh) and
//     as an empty non-nil slice ([]string{}) when MovieMetadata initializes an
//     empty list (bulk MapMovie imports in [Eros SkyHookProxy.cs] and
//     [Eros MovieMetadata.cs], or per-item refresh with zero Stash-linked cast
//     in [Eros RefreshMovieService.cs]). Upstream populates
//     [Movie.PerformerForeignIDs] solely from performer.ForeignIds.StashId,
//     omitting TMDb/TPDB cast without a StashDB UUID; [ClientV3.GetMovie] reads
//     the same MovieMetadata row without hydrating cast, so call
//     [ClientV3.GetCredits] for stored credits.
//   - [ClientV3.UpdateMovie] applies [v3 Movie.ApplyChanges] (and
//     [Eros Movie.ApplyChanges]), which copies only Path, QualityProfileId,
//     Monitored, RootFolderPath, Tags, and AddOptions. Omitting zero or empty
//     metadata fields ([Movie.ForeignID], [Movie.StashID], [Movie.TmdbID],
//     [Movie.ImdbID], [Movie.TpdbID], [Movie.PerformerForeignIDs],
//     [Movie.Credits], [Movie.ItemType]) leaves stored MovieMetadata intact;
//     callers should still read-modify-write (or populate Path,
//     QualityProfileID, Monitored, RootFolderPath, Tags, and AddOptions) so
//     editable fields and Tags are not reset.
//
// [v2 OpenAPI schema]: https://github.com/Whisparr/Whisparr/blob/dff667ed86dbf6d29fa9bb93b2eaa5b3d790e78f/src/Whisparr.Api.V3/openapi.json
// [v2 SkyHookProxy.cs]: https://github.com/Whisparr/Whisparr/blob/e624306505d56dbabf38f80ef893ff04331b11f8/src/NzbDrone.Core/MetadataSource/SkyHook/SkyHookProxy.cs#L43-L265
// [v2 EpisodeController.cs]: https://github.com/Whisparr/Whisparr/blob/e624306505d56dbabf38f80ef893ff04331b11f8/src/Whisparr.Api.V3/Episodes/EpisodeController.cs#L28-L60
// [v2 EpisodeResource.cs]: https://github.com/Whisparr/Whisparr/blob/e624306505d56dbabf38f80ef893ff04331b11f8/src/Whisparr.Api.V3/Episodes/EpisodeResource.cs#L13-L72
// [v2 Series.ApplyChanges]: https://github.com/Whisparr/Whisparr/blob/e624306505d56dbabf38f80ef893ff04331b11f8/src/NzbDrone.Core/Tv/Series.cs#L58-L73
// [v3 OpenAPI schema]: https://github.com/Whisparr/Whisparr/blob/0f81d8d0787bbd283de5bef33c94ef314b6ab3d8/src/Whisparr.Api.V3/openapi.json
// [v3 Movie.ApplyChanges]: https://github.com/Whisparr/Whisparr/blob/94480761ec412cae40ba84e55c70b723851340cf/src/NzbDrone.Core/Movies/Movie.cs#L138-L148
// [Eros Movie.ApplyChanges]: https://github.com/Whisparr/Whisparr-Eros/blob/3881db749d6edbd14599eabab34c4dd2c594df77/src/NzbDrone.Core/Movies/Movie.cs#L163-L173
// [Eros MovieMetadata.cs]: https://github.com/Whisparr/Whisparr-Eros/blob/3881db749d6edbd14599eabab34c4dd2c594df77/src/NzbDrone.Core/Movies/MovieMetadata.cs#L15-L64
// [Eros MovieResource.cs]: https://github.com/Whisparr/Whisparr-Eros/blob/3881db749d6edbd14599eabab34c4dd2c594df77/src/Whisparr.Api.V3/Movies/MovieResource.cs#L70-L158
// [Eros SkyHookProxy.cs]: https://github.com/Whisparr/Whisparr-Eros/blob/3881db749d6edbd14599eabab34c4dd2c594df77/src/NzbDrone.Core/MetadataSource/SkyHook/SkyHookProxy.cs#L77-L1886
// [Eros RefreshMovieService.cs]: https://github.com/Whisparr/Whisparr-Eros/blob/3881db749d6edbd14599eabab34c4dd2c594df77/src/NzbDrone.Core/Movies/RefreshMovieService.cs#L225-L239
// [Eros migration 011]: https://github.com/Whisparr/Whisparr-Eros/blob/3881db749d6edbd14599eabab34c4dd2c594df77/src/NzbDrone.Core/Datastore/Migration/011_add_tpdb.cs#L19-L21
// [Eros migration 016]: https://github.com/Whisparr/Whisparr-Eros/blob/3881db749d6edbd14599eabab34c4dd2c594df77/src/NzbDrone.Core/Datastore/Migration/016_credit_personname.cs#L16-L19
// [Eros migration 018]: https://github.com/Whisparr/Whisparr-Eros/blob/3881db749d6edbd14599eabab34c4dd2c594df77/src/NzbDrone.Core/Datastore/Migration/018_remove_credits_from_moviemetadata.cs#L9-L12
// [Eros migration 247]: https://github.com/Whisparr/Whisparr-Eros/blob/3881db749d6edbd14599eabab34c4dd2c594df77/src/NzbDrone.Core/Datastore/Migration/247_lowercase_tpdb_foreign_ids.cs#L9-L25
package whisparr
