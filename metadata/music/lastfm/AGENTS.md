# AGENTS — metadata/music/lastfm

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://www.last.fm/api>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-music-lastfm.md](../../../docs/upstream/metadata-music-lastfm.md)

## Auth model

API key passed as `api_key` query parameter together with `method` against `ws.audioscrobbler.com/2.0/`.

- Transport errors (`http.Client.Do`) drop request URL; cause kept only for dial, DNS, deadline, cancel, EOF, else withheld: query holds API key.
