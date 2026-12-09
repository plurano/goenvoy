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
  - Timeout answer (Timeout method, net.Error lookup), deadline, cancel, EOF matches: read from original cause, kept on rebuilt one. DNS error keeps own IsTimeout flag; wrapper's answer rides on top wrapper.
  - Causes read by own walk, 64 max: no errors.As/Is on original, no recover (docs/principles.md: recover only in round trippers, JSON decoders). Budget spent: classification best effort; causes above unread ones treated like causes above typed nil.
  - Typed nil cause: never unwrapped, withheld. Cause with typed nil below: Timeout, Is methods not called, timeout answer false; stdlib url, dial, syscall errors answered from fields, DNS error from IsTimeout.
  - Other causes: withheld.
- Returns HTTP 200 with `{"Response":"False","Error":"..."}` on lookup misses; client surfaces it as `APIError`.
