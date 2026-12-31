# Changelog

## [3.4.0](https://github.com/plurano/goenvoy/compare/mediaserver/jellyfin/v3.3.4...mediaserver/jellyfin/v3.4.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* the module path starts with `github.com/plurano/goenvoy` instead of `github.com/golusoris/goenvoy`. To switch an import, here for `arr/sonarr`, run `gofmt -w -r '"github.com/golusoris/goenvoy/arr/sonarr" -> "github.com/plurano/goenvoy/arr/sonarr"' .`, then `go get github.com/plurano/goenvoy/arr/sonarr` and `go mod tidy`. If your project has a `vendor` directory, run `go mod vendor` after them. The command changes every double-quoted string that equals the old path, so check the diff. Switch all goenvoy imports of a project together.

### Code Refactoring

* publish the remaining modules under plurano ([240d072](https://github.com/plurano/goenvoy/commit/240d072e1c60a6d876556837337f35f61d490ea9))

## [3.3.4](https://github.com/plurano/goenvoy/compare/mediaserver/jellyfin/v3.3.3...mediaserver/jellyfin/v3.3.4) (2026-12-31)


### Bug Fixes

* **jellyfin:** keep the Quick Connect secret and code out of errors (errors.As no longer finds *url.Error; use net.Error) ([5b5b373](https://github.com/plurano/goenvoy/commit/5b5b3735bc515b5d4efe66dfb5b2ccf435603031))

## [3.3.3](https://github.com/plurano/goenvoy/compare/mediaserver/jellyfin/v3.3.2...mediaserver/jellyfin/v3.3.3) (2026-12-29)


### Bug Fixes

* mark the old module paths deprecated ([#576](https://github.com/plurano/goenvoy/issues/576)) ([e58c7b6](https://github.com/plurano/goenvoy/commit/e58c7b62c9bf92ba51bb8068353a2033ed82ad30))

## [3.3.2](https://github.com/plurano/goenvoy/compare/mediaserver/jellyfin/v3.3.1...mediaserver/jellyfin/v3.3.2) (2026-12-22)


### Bug Fixes

* **deps:** move to Go 1.26.12 for the net/http advisory GO-2026-7051 ([#469](https://github.com/plurano/goenvoy/issues/469)) ([6979460](https://github.com/plurano/goenvoy/commit/697946023b9317c5c27c96c616f6bf5909539826))
* keep base URLs and parse errors out of client errors ([1e52374](https://github.com/plurano/goenvoy/commit/1e5237465713552b9f081130c943c1c1025216e3))
* keep request URLs out of request-builder errors ([#433](https://github.com/plurano/goenvoy/issues/433)) ([bed3683](https://github.com/plurano/goenvoy/commit/bed36835eb0443536351acaaa4a0f9767aa946a6))

## [3.3.1](https://github.com/golusoris/goenvoy/compare/mediaserver/jellyfin/v3.3.0...mediaserver/jellyfin/v3.3.1) (2026-11-12)


### Bug Fixes

* **deps:** move to Go 1.26.11 for the net/http advisory GO-2026-6859 ([#310](https://github.com/golusoris/goenvoy/issues/310)) ([eee19f2](https://github.com/golusoris/goenvoy/commit/eee19f20da04468690d04e67ed870cf85506218e))

## [3.3.0](https://github.com/golusoris/goenvoy/compare/mediaserver/jellyfin/v3.2.0...mediaserver/jellyfin/v3.3.0) (2026-10-26)


### Features

* **mediaserver/jellyfin:** add QuickConnect, GetUser and parental policy fields ([#197](https://github.com/golusoris/goenvoy/issues/197)) ([2f67c56](https://github.com/golusoris/goenvoy/commit/2f67c560a85637cb1a4765cd63db9e7dbac2d0a4))


### Bug Fixes

* give every default HTTP client a private transport pool ([#183](https://github.com/golusoris/goenvoy/issues/183)) ([367d63f](https://github.com/golusoris/goenvoy/commit/367d63f8cecc2de3c4fc98a1e3d3f69c11c5080c))

## [3.2.0](https://github.com/golusoris/goenvoy/compare/mediaserver/jellyfin/v3.1.0...mediaserver/jellyfin/v3.2.0) (2026-10-25)


### Features

* **mediaserver:** add ProviderIDs to Jellyfin and Emby BaseItemDto ([#182](https://github.com/golusoris/goenvoy/issues/182)) ([4e7f84c](https://github.com/golusoris/goenvoy/commit/4e7f84ceba8a209fd57b0e94db2c4e50fd22ebe8))

## [3.1.0](https://github.com/golusoris/goenvoy/compare/mediaserver/jellyfin/v3.0.2...mediaserver/jellyfin/v3.1.0) (2026-10-23)


### Features

* add watch state, Jellyfin collection writes and Seerr Jellyfin users ([#173](https://github.com/golusoris/goenvoy/issues/173)) ([f653416](https://github.com/golusoris/goenvoy/commit/f65341610b27a2780933aed3bf2dee73937a3c7e))

## [3.0.2](https://github.com/golusoris/goenvoy/compare/mediaserver/jellyfin/v3.0.1...mediaserver/jellyfin/v3.0.2) (2026-10-23)


### Bug Fixes

* **deps:** move to Go 1.26.10 for the crypto/x509 advisory GO-2026-6809 ([#159](https://github.com/golusoris/goenvoy/issues/159)) ([baceba1](https://github.com/golusoris/goenvoy/commit/baceba1d84672942b8ce2e9ba0cf9b879337fac1))

## [3.0.1](https://github.com/golusoris/goenvoy/compare/mediaserver/jellyfin/v3.0.0...mediaserver/jellyfin/v3.0.1) (2026-10-19)

### Bug Fixes

- **lint:** hold every Go file to the HISS-04 complexity limits ([#142](https://github.com/golusoris/goenvoy/issues/142)) ([2e5dea9](https://github.com/golusoris/goenvoy/commit/2e5dea9437444f670c5a628a35f8cc11e4883d46)), closes [#76](https://github.com/golusoris/goenvoy/issues/76)

## [3.0.0](https://github.com/golusoris/goenvoy/compare/mediaserver/jellyfin/v2.1.0...mediaserver/jellyfin/v3.0.0) (2026-06-19)

### ⚠ BREAKING CHANGES

- client import paths gain a major-version suffix.

### Features

- bump module major versions for 22 clients with breaking constructors ([7309996](https://github.com/golusoris/goenvoy/commit/73099965d27223a3ebd5d65a0cf61b1ac21770c0))
- **mediaserver:** add WithUserAgent option to 9 modules ([adf9382](https://github.com/golusoris/goenvoy/commit/adf938267b8e32cdc137d9db8571def6512010bf))

## [2.1.0](https://github.com/golusoris/goenvoy/compare/mediaserver/jellyfin/v2.0.0...mediaserver/jellyfin/v2.1.0) (2026-04-15)

### Features

- **mediaserver:** add Jellyfin and Emby clients ([af809d3](https://github.com/golusoris/goenvoy/commit/af809d33c5f3028f1829c7708a72aab94472930d))

## Earlier changes

Recorded by hand before release-please wrote these notes.

- **BREAKING:** `New` now returns `(*Client, error)` and validates baseURL. Callers must check the error.
- Add WithUserAgent option.
