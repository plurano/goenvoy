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
  - Addresses, DNS server: IP + numeric port, zone dropped. DNS host dropped.
  - Syscall cause: errno only. Deadline, cancel, EOF sentinels: all matches kept.
  - Other causes: withheld, timeout flag kept.
