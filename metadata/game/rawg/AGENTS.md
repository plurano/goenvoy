# AGENTS — metadata/game/rawg

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://rawg.io/apidocs>
- Last verified: 2026-04-15
- Details: [docs/upstream/metadata-game-rawg.md](../../../docs/upstream/metadata-game-rawg.md)

## Auth model

API key passed as `key` query parameter.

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

## Pagination

List endpoints take `page` and `page_size` query params.
