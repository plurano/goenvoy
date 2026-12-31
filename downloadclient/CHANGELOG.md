# Changelog

## [1.5.0](https://github.com/plurano/goenvoy/compare/downloadclient/v1.4.4...downloadclient/v1.5.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* the module path starts with `github.com/plurano/goenvoy` instead of `github.com/golusoris/goenvoy`. To switch an import, here for `arr/sonarr`, run `gofmt -w -r '"github.com/golusoris/goenvoy/arr/sonarr" -> "github.com/plurano/goenvoy/arr/sonarr"' .`, then `go get github.com/plurano/goenvoy/arr/sonarr` and `go mod tidy`. If your project has a `vendor` directory, run `go mod vendor` after them. The command changes every double-quoted string that equals the old path, so check the diff. Switch all goenvoy imports of a project together.

### Code Refactoring

* publish the remaining modules under plurano ([240d072](https://github.com/plurano/goenvoy/commit/240d072e1c60a6d876556837337f35f61d490ea9))

## [1.4.4](https://github.com/plurano/goenvoy/compare/downloadclient/v1.4.3...downloadclient/v1.4.4) (2026-12-29)


### Bug Fixes

* mark the old module paths deprecated ([#576](https://github.com/plurano/goenvoy/issues/576)) ([e58c7b6](https://github.com/plurano/goenvoy/commit/e58c7b62c9bf92ba51bb8068353a2033ed82ad30))

## [1.4.3](https://github.com/plurano/goenvoy/compare/downloadclient/v1.4.2...downloadclient/v1.4.3) (2026-12-22)


### Bug Fixes

* **deps:** move to Go 1.26.12 for the net/http advisory GO-2026-7051 ([#469](https://github.com/plurano/goenvoy/issues/469)) ([6979460](https://github.com/plurano/goenvoy/commit/697946023b9317c5c27c96c616f6bf5909539826))

## [1.4.2](https://github.com/golusoris/goenvoy/compare/downloadclient/v1.4.1...downloadclient/v1.4.2) (2026-11-12)


### Bug Fixes

* **deps:** move to Go 1.26.11 for the net/http advisory GO-2026-6859 ([#310](https://github.com/golusoris/goenvoy/issues/310)) ([eee19f2](https://github.com/golusoris/goenvoy/commit/eee19f20da04468690d04e67ed870cf85506218e))

## [1.4.1](https://github.com/golusoris/goenvoy/compare/downloadclient/v1.4.0...downloadclient/v1.4.1) (2026-10-23)


### Bug Fixes

* **deps:** move to Go 1.26.10 for the crypto/x509 advisory GO-2026-6809 ([#159](https://github.com/golusoris/goenvoy/issues/159)) ([baceba1](https://github.com/golusoris/goenvoy/commit/baceba1d84672942b8ce2e9ba0cf9b879337fac1))

## [1.4.0](https://github.com/golusoris/goenvoy/compare/downloadclient/v1.3.0...downloadclient/v1.4.0) (2026-10-17)

### Features

* **downloadclient/queue:** add a unified read-only queue snapshot ([#100](https://github.com/golusoris/goenvoy/issues/100)) ([9dbe5a3](https://github.com/golusoris/goenvoy/commit/9dbe5a3961e13c99da1602a2501de57d75cc2fb7))

## [1.3.0](https://github.com/golusoris/goenvoy/compare/downloadclient/v1.2.0...downloadclient/v1.3.0) (2026-04-15)

### Features

* bootstrap monorepo with category base modules ([ffd24fc](https://github.com/golusoris/goenvoy/commit/ffd24fc22b716b41b4a8d27a2ab80950f2c825b7))
