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

Changes in the release notes that reach fields the client reads or writes:

- `videoCodec` in the media info can be `VVC`, `h266` or `x266` (7.1.1).
- `PUT /api/v3/config/ui/{id}` accepts -2, the original language, as `movieInfoLanguage` (7.1.1).

None of these changes breaks the client.

`radarr.MediaInfo` does not carry the two lists yet.

## Related

- Service module: see `arr/radarr` in the monorepo tree.
- Internal notes: the service's `AGENTS.md` lists auth model, pagination, and known quirks.

> Refreshed by `/audit-service-docs`. Do not hand-edit `last_verified` — run the skill.
