# Changelog

## [1.4.1](https://github.com/plurano/goenvoy/compare/mediaserver/v1.4.0...mediaserver/v1.4.1) (2027-01-02)


### Bug Fixes

* **kavita:** sign in with the API key header and call the live routes ([#610](https://github.com/plurano/goenvoy/issues/610)) ([7952d97](https://github.com/plurano/goenvoy/commit/7952d97784d71ff94e0641bf42531328ca9d4ea8))

## [1.4.0](https://github.com/plurano/goenvoy/compare/mediaserver/v1.3.4...mediaserver/v1.4.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* the module path starts with `github.com/plurano/goenvoy` instead of `github.com/golusoris/goenvoy`. To switch an import, here for `arr/sonarr`, run `gofmt -w -r '"github.com/golusoris/goenvoy/arr/sonarr" -> "github.com/plurano/goenvoy/arr/sonarr"' .`, then `go get github.com/plurano/goenvoy/arr/sonarr` and `go mod tidy`. If your project has a `vendor` directory, run `go mod vendor` after them. The command changes every double-quoted string that equals the old path, so check the diff. Switch all goenvoy imports of a project together.

### Code Refactoring

* publish the remaining modules under plurano ([240d072](https://github.com/plurano/goenvoy/commit/240d072e1c60a6d876556837337f35f61d490ea9))

## [1.3.4](https://github.com/plurano/goenvoy/compare/mediaserver/v1.3.3...mediaserver/v1.3.4) (2026-12-29)


### Bug Fixes

* mark the old module paths deprecated ([#576](https://github.com/plurano/goenvoy/issues/576)) ([e58c7b6](https://github.com/plurano/goenvoy/commit/e58c7b62c9bf92ba51bb8068353a2033ed82ad30))

## [1.3.3](https://github.com/plurano/goenvoy/compare/mediaserver/v1.3.2...mediaserver/v1.3.3) (2026-12-22)


### Bug Fixes

* **deps:** move to Go 1.26.12 for the net/http advisory GO-2026-7051 ([#469](https://github.com/plurano/goenvoy/issues/469)) ([6979460](https://github.com/plurano/goenvoy/commit/697946023b9317c5c27c96c616f6bf5909539826))

## [1.3.2](https://github.com/golusoris/goenvoy/compare/mediaserver/v1.3.1...mediaserver/v1.3.2) (2026-11-12)


### Bug Fixes

* **deps:** move to Go 1.26.11 for the net/http advisory GO-2026-6859 ([#310](https://github.com/golusoris/goenvoy/issues/310)) ([eee19f2](https://github.com/golusoris/goenvoy/commit/eee19f20da04468690d04e67ed870cf85506218e))

## [1.3.1](https://github.com/golusoris/goenvoy/compare/mediaserver/v1.3.0...mediaserver/v1.3.1) (2026-10-23)


### Bug Fixes

* **deps:** move to Go 1.26.10 for the crypto/x509 advisory GO-2026-6809 ([#159](https://github.com/golusoris/goenvoy/issues/159)) ([baceba1](https://github.com/golusoris/goenvoy/commit/baceba1d84672942b8ce2e9ba0cf9b879337fac1))

## [1.3.0](https://github.com/golusoris/goenvoy/compare/mediaserver/v1.2.0...mediaserver/v1.3.0) (2026-04-15)

### Features

* add mediaserver package with Plex client ([307ea9c](https://github.com/golusoris/goenvoy/commit/307ea9c2c18039b9017d48ec3925ff99db117537))

### Code Refactoring

* move stash/ to mediaserver/stash/ ([54e10dd](https://github.com/golusoris/goenvoy/commit/54e10ddd0a087142fdaf46f01761a9121734366a))
