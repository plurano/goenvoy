# AGENTS — metadata/music/lastfm

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://www.last.fm/api>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-music-lastfm.md](../../../docs/upstream/metadata-music-lastfm.md)

## Auth model

API key passed as `api_key` query parameter together with `method` against `ws.audioscrobbler.com/2.0/`.

- Transport errors (`http.Client.Do`) drop request URL: query holds API key.
  - Cause rebuilt from URL-free parts only.
  - Dial op, network, DNS text, syscall name: kept only if stdlib word, else `(withheld)`.
  - Addresses, DNS server: IP + numeric port, zone dropped. DNS host dropped.
  - Syscall cause: errno only.
  - Timeout answer, deadline, cancel, EOF matches: read from original cause, kept on rebuilt one.
  - Other causes, typed nil causes: withheld.
