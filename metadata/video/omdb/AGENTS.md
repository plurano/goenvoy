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
  - Addresses: port only if 0-65535; IP, zone withheld.
  - DNS host, DNS server: withheld.
  - Syscall cause: errno below 1<<16 only.
  - Timeout answer (Timeout method, net.Error lookup), deadline, cancel, EOF matches: read from original cause, kept on rebuilt one.
  - Causes read by own walk, 64 max: no errors.As/Is on original, no recover (docs/principles.md: recover only in round trippers, JSON decoders).
  - Typed nil cause: never unwrapped, withheld. Cause with typed nil below: Timeout, Is methods not called; timeout answer false.
  - Other causes: withheld.
- Returns HTTP 200 with `{"Response":"False","Error":"..."}` on lookup misses; client surfaces it as `APIError`.
