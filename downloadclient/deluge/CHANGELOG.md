# Changelog

## [2.1.0](https://github.com/plurano/goenvoy/compare/downloadclient/deluge/v2.0.8...downloadclient/deluge/v2.1.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* the module path starts with `github.com/plurano/goenvoy` instead of `github.com/golusoris/goenvoy`. To switch an import, here for `arr/v2`, run `gofmt -w -r '"github.com/golusoris/goenvoy/arr/v2" -> "github.com/plurano/goenvoy/arr/v2"' .`, then `go get github.com/plurano/goenvoy/arr/v2` and `go mod tidy`. If your project has a `vendor` directory, run `go mod vendor` after them. The command changes every double-quoted string that equals the old path, so check the diff. If you use a service client or `downloadclient/queue`, wait for its next release and switch both together.

### Code Refactoring

* publish the shared base modules under plurano ([#590](https://github.com/plurano/goenvoy/issues/590)) ([c792370](https://github.com/plurano/goenvoy/commit/c7923700afb53f648326f1d2671c58198ba0f8fa))

## [2.0.8](https://github.com/plurano/goenvoy/compare/downloadclient/deluge/v2.0.7...downloadclient/deluge/v2.0.8) (2026-12-29)


### Bug Fixes

* mark the old module paths deprecated ([#576](https://github.com/plurano/goenvoy/issues/576)) ([e58c7b6](https://github.com/plurano/goenvoy/commit/e58c7b62c9bf92ba51bb8068353a2033ed82ad30))

## [2.0.7](https://github.com/plurano/goenvoy/compare/downloadclient/deluge/v2.0.6...downloadclient/deluge/v2.0.7) (2026-12-22)


### Bug Fixes

* **deps:** move to Go 1.26.12 for the net/http advisory GO-2026-7051 ([#469](https://github.com/plurano/goenvoy/issues/469)) ([6979460](https://github.com/plurano/goenvoy/commit/697946023b9317c5c27c96c616f6bf5909539826))
* keep base URLs and parse errors out of client errors ([1e52374](https://github.com/plurano/goenvoy/commit/1e5237465713552b9f081130c943c1c1025216e3))
* keep request URLs out of request-builder errors ([#433](https://github.com/plurano/goenvoy/issues/433)) ([bed3683](https://github.com/plurano/goenvoy/commit/bed36835eb0443536351acaaa4a0f9767aa946a6))

## [2.0.6](https://github.com/golusoris/goenvoy/compare/downloadclient/deluge/v2.0.5...downloadclient/deluge/v2.0.6) (2026-11-12)


### Bug Fixes

* **deps:** move to Go 1.26.11 for the net/http advisory GO-2026-6859 ([#310](https://github.com/golusoris/goenvoy/issues/310)) ([eee19f2](https://github.com/golusoris/goenvoy/commit/eee19f20da04468690d04e67ed870cf85506218e))

## [2.0.5](https://github.com/golusoris/goenvoy/compare/downloadclient/deluge/v2.0.4...downloadclient/deluge/v2.0.5) (2026-11-08)


### Bug Fixes

* handle error returns that were assigned to blank ([#278](https://github.com/golusoris/goenvoy/issues/278)) ([aa1f0dc](https://github.com/golusoris/goenvoy/commit/aa1f0dce6bf56f7fe65dcdcd782e8fa20a6f3e29))

## [2.0.4](https://github.com/golusoris/goenvoy/compare/downloadclient/deluge/v2.0.3...downloadclient/deluge/v2.0.4) (2026-10-27)


### Bug Fixes

* **downloadclient/deluge:** read the version from Deluge 2 daemons ([#217](https://github.com/golusoris/goenvoy/issues/217)) ([ae66e0c](https://github.com/golusoris/goenvoy/commit/ae66e0c664f5caed8f3261f60c41084b41748f55))

## [2.0.3](https://github.com/golusoris/goenvoy/compare/downloadclient/deluge/v2.0.2...downloadclient/deluge/v2.0.3) (2026-10-26)


### Bug Fixes

* give every default HTTP client a private transport pool ([#183](https://github.com/golusoris/goenvoy/issues/183)) ([367d63f](https://github.com/golusoris/goenvoy/commit/367d63f8cecc2de3c4fc98a1e3d3f69c11c5080c))

## [2.0.2](https://github.com/golusoris/goenvoy/compare/downloadclient/deluge/v2.0.1...downloadclient/deluge/v2.0.2) (2026-10-23)


### Bug Fixes

* **deps:** move to Go 1.26.10 for the crypto/x509 advisory GO-2026-6809 ([#159](https://github.com/golusoris/goenvoy/issues/159)) ([baceba1](https://github.com/golusoris/goenvoy/commit/baceba1d84672942b8ce2e9ba0cf9b879337fac1))

## [2.0.1](https://github.com/golusoris/goenvoy/compare/downloadclient/deluge/v2.0.0...downloadclient/deluge/v2.0.1) (2026-10-19)

### Bug Fixes

- **lint:** hold every Go file to the HISS-04 complexity limits ([#142](https://github.com/golusoris/goenvoy/issues/142)) ([2e5dea9](https://github.com/golusoris/goenvoy/commit/2e5dea9437444f670c5a628a35f8cc11e4883d46)), closes [#76](https://github.com/golusoris/goenvoy/issues/76)

## [2.0.0](https://github.com/golusoris/goenvoy/compare/downloadclient/deluge/v1.3.0...downloadclient/deluge/v2.0.0) (2026-06-19)

### ⚠ BREAKING CHANGES

- client import paths gain a major-version suffix.
- constructor sweep — 23 modules return (*Client, error)

### Features

- bump module major versions for 22 clients with breaking constructors ([7309996](https://github.com/golusoris/goenvoy/commit/73099965d27223a3ebd5d65a0cf61b1ac21770c0))
- constructor sweep — 23 modules return (*Client, error) ([2d37053](https://github.com/golusoris/goenvoy/commit/2d37053ff32101d4bd51aaf0247a87fc22b7368f))

## [1.3.0](https://github.com/golusoris/goenvoy/compare/downloadclient/deluge/v1.2.0...downloadclient/deluge/v1.3.0) (2026-04-15)

### Features

- add download client modules (qBittorrent, Transmission, Deluge, SABnzbd, NZBGet, rTorrent) ([51326c8](https://github.com/golusoris/goenvoy/commit/51326c876638f6fb30f6b27b4a4c78726e6c4f98))

### Bug Fixes

- remove dead Version struct in deluge, add json tag to anilist APIError ([d992a4b](https://github.com/golusoris/goenvoy/commit/d992a4bd3c4e79e817b6fbf21a8b84ba8f916168))

## Earlier changes

Recorded by hand before release-please wrote these notes.

- **BREAKING:** `New` now returns `(*Client, error)` and validates the base URL. Callers must check the error.
