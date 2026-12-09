# AGENTS — metadata/video/omdb

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://www.omdbapi.com/>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-video-omdb.md](../../../docs/upstream/metadata-video-omdb.md)

## Auth model

API key passed as `apikey` query parameter.

## Known quirks

- Transport errors (`http.Client.Do`) drop request URL: query holds API key.
  - Cause rebuilt from URL-free parts only.
  - Dial op, network, DNS text, syscall name: kept only if stdlib word, else `(withheld)`.
  - Addresses, DNS server: IP + numeric port, zone dropped. DNS host dropped.
  - Syscall cause: errno only.
  - Timeout answer, deadline, cancel, EOF matches: read from original cause, kept on rebuilt one.
  - Other causes, typed nil causes: withheld.
- Returns HTTP 200 with `{"Response":"False","Error":"..."}` on lookup misses; client surfaces it as `APIError`.
