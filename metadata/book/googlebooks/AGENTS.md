# AGENTS — metadata/book/googlebooks

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://developers.google.com/books>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-book-googlebooks.md](../../../docs/upstream/metadata-book-googlebooks.md)

## Auth model

API key passed as `key` query parameter.

- Transport errors (`http.Client.Do`) drop request URL; cause rebuilt from URL-free parts only (dial op + IP address, DNS error without host, syscall error, deadline, cancel, EOF), else withheld keeping timeout flag: query holds API key.
