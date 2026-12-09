# AGENTS — metadata/game/steam

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://steamcommunity.com/dev>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-game-steam.md](../../../docs/upstream/metadata-game-steam.md)

## Auth model

Store endpoints open; Web API endpoints take Steam Web API key as `key` query parameter.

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
