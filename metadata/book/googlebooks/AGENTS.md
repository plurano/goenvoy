# AGENTS — metadata/book/googlebooks

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://developers.google.com/books>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-book-googlebooks.md](../../../docs/upstream/metadata-book-googlebooks.md)

## Auth model

API key passed as `key` query parameter.

- Transport errors (`http.Client.Do`) drop request URL: query holds API key.
  - Cause rebuilt from URL-free parts only.
  - Dial op, network, DNS text, syscall name: kept only if stdlib word, else `(withheld)`.
  - Addresses: IP copied only if 4 or 16 bytes, port only if 0-65535, zone dropped.
  - DNS server: parsed IP + numeric port, zone dropped. DNS host dropped.
  - Syscall cause: errno below 1<<16 only.
  - Timeout answer, deadline, cancel, EOF matches: read from original cause, kept on rebuilt one.
  - Other causes, typed nil causes: withheld.
