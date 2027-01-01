# Changelog

## [1.2.0](https://github.com/plurano/goenvoy/compare/arr/cleanuparr/v1.1.5...arr/cleanuparr/v1.2.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* the module path starts with `github.com/plurano/goenvoy` instead of `github.com/golusoris/goenvoy`. To switch an import, here for `arr/sonarr`, run `gofmt -w -r '"github.com/golusoris/goenvoy/arr/sonarr" -> "github.com/plurano/goenvoy/arr/sonarr"' .`, then `go get github.com/plurano/goenvoy/arr/sonarr` and `go mod tidy`. If your project has a `vendor` directory, run `go mod vendor` after them. The command changes every double-quoted string that equals the old path, so check the diff. Switch all goenvoy imports of a project together.

### Code Refactoring

* publish the remaining modules under plurano ([240d072](https://github.com/plurano/goenvoy/commit/240d072e1c60a6d876556837337f35f61d490ea9))

## [1.1.5](https://github.com/plurano/goenvoy/compare/arr/cleanuparr/v1.1.4...arr/cleanuparr/v1.1.5) (2026-12-30)


### Bug Fixes

* **deps:** update goenvoy modules ([#588](https://github.com/plurano/goenvoy/issues/588)) ([35559a3](https://github.com/plurano/goenvoy/commit/35559a3b62b7ebd62602b76e6497fcec0e004d6a))

## [1.1.4](https://github.com/plurano/goenvoy/compare/arr/cleanuparr/v1.1.3...arr/cleanuparr/v1.1.4) (2026-12-29)


### Bug Fixes

* **deps:** update goenvoy modules ([#511](https://github.com/plurano/goenvoy/issues/511)) ([d751486](https://github.com/plurano/goenvoy/commit/d751486bfb8a18bcdce5d6958faadc7b1c946108))
* mark the old module paths deprecated ([#576](https://github.com/plurano/goenvoy/issues/576)) ([e58c7b6](https://github.com/plurano/goenvoy/commit/e58c7b62c9bf92ba51bb8068353a2033ed82ad30))

## [1.1.3](https://github.com/plurano/goenvoy/compare/arr/cleanuparr/v1.1.2...arr/cleanuparr/v1.1.3) (2026-12-22)


### Bug Fixes

* **deps:** move to Go 1.26.12 for the net/http advisory GO-2026-7051 ([#469](https://github.com/plurano/goenvoy/issues/469)) ([6979460](https://github.com/plurano/goenvoy/commit/697946023b9317c5c27c96c616f6bf5909539826))
* **deps:** update module github.com/golusoris/goenvoy/arr/v2 to v2.7.0 ([#421](https://github.com/plurano/goenvoy/issues/421)) ([247102e](https://github.com/plurano/goenvoy/commit/247102e1e9143eef206f70109c347a898929dd1a))

## [1.1.2](https://github.com/golusoris/goenvoy/compare/arr/cleanuparr/v1.1.1...arr/cleanuparr/v1.1.2) (2026-11-20)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/arr/v2 to v2.6.3 ([#312](https://github.com/golusoris/goenvoy/issues/312)) ([f359bd3](https://github.com/golusoris/goenvoy/commit/f359bd31dbc28461a14b7144da92702fe6fbacfa))

## [1.1.1](https://github.com/golusoris/goenvoy/compare/arr/cleanuparr/v1.1.0...arr/cleanuparr/v1.1.1) (2026-11-12)


### Bug Fixes

* **deps:** move to Go 1.26.11 for the net/http advisory GO-2026-6859 ([#310](https://github.com/golusoris/goenvoy/issues/310)) ([eee19f2](https://github.com/golusoris/goenvoy/commit/eee19f20da04468690d04e67ed870cf85506218e))

## [1.1.0](https://github.com/golusoris/goenvoy/compare/arr/cleanuparr/v1.0.4...arr/cleanuparr/v1.1.0) (2026-10-27)


### Features

* **arr/cleanuparr:** read the Seeker, general and arr configuration ([#216](https://github.com/golusoris/goenvoy/issues/216)) ([8fc9cb7](https://github.com/golusoris/goenvoy/commit/8fc9cb7aa83f27331c14fbbf529d779b800b9d3c))

## [1.0.4](https://github.com/golusoris/goenvoy/compare/arr/cleanuparr/v1.0.3...arr/cleanuparr/v1.0.4) (2026-10-27)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/arr/v2 to v2.6.2 ([#188](https://github.com/golusoris/goenvoy/issues/188)) ([8e38d2d](https://github.com/golusoris/goenvoy/commit/8e38d2d9ab3b324abdcb21630aed26e8bbcc8ce4))

## [1.0.3](https://github.com/golusoris/goenvoy/compare/arr/cleanuparr/v1.0.2...arr/cleanuparr/v1.0.3) (2026-10-25)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/arr/v2 to v2.6.0 ([#158](https://github.com/golusoris/goenvoy/issues/158)) ([241bfd7](https://github.com/golusoris/goenvoy/commit/241bfd7f6f13ec41ac18b28c73776ae40d368a7a))

## [1.0.2](https://github.com/golusoris/goenvoy/compare/arr/cleanuparr/v1.0.1...arr/cleanuparr/v1.0.2) (2026-10-23)


### Bug Fixes

* **deps:** move to Go 1.26.10 for the crypto/x509 advisory GO-2026-6809 ([#159](https://github.com/golusoris/goenvoy/issues/159)) ([baceba1](https://github.com/golusoris/goenvoy/commit/baceba1d84672942b8ce2e9ba0cf9b879337fac1))

## [1.0.1](https://github.com/golusoris/goenvoy/compare/arr/cleanuparr/v1.0.0...arr/cleanuparr/v1.0.1) (2026-10-19)

### Bug Fixes

* **lint:** hold every Go file to the HISS-04 complexity limits ([#142](https://github.com/golusoris/goenvoy/issues/142)) ([2e5dea9](https://github.com/golusoris/goenvoy/commit/2e5dea9437444f670c5a628a35f8cc11e4883d46)), closes [#76](https://github.com/golusoris/goenvoy/issues/76)

## 1.0.0 (2026-10-17)

### Features

* **arr/cleanuparr:** add a read-only Cleanuparr client ([#97](https://github.com/golusoris/goenvoy/issues/97)) ([5afd85d](https://github.com/golusoris/goenvoy/commit/5afd85d612c57d1ab46a27e5743c7b059772582c))
