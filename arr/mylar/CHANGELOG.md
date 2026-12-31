# Changelog

## [3.1.0](https://github.com/plurano/goenvoy/compare/arr/mylar/v3.0.7...arr/mylar/v3.1.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* the module path starts with `github.com/plurano/goenvoy` instead of `github.com/golusoris/goenvoy`. To switch an import, here for `arr/sonarr`, run `gofmt -w -r '"github.com/golusoris/goenvoy/arr/sonarr" -> "github.com/plurano/goenvoy/arr/sonarr"' .`, then `go get github.com/plurano/goenvoy/arr/sonarr` and `go mod tidy`. If your project has a `vendor` directory, run `go mod vendor` after them. The command changes every double-quoted string that equals the old path, so check the diff. Switch all goenvoy imports of a project together.

### Code Refactoring

* publish the remaining modules under plurano ([240d072](https://github.com/plurano/goenvoy/commit/240d072e1c60a6d876556837337f35f61d490ea9))

## [3.0.7](https://github.com/plurano/goenvoy/compare/arr/mylar/v3.0.6...arr/mylar/v3.0.7) (2026-12-29)


### Bug Fixes

* mark the old module paths deprecated ([#576](https://github.com/plurano/goenvoy/issues/576)) ([e58c7b6](https://github.com/plurano/goenvoy/commit/e58c7b62c9bf92ba51bb8068353a2033ed82ad30))

## [3.0.6](https://github.com/plurano/goenvoy/compare/arr/mylar/v3.0.5...arr/mylar/v3.0.6) (2026-12-22)


### Bug Fixes

* **deps:** move to Go 1.26.12 for the net/http advisory GO-2026-7051 ([#469](https://github.com/plurano/goenvoy/issues/469)) ([6979460](https://github.com/plurano/goenvoy/commit/697946023b9317c5c27c96c616f6bf5909539826))

## [3.0.5](https://github.com/plurano/goenvoy/compare/arr/mylar/v3.0.4...arr/mylar/v3.0.5) (2026-11-28)


### Bug Fixes

* **arr,mediaserver:** close redaction gaps found in post-merge review ([#348](https://github.com/plurano/goenvoy/issues/348)) ([6293971](https://github.com/plurano/goenvoy/commit/62939717c1adf2a5314b11099e97d70933563340))

## [3.0.4](https://github.com/golusoris/goenvoy/compare/arr/mylar/v3.0.3...arr/mylar/v3.0.4) (2026-11-20)


### Bug Fixes

* **arr/mylar:** redact API key in errors ([4763809](https://github.com/golusoris/goenvoy/commit/47638099acd11d452e19de4c71a68a93efe09de6))

## [3.0.3](https://github.com/golusoris/goenvoy/compare/arr/mylar/v3.0.2...arr/mylar/v3.0.3) (2026-11-12)


### Bug Fixes

* **deps:** move to Go 1.26.11 for the net/http advisory GO-2026-6859 ([#310](https://github.com/golusoris/goenvoy/issues/310)) ([eee19f2](https://github.com/golusoris/goenvoy/commit/eee19f20da04468690d04e67ed870cf85506218e))

## [3.0.2](https://github.com/golusoris/goenvoy/compare/arr/mylar/v3.0.1...arr/mylar/v3.0.2) (2026-10-26)


### Bug Fixes

* give every default HTTP client a private transport pool ([#183](https://github.com/golusoris/goenvoy/issues/183)) ([367d63f](https://github.com/golusoris/goenvoy/commit/367d63f8cecc2de3c4fc98a1e3d3f69c11c5080c))

## [3.0.1](https://github.com/golusoris/goenvoy/compare/arr/mylar/v3.0.0...arr/mylar/v3.0.1) (2026-10-23)


### Bug Fixes

* **deps:** move to Go 1.26.10 for the crypto/x509 advisory GO-2026-6809 ([#159](https://github.com/golusoris/goenvoy/issues/159)) ([baceba1](https://github.com/golusoris/goenvoy/commit/baceba1d84672942b8ce2e9ba0cf9b879337fac1))

## [3.0.0](https://github.com/golusoris/goenvoy/compare/arr/mylar/v2.1.0...arr/mylar/v3.0.0) (2026-06-19)

### ⚠ BREAKING CHANGES

- client import paths gain a major-version suffix.
- constructor sweep — 23 modules return (*Client, error)

### Features

- bump module major versions for 22 clients with breaking constructors ([7309996](https://github.com/golusoris/goenvoy/commit/73099965d27223a3ebd5d65a0cf61b1ac21770c0))
- constructor sweep — 23 modules return (*Client, error) ([2d37053](https://github.com/golusoris/goenvoy/commit/2d37053ff32101d4bd51aaf0247a87fc22b7368f))

## [2.1.0](https://github.com/golusoris/goenvoy/compare/arr/mylar/v2.0.0...arr/mylar/v2.1.0) (2026-04-15)

### Features

- add 8 new service modules ([5e07309](https://github.com/golusoris/goenvoy/commit/5e0730980c41255ae89a2c6fd00690bcf7430e62))

### Bug Fixes

- BaseClient.Delete body support, URL injection, default timeouts ([59203c0](https://github.com/golusoris/goenvoy/commit/59203c0eda4c747e89c6567b91811e0cdee46e5b))

## Earlier changes

Recorded by hand before release-please wrote these notes.

- **BREAKING:** `New` now returns `(*Client, error)` and validates baseURL. Callers must check the error.
