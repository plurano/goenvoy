# Changelog

## [1.4.0](https://github.com/plurano/goenvoy/compare/metadata/tracking/trakt/v1.3.13...metadata/tracking/trakt/v1.4.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* the module path starts with `github.com/plurano/goenvoy` instead of `github.com/golusoris/goenvoy`. To switch an import, here for `arr/sonarr`, run `gofmt -w -r '"github.com/golusoris/goenvoy/arr/sonarr" -> "github.com/plurano/goenvoy/arr/sonarr"' .`, then `go get github.com/plurano/goenvoy/arr/sonarr` and `go mod tidy`. If your project has a `vendor` directory, run `go mod vendor` after them. The command changes every double-quoted string that equals the old path, so check the diff. Switch all goenvoy imports of a project together.

### Code Refactoring

* publish the remaining modules under plurano ([240d072](https://github.com/plurano/goenvoy/commit/240d072e1c60a6d876556837337f35f61d490ea9))

## [1.3.13](https://github.com/plurano/goenvoy/compare/metadata/tracking/trakt/v1.3.12...metadata/tracking/trakt/v1.3.13) (2026-12-30)


### Bug Fixes

* **deps:** update goenvoy modules ([#588](https://github.com/plurano/goenvoy/issues/588)) ([35559a3](https://github.com/plurano/goenvoy/commit/35559a3b62b7ebd62602b76e6497fcec0e004d6a))

## [1.3.12](https://github.com/plurano/goenvoy/compare/metadata/tracking/trakt/v1.3.11...metadata/tracking/trakt/v1.3.12) (2026-12-29)


### Bug Fixes

* **deps:** update goenvoy modules ([#511](https://github.com/plurano/goenvoy/issues/511)) ([d751486](https://github.com/plurano/goenvoy/commit/d751486bfb8a18bcdce5d6958faadc7b1c946108))
* mark the old module paths deprecated ([#576](https://github.com/plurano/goenvoy/issues/576)) ([e58c7b6](https://github.com/plurano/goenvoy/commit/e58c7b62c9bf92ba51bb8068353a2033ed82ad30))

## [1.3.11](https://github.com/plurano/goenvoy/compare/metadata/tracking/trakt/v1.3.10...metadata/tracking/trakt/v1.3.11) (2026-12-22)


### Bug Fixes

* **deps:** move to Go 1.26.12 for the net/http advisory GO-2026-7051 ([#469](https://github.com/plurano/goenvoy/issues/469)) ([6979460](https://github.com/plurano/goenvoy/commit/697946023b9317c5c27c96c616f6bf5909539826))
* keep base URLs and parse errors out of client errors ([1e52374](https://github.com/plurano/goenvoy/commit/1e5237465713552b9f081130c943c1c1025216e3))
* keep request URLs out of request-builder errors ([#433](https://github.com/plurano/goenvoy/issues/433)) ([bed3683](https://github.com/plurano/goenvoy/commit/bed36835eb0443536351acaaa4a0f9767aa946a6))
* wrap goenvoy helper errors with module context ([#442](https://github.com/plurano/goenvoy/issues/442)) ([a6610fc](https://github.com/plurano/goenvoy/commit/a6610fc9c448427aeb6417d2c505515cef77d070))

## [1.3.10](https://github.com/plurano/goenvoy/compare/metadata/tracking/trakt/v1.3.9...metadata/tracking/trakt/v1.3.10) (2026-11-28)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/metadata to v1.4.5 ([#367](https://github.com/plurano/goenvoy/issues/367)) ([bb7ff30](https://github.com/plurano/goenvoy/commit/bb7ff301368a6cff3acc8a96cceb65a22e9f99f3))

## [1.3.9](https://github.com/golusoris/goenvoy/compare/metadata/tracking/trakt/v1.3.8...metadata/tracking/trakt/v1.3.9) (2026-11-20)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/metadata to v1.4.4 ([#332](https://github.com/golusoris/goenvoy/issues/332)) ([e992339](https://github.com/golusoris/goenvoy/commit/e992339f5d68ca31acecf2c6c3b6ee03cf457476))

## [1.3.8](https://github.com/golusoris/goenvoy/compare/metadata/tracking/trakt/v1.3.7...metadata/tracking/trakt/v1.3.8) (2026-11-12)


### Bug Fixes

* **deps:** move to Go 1.26.11 for the net/http advisory GO-2026-6859 ([#310](https://github.com/golusoris/goenvoy/issues/310)) ([eee19f2](https://github.com/golusoris/goenvoy/commit/eee19f20da04468690d04e67ed870cf85506218e))

## [1.3.7](https://github.com/golusoris/goenvoy/compare/metadata/tracking/trakt/v1.3.6...metadata/tracking/trakt/v1.3.7) (2026-11-08)


### Bug Fixes

* handle error returns that were assigned to blank ([#278](https://github.com/golusoris/goenvoy/issues/278)) ([aa1f0dc](https://github.com/golusoris/goenvoy/commit/aa1f0dce6bf56f7fe65dcdcd782e8fa20a6f3e29))
* **metadata:** surface body close errors and bound device-token polls ([#245](https://github.com/golusoris/goenvoy/issues/245)) ([b5bf66e](https://github.com/golusoris/goenvoy/commit/b5bf66ed74122274c163836ba60242909e085f11))

## [1.3.6](https://github.com/golusoris/goenvoy/compare/metadata/tracking/trakt/v1.3.5...metadata/tracking/trakt/v1.3.6) (2026-10-27)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/metadata to v1.4.3 ([#194](https://github.com/golusoris/goenvoy/issues/194)) ([6054bca](https://github.com/golusoris/goenvoy/commit/6054bcae0791d621d92a038c5d52ad3d090298bb))

## [1.3.5](https://github.com/golusoris/goenvoy/compare/metadata/tracking/trakt/v1.3.4...metadata/tracking/trakt/v1.3.5) (2026-10-25)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/metadata to v1.4.1 ([#162](https://github.com/golusoris/goenvoy/issues/162)) ([9182fcd](https://github.com/golusoris/goenvoy/commit/9182fcdbb8b8da4c2a248386237c5f7299287094))

## [1.3.4](https://github.com/golusoris/goenvoy/compare/metadata/tracking/trakt/v1.3.3...metadata/tracking/trakt/v1.3.4) (2026-10-23)


### Bug Fixes

* **deps:** move to Go 1.26.10 for the crypto/x509 advisory GO-2026-6809 ([#159](https://github.com/golusoris/goenvoy/issues/159)) ([baceba1](https://github.com/golusoris/goenvoy/commit/baceba1d84672942b8ce2e9ba0cf9b879337fac1))

## [1.3.3](https://github.com/golusoris/goenvoy/compare/metadata/tracking/trakt/v1.3.2...metadata/tracking/trakt/v1.3.3) (2026-10-19)

### Bug Fixes

- **lint:** hold every Go file to the HISS-04 complexity limits ([#142](https://github.com/golusoris/goenvoy/issues/142)) ([2e5dea9](https://github.com/golusoris/goenvoy/commit/2e5dea9437444f670c5a628a35f8cc11e4883d46)), closes [#76](https://github.com/golusoris/goenvoy/issues/76)

### Code Refactoring

- **metadata:** fold OAuth state and POST helpers onto metadata v1.4.0 ([#134](https://github.com/golusoris/goenvoy/issues/134)) ([7ea5a20](https://github.com/golusoris/goenvoy/commit/7ea5a2067a139c008360ce3e4b52e0d5c0030b36))

## [1.3.2](https://github.com/golusoris/goenvoy/compare/metadata/tracking/trakt/v1.3.1...metadata/tracking/trakt/v1.3.2) (2026-10-11)

### Bug Fixes

- **deps:** update module github.com/golusoris/goenvoy/metadata to v1.3.1 ([d7c9c63](https://github.com/golusoris/goenvoy/commit/d7c9c635422bda81c3a2f8703e5573a1c62b217d))
- **deps:** update module github.com/golusoris/goenvoy/metadata to v1.3.1 ([#3](https://github.com/golusoris/goenvoy/issues/3)) ([b40adc4](https://github.com/golusoris/goenvoy/commit/b40adc47018b15d3224efa758b39326f7c6f7af1))

## [1.3.1](https://github.com/golusoris/goenvoy/compare/metadata/tracking/trakt/v1.3.0...metadata/tracking/trakt/v1.3.1) (2026-06-19)

### Bug Fixes

- **deps:** update module github.com/golusoris/goenvoy/metadata to v1.3.0 ([#65](https://github.com/golusoris/goenvoy/issues/65)) ([127fc2d](https://github.com/golusoris/goenvoy/commit/127fc2df0eef17326e41cd0ed1a46011ff3811fe))
- guard Set* methods with RWMutex for thread safety ([e67eb43](https://github.com/golusoris/goenvoy/commit/e67eb4397c125441a837b7bf692488e87f2fd1be))

## [1.3.0](https://github.com/golusoris/goenvoy/compare/metadata/tracking/trakt/v1.2.0...metadata/tracking/trakt/v1.3.0) (2026-04-15)

### Features

- add HeadPing, UploadBackup, GetRaw to all arr packages ([893a185](https://github.com/golusoris/goenvoy/commit/893a185c977a366421599d7d738f15f103151c2c))
- **metadata/tracking/trakt:** add Trakt API v2 client ([41207b8](https://github.com/golusoris/goenvoy/commit/41207b8cbab597c8da0e38f6044b0cc78ab53858))
- **metadata:** add shared BaseClient, migrate all 27 providers, restructure movie→video ([0026baa](https://github.com/golusoris/goenvoy/commit/0026baa54634fa25c00f67d9387e8013e5d70a6e))
- **trakt:** add comments, notes, calendars, sync, social, and 80+ new methods ([670fd75](https://github.com/golusoris/goenvoy/commit/670fd753e713541dba3c9a1fd8be6fe5d9e6757d))

### Bug Fixes

- resolve golangci-lint CI errors across 6 packages ([1ef79c1](https://github.com/golusoris/goenvoy/commit/1ef79c17f6c98a701f5001405a7686fb35ddc3b9))

## Earlier changes

Recorded by hand before release-please wrote these notes.

- Fix data race on concurrent Set*/read of OAuth tokens and client secret.
