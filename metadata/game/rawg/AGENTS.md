# AGENTS — metadata/game/rawg

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://rawg.io/apidocs>
- Last verified: 2026-04-15
- Details: [docs/upstream/metadata-game-rawg.md](../../../docs/upstream/metadata-game-rawg.md)

## Auth model

API key passed as `key` query parameter.

- Transport errors (`http.Client.Do`) drop request URL; cause rebuilt from URL-free parts only (dial op + IP address, DNS error without host, syscall error, deadline, cancel, EOF), else withheld keeping timeout flag: query holds API key.

## Pagination

List endpoints take `page` and `page_size` query params.
