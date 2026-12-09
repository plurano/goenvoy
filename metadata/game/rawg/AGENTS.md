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
  - DNS error joined with syscall error or errno: both rebuilt, original order kept.
  - Syscall cause: errno below 1<<16 only.
  - Timeout answer (Timeout method, net.Error lookup), deadline (context, os), cancel, EOF matches: read from original cause, kept on rebuilt one. Rebuilt dial, syscall errors answer Timeout like originals; DNS error keeps own IsTimeout flag; differing answer rides on sanitized wrapper inside.
  - Causes read by own walk, 64 causes, 128 visits max (typed nil entries use visits): no errors.As/Is on original, no recover (docs/principles.md: recover only in round trippers, JSON decoders). Either limit reached: classification best effort; causes above unread ones treated like causes above typed nil.
  - Typed nil cause: never unwrapped, withheld. Cause with typed nil below: Timeout, Is methods not called, timeout answer false; stdlib url, dial, syscall errors answered from fields, DNS error from IsTimeout.
  - Other causes: withheld.

## Pagination

List endpoints take `page` and `page_size` query params.
