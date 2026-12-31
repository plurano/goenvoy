# Changelog

## [1.1.0](https://github.com/plurano/goenvoy/compare/metadata/tracking/listenbrainz/v1.0.11...metadata/tracking/listenbrainz/v1.1.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* the module path starts with `github.com/plurano/goenvoy` instead of `github.com/golusoris/goenvoy`. To switch an import, here for `arr/sonarr`, run `gofmt -w -r '"github.com/golusoris/goenvoy/arr/sonarr" -> "github.com/plurano/goenvoy/arr/sonarr"' .`, then `go get github.com/plurano/goenvoy/arr/sonarr` and `go mod tidy`. If your project has a `vendor` directory, run `go mod vendor` after them. The command changes every double-quoted string that equals the old path, so check the diff. Switch all goenvoy imports of a project together.

### Code Refactoring

* publish the remaining modules under plurano ([240d072](https://github.com/plurano/goenvoy/commit/240d072e1c60a6d876556837337f35f61d490ea9))

## [1.0.11](https://github.com/plurano/goenvoy/compare/metadata/tracking/listenbrainz/v1.0.10...metadata/tracking/listenbrainz/v1.0.11) (2026-12-30)


### Bug Fixes

* **deps:** update goenvoy modules ([#588](https://github.com/plurano/goenvoy/issues/588)) ([35559a3](https://github.com/plurano/goenvoy/commit/35559a3b62b7ebd62602b76e6497fcec0e004d6a))

## [1.0.10](https://github.com/plurano/goenvoy/compare/metadata/tracking/listenbrainz/v1.0.9...metadata/tracking/listenbrainz/v1.0.10) (2026-12-29)


### Bug Fixes

* **deps:** update goenvoy modules ([#511](https://github.com/plurano/goenvoy/issues/511)) ([d751486](https://github.com/plurano/goenvoy/commit/d751486bfb8a18bcdce5d6958faadc7b1c946108))
* mark the old module paths deprecated ([#576](https://github.com/plurano/goenvoy/issues/576)) ([e58c7b6](https://github.com/plurano/goenvoy/commit/e58c7b62c9bf92ba51bb8068353a2033ed82ad30))

## [1.0.9](https://github.com/plurano/goenvoy/compare/metadata/tracking/listenbrainz/v1.0.8...metadata/tracking/listenbrainz/v1.0.9) (2026-12-22)


### Bug Fixes

* **deps:** move to Go 1.26.12 for the net/http advisory GO-2026-7051 ([#469](https://github.com/plurano/goenvoy/issues/469)) ([6979460](https://github.com/plurano/goenvoy/commit/697946023b9317c5c27c96c616f6bf5909539826))
* keep request URLs out of request-builder errors ([#433](https://github.com/plurano/goenvoy/issues/433)) ([bed3683](https://github.com/plurano/goenvoy/commit/bed36835eb0443536351acaaa4a0f9767aa946a6))

## [1.0.8](https://github.com/plurano/goenvoy/compare/metadata/tracking/listenbrainz/v1.0.7...metadata/tracking/listenbrainz/v1.0.8) (2026-11-28)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/metadata to v1.4.5 ([#367](https://github.com/plurano/goenvoy/issues/367)) ([bb7ff30](https://github.com/plurano/goenvoy/commit/bb7ff301368a6cff3acc8a96cceb65a22e9f99f3))

## [1.0.7](https://github.com/golusoris/goenvoy/compare/metadata/tracking/listenbrainz/v1.0.6...metadata/tracking/listenbrainz/v1.0.7) (2026-11-20)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/metadata to v1.4.4 ([#332](https://github.com/golusoris/goenvoy/issues/332)) ([e992339](https://github.com/golusoris/goenvoy/commit/e992339f5d68ca31acecf2c6c3b6ee03cf457476))

## [1.0.6](https://github.com/golusoris/goenvoy/compare/metadata/tracking/listenbrainz/v1.0.5...metadata/tracking/listenbrainz/v1.0.6) (2026-11-12)


### Bug Fixes

* **deps:** move to Go 1.26.11 for the net/http advisory GO-2026-6859 ([#310](https://github.com/golusoris/goenvoy/issues/310)) ([eee19f2](https://github.com/golusoris/goenvoy/commit/eee19f20da04468690d04e67ed870cf85506218e))

## [1.0.5](https://github.com/golusoris/goenvoy/compare/metadata/tracking/listenbrainz/v1.0.4...metadata/tracking/listenbrainz/v1.0.5) (2026-11-08)


### Bug Fixes

* **metadata:** surface body close errors and bound device-token polls ([#245](https://github.com/golusoris/goenvoy/issues/245)) ([b5bf66e](https://github.com/golusoris/goenvoy/commit/b5bf66ed74122274c163836ba60242909e085f11))

## [1.0.4](https://github.com/golusoris/goenvoy/compare/metadata/tracking/listenbrainz/v1.0.3...metadata/tracking/listenbrainz/v1.0.4) (2026-10-27)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/metadata to v1.4.3 ([#194](https://github.com/golusoris/goenvoy/issues/194)) ([6054bca](https://github.com/golusoris/goenvoy/commit/6054bcae0791d621d92a038c5d52ad3d090298bb))

## [1.0.3](https://github.com/golusoris/goenvoy/compare/metadata/tracking/listenbrainz/v1.0.2...metadata/tracking/listenbrainz/v1.0.3) (2026-10-25)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/metadata to v1.4.1 ([#162](https://github.com/golusoris/goenvoy/issues/162)) ([9182fcd](https://github.com/golusoris/goenvoy/commit/9182fcdbb8b8da4c2a248386237c5f7299287094))

## [1.0.2](https://github.com/golusoris/goenvoy/compare/metadata/tracking/listenbrainz/v1.0.1...metadata/tracking/listenbrainz/v1.0.2) (2026-10-23)


### Bug Fixes

* **deps:** move to Go 1.26.10 for the crypto/x509 advisory GO-2026-6809 ([#159](https://github.com/golusoris/goenvoy/issues/159)) ([baceba1](https://github.com/golusoris/goenvoy/commit/baceba1d84672942b8ce2e9ba0cf9b879337fac1))

## [1.0.1](https://github.com/golusoris/goenvoy/compare/metadata/tracking/listenbrainz/v1.0.0...metadata/tracking/listenbrainz/v1.0.1) (2026-10-11)

### Bug Fixes

- **deps:** update module github.com/golusoris/goenvoy/metadata to v1.3.1 ([d7c9c63](https://github.com/golusoris/goenvoy/commit/d7c9c635422bda81c3a2f8703e5573a1c62b217d))
- **deps:** update module github.com/golusoris/goenvoy/metadata to v1.3.1 ([#3](https://github.com/golusoris/goenvoy/issues/3)) ([b40adc4](https://github.com/golusoris/goenvoy/commit/b40adc47018b15d3224efa758b39326f7c6f7af1))

## [1.3.0](https://github.com/golusoris/goenvoy/compare/metadata/music/listenbrainz/v1.2.0...metadata/music/listenbrainz/v1.3.0) (2026-04-15)

### Features

- add 8 new service modules (Jackett, NZBHydra2, Spotify, Deezer, IGDB, RAWG, ListenBrainz, Steam) ([2f4f16d](https://github.com/golusoris/goenvoy/commit/2f4f16d34d1b3ffa9ca71d89f9589c2442785a9a))
- **metadata:** add shared BaseClient, migrate all 27 providers, restructure movie→video ([0026baa](https://github.com/golusoris/goenvoy/commit/0026baa54634fa25c00f67d9387e8013e5d70a6e))

### Bug Fixes

- BaseClient.Delete body support, URL injection, default timeouts ([59203c0](https://github.com/golusoris/goenvoy/commit/59203c0eda4c747e89c6567b91811e0cdee46e5b))

## Earlier changes

Recorded by hand before release-please wrote these notes.

- Moved from `metadata/music/listenbrainz` to `metadata/tracking/listenbrainz`. Update imports accordingly.
