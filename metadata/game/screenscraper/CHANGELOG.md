# Changelog

## [2.1.0](https://github.com/plurano/goenvoy/compare/metadata/game/screenscraper/v2.0.11...metadata/game/screenscraper/v2.1.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* the module path starts with `github.com/plurano/goenvoy` instead of `github.com/golusoris/goenvoy`. To switch an import, here for `arr/sonarr`, run `gofmt -w -r '"github.com/golusoris/goenvoy/arr/sonarr" -> "github.com/plurano/goenvoy/arr/sonarr"' .`, then `go get github.com/plurano/goenvoy/arr/sonarr` and `go mod tidy`. If your project has a `vendor` directory, run `go mod vendor` after them. The command changes every double-quoted string that equals the old path, so check the diff. Switch all goenvoy imports of a project together.

### Code Refactoring

* publish the remaining modules under plurano ([240d072](https://github.com/plurano/goenvoy/commit/240d072e1c60a6d876556837337f35f61d490ea9))

## [2.0.11](https://github.com/plurano/goenvoy/compare/metadata/game/screenscraper/v2.0.10...metadata/game/screenscraper/v2.0.11) (2026-12-30)


### Bug Fixes

* **deps:** update goenvoy modules ([#588](https://github.com/plurano/goenvoy/issues/588)) ([35559a3](https://github.com/plurano/goenvoy/commit/35559a3b62b7ebd62602b76e6497fcec0e004d6a))

## [2.0.10](https://github.com/plurano/goenvoy/compare/metadata/game/screenscraper/v2.0.9...metadata/game/screenscraper/v2.0.10) (2026-12-29)


### Bug Fixes

* **deps:** update goenvoy modules ([#511](https://github.com/plurano/goenvoy/issues/511)) ([d751486](https://github.com/plurano/goenvoy/commit/d751486bfb8a18bcdce5d6958faadc7b1c946108))
* mark the old module paths deprecated ([#576](https://github.com/plurano/goenvoy/issues/576)) ([e58c7b6](https://github.com/plurano/goenvoy/commit/e58c7b62c9bf92ba51bb8068353a2033ed82ad30))

## [2.0.9](https://github.com/plurano/goenvoy/compare/metadata/game/screenscraper/v2.0.8...metadata/game/screenscraper/v2.0.9) (2026-12-22)


### Bug Fixes

* **deps:** move to Go 1.26.12 for the net/http advisory GO-2026-7051 ([#469](https://github.com/plurano/goenvoy/issues/469)) ([6979460](https://github.com/plurano/goenvoy/commit/697946023b9317c5c27c96c616f6bf5909539826))
* keep credentials out of transport errors (errors.As no longer finds *url.Error; use net.Error) ([8cae18a](https://github.com/plurano/goenvoy/commit/8cae18a16b23c451521bdfc69eccdb81f360ca90))
* keep request URLs out of request-builder errors ([#433](https://github.com/plurano/goenvoy/issues/433)) ([bed3683](https://github.com/plurano/goenvoy/commit/bed36835eb0443536351acaaa4a0f9767aa946a6))

## [2.0.8](https://github.com/plurano/goenvoy/compare/metadata/game/screenscraper/v2.0.7...metadata/game/screenscraper/v2.0.8) (2026-11-28)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/metadata to v1.4.5 ([#367](https://github.com/plurano/goenvoy/issues/367)) ([bb7ff30](https://github.com/plurano/goenvoy/commit/bb7ff301368a6cff3acc8a96cceb65a22e9f99f3))

## [2.0.7](https://github.com/golusoris/goenvoy/compare/metadata/game/screenscraper/v2.0.6...metadata/game/screenscraper/v2.0.7) (2026-11-20)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/metadata to v1.4.4 ([#332](https://github.com/golusoris/goenvoy/issues/332)) ([e992339](https://github.com/golusoris/goenvoy/commit/e992339f5d68ca31acecf2c6c3b6ee03cf457476))

## [2.0.6](https://github.com/golusoris/goenvoy/compare/metadata/game/screenscraper/v2.0.5...metadata/game/screenscraper/v2.0.6) (2026-11-12)


### Bug Fixes

* **deps:** move to Go 1.26.11 for the net/http advisory GO-2026-6859 ([#310](https://github.com/golusoris/goenvoy/issues/310)) ([eee19f2](https://github.com/golusoris/goenvoy/commit/eee19f20da04468690d04e67ed870cf85506218e))

## [2.0.5](https://github.com/golusoris/goenvoy/compare/metadata/game/screenscraper/v2.0.4...metadata/game/screenscraper/v2.0.5) (2026-11-08)


### Bug Fixes

* **metadata:** surface body close errors and bound device-token polls ([#245](https://github.com/golusoris/goenvoy/issues/245)) ([b5bf66e](https://github.com/golusoris/goenvoy/commit/b5bf66ed74122274c163836ba60242909e085f11))

## [2.0.4](https://github.com/golusoris/goenvoy/compare/metadata/game/screenscraper/v2.0.3...metadata/game/screenscraper/v2.0.4) (2026-10-27)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/metadata to v1.4.3 ([#194](https://github.com/golusoris/goenvoy/issues/194)) ([6054bca](https://github.com/golusoris/goenvoy/commit/6054bcae0791d621d92a038c5d52ad3d090298bb))

## [2.0.3](https://github.com/golusoris/goenvoy/compare/metadata/game/screenscraper/v2.0.2...metadata/game/screenscraper/v2.0.3) (2026-10-25)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/metadata to v1.4.1 ([#162](https://github.com/golusoris/goenvoy/issues/162)) ([9182fcd](https://github.com/golusoris/goenvoy/commit/9182fcdbb8b8da4c2a248386237c5f7299287094))

## [2.0.2](https://github.com/golusoris/goenvoy/compare/metadata/game/screenscraper/v2.0.1...metadata/game/screenscraper/v2.0.2) (2026-10-23)


### Bug Fixes

* **deps:** move to Go 1.26.10 for the crypto/x509 advisory GO-2026-6809 ([#159](https://github.com/golusoris/goenvoy/issues/159)) ([baceba1](https://github.com/golusoris/goenvoy/commit/baceba1d84672942b8ce2e9ba0cf9b879337fac1))

## [2.0.1](https://github.com/golusoris/goenvoy/compare/metadata/game/screenscraper/v2.0.0...metadata/game/screenscraper/v2.0.1) (2026-10-11)

### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/metadata to v1.3.1 ([d7c9c63](https://github.com/golusoris/goenvoy/commit/d7c9c635422bda81c3a2f8703e5573a1c62b217d))
* **deps:** update module github.com/golusoris/goenvoy/metadata to v1.3.1 ([#3](https://github.com/golusoris/goenvoy/issues/3)) ([b40adc4](https://github.com/golusoris/goenvoy/commit/b40adc47018b15d3224efa758b39326f7c6f7af1))

## [2.0.0](https://github.com/golusoris/goenvoy/compare/metadata/game/screenscraper/v1.0.0...metadata/game/screenscraper/v2.0.0) (2026-06-19)

### ⚠ BREAKING CHANGES

* import paths gain a /v2 suffix.
* **screenscraper:** unify option type from ...any to typed Option

### Features

* bump screenscraper and flaresolverr to /v2 (missed in the major sweep) ([8207981](https://github.com/golusoris/goenvoy/commit/8207981eb47230b6b2bf341198fe89d35fd7de3d))

### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/metadata to v1.3.0 ([#65](https://github.com/golusoris/goenvoy/issues/65)) ([127fc2d](https://github.com/golusoris/goenvoy/commit/127fc2df0eef17326e41cd0ed1a46011ff3811fe))
* guard nil search params and encode OpenSubtitles parent filters ([5fe5b7b](https://github.com/golusoris/goenvoy/commit/5fe5b7b87c3c5518376bc1718ec7d80bba2737ee))
* **screenscraper:** unify option type from ...any to typed Option ([7f161dd](https://github.com/golusoris/goenvoy/commit/7f161dda6747950b87ffe9c174d62e8adf1d3c5e))
