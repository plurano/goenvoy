---
service: Radarr
url: https://radarr.video/docs/api/
last_verified: 2026-11-10
---

# Upstream API — Radarr

- **Canonical docs:** <https://radarr.video/docs/api/>
- **Last verified:** 2026-11-10

## What this API does

Radarr (v3) — movie automation. API parallel to Sonarr's with movie-specific resources.

## Target version

Radarr v7.1.2.11103, the release pinned in `upstream/specs.yaml`.

Spec changes from v7.0.3.10918; no path or verb was added or removed:

- `MediaInfoResource` gains the nullable lists `audioStreams` (language, codec, profile, bitrate, channels, channelPositions, title) and `subtitleStreams` (language, format, title, forced, hearingImpaired).
- `audioBitrate`, `audioChannels`, `audioCodec`, `audioLanguages`, `audioStreamCount` and `subtitles` are marked deprecated and are still in the spec.
- The form field `rememberMe` of `POST /login` is now a boolean, and `GET /login/sso` gains the query parameter `rememberMe`. The client calls neither.

Server changes. 25 of the [48 commits between the two versions](https://github.com/Radarr/Radarr/compare/v7.0.3.10918...v7.1.2.11103) change server code outside tests and translations; all 25 are below. The others are version and library updates (.NET, FFprobe, npm), frontend work, translations, tests and the spec itself.

[7.1.0](https://github.com/Radarr/Radarr/releases/tag/v7.1.0.10948), 8 commits:

- `0a57272adb`, `25a2124d7d`: a Flood download client is refused when its `postImportTags` and `tags` share a tag. Torrents that carry all `postImportTags` are left out of the queue.
- `34d724c2d6`: `GET /api/v3/diskspace` also lists virtiofs mounts.
- `8812868c3c`: on import, an audio stream with "commentary" in its title no longer counts towards the `languages` of the movie file.
- `3426443515`: syncing one import list with invalid settings is skipped.
- `4a7385edc2`: TMDb user lists are fetched newest first.
- `1ad269b83b`: a rescan no longer fails when "Delete Empty Folders" removes the movie folder.
- `c482b3262e`: the Kodi notification finds movies that Kodi scraped with TMDb.

[7.1.1](https://github.com/Radarr/Radarr/releases/tag/v7.1.1.11035), 9 commits:

- `6f372979f2`: `videoCodec` in the media info can be `VVC`, `h266` or `x266`.
- `f3dcc8fc9a`, `bcb4522dd7`: `GET /api/v3/parse` reads H.266 in release titles, and a year that is part of the movie title.
- `33b361f3b2`: `PUT /api/v3/config/ui/{id}` accepts -2, the original language, as `movieInfoLanguage`.
- `8f01852890`: `GET /api/v3/manualimport` with the `downloadId` of an unfinished download returns an empty list instead of an error.
- `401f1afbf4`: the `Housekeeping` command does not run beside other commands.
- `748f922fda`: an update command fails while an update is already being installed.
- `3d5216c896`: API keys in JSON-escaped query strings are hidden in the logs.
- `baf55ead2b`: several `Set-Cookie` headers of one response are kept apart.

[7.1.2](https://github.com/Radarr/Radarr/releases/tag/v7.1.2.11103), 8 commits:

- `38d98ae8ba`: `/usr/sbin`, `/usr/local/bin` and `/usr/local/sbin` count as system folders, so a root folder or movie path there is refused.
- `277246931d`: `edition` of a movie file or a parsed title can be `Encore` or `Redux`.
- `6d433f10ef`, `6aaf5d3880`: the language codes `nn` and `mo` are read as Norwegian and Romanian. The TMDb import lists also offer `nb`, `nn` and `mo`.
- `cae7af02a5`: dates in TMDb import lists no longer depend on the locale of the server.
- `357e9ae6f4`: the Deluge client changes when it reconnects.
- `3a2510c9b5`: reading the media info of a file stops after five minutes.
- `141086f347`: the Slack webhook URL is hidden in the logs.

None of these changes breaks the client.

`radarr.MediaInfo` does not carry the two lists yet.

## Related

- Service module: see `arr/radarr` in the monorepo tree.
- Internal notes: the service's `AGENTS.md` lists auth model, pagination, and known quirks.

> Refreshed by `/audit-service-docs`. Do not hand-edit `last_verified` — run the skill.
