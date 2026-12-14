# AGENTS — metadata/game/screenscraper

> Per-service notes. Read [../AGENTS.md](../AGENTS.md) first.

## Upstream API

- Canonical docs: <https://www.screenscraper.fr/webapi2.php>
- Last verified: 2026-11-10
- Details: [docs/upstream/metadata-game-screenscraper.md](../../../docs/upstream/metadata-game-screenscraper.md)

## Auth model

Developer credentials (`devid`, `devpassword`) passed as query parameters; optional user credentials (`ssid`, `sspassword`) raise per-user quotas.

- Transport errors (`http.Client.Do`) drop request URL: URL holds developer and user passwords.
  - Cause rebuilt from URL-free parts only.
  - Dial op, network, DNS text, syscall name: kept only if stdlib word, else `(withheld)`.
  - Addresses: port only if 0-65535; IP, zone withheld.
  - DNS host, DNS server: withheld.
  - Dial, syscall, DNS errors, errno, deadline, cancel, EOF sentinels: rebuilt in original nesting and order. Cause holding several causes: rebuilt as join of kept ones, even one. Any other cause left out, its causes in its place.
  - Errno kept below 1<<16, or `syscall.ECONNREFUSED` (Windows Go: 1<<29 and above); larger errno left out, causes beside it kept.
  - Timeout answer (Timeout method, net.Error lookup), deadline (context, os), cancel, EOF matches: read from original cause, kept on rebuilt one. Rebuilt dial, syscall errors answer Timeout like originals, checked on rebuilt error itself; DNS error keeps own IsTimeout flag; differing answer rides on sanitized wrapper inside. Rebuilt cause without net.Error: sanitized wrapper answers net.Error lookup.
  - Causes read by own walk, 64 causes, 128 visits max (typed nil entries use visits): no errors.As/Is on original, no recover (docs/principles.md: recover only in round trippers, JSON decoders). Either limit reached: classification best effort; causes above unread ones treated like causes above typed nil.
  - Temporary answer: read from original url, dial error, kept on rebuilt one; typed nil below: never asked, equals timeout answer.
  - Typed nil cause, struct embedding a nil or an error with typed nil cause: never unwrapped, withheld. Cause with typed nil below: Timeout, Is methods not called, timeout answer false; stdlib url, dial, syscall errors answered from fields, DNS error from IsTimeout.
  - No cause kept: withheld error with original timeout answer.
