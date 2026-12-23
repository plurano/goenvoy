# AGENTS — metadata/book/googlebooks

> Per-service notes. Read [../../AGENTS.md](../../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://developers.google.com/books>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-book-googlebooks.md](../../../docs/upstream/metadata-book-googlebooks.md)

## Auth model

API key passed as `key` query parameter.

- Transport, response read/decode errors: shared classifier, see [scope](../../AGENTS.md#transport-classifier-scope).
  - Response body closed on return. Close errors discarded.
