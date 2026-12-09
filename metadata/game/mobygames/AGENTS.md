# AGENTS — metadata/game/mobygames

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://www.mobygames.com/info/api>
- Last verified: 2026-04-15
- Details: [docs/upstream/metadata-game-mobygames.md](../../../docs/upstream/metadata-game-mobygames.md)

## Auth model

API key passed as `api_key` query parameter.

- Transport errors (`http.Client.Do`) drop request URL: query holds API key.
  - Cause rebuilt from URL-free parts only.
  - Dial op, network, DNS text, syscall name: kept only if stdlib word, else `(withheld)`.
  - Addresses: IP copied only if 4 or 16 bytes, port only if 0-65535, zone dropped.
  - DNS server: parsed IP + numeric port, zone dropped. DNS host dropped.
  - Syscall cause: errno below 1<<16 only.
  - Timeout answer, deadline, cancel, EOF matches: read from original cause, kept on rebuilt one.
  - Other causes, typed nil causes: withheld.
