# Changelog

## [2.8.0](https://github.com/plurano/goenvoy/compare/arr/v2.7.2...arr/v2.8.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* the module path starts with `github.com/plurano/goenvoy` instead of `github.com/golusoris/goenvoy`. To switch an import, here for `arr/v2`, run `gofmt -w -r '"github.com/golusoris/goenvoy/arr/v2" -> "github.com/plurano/goenvoy/arr/v2"' .`, then `go get github.com/plurano/goenvoy/arr/v2` and `go mod tidy`. If your project has a `vendor` directory, run `go mod vendor` after them. The command changes every double-quoted string that equals the old path, so check the diff. If you use a service client or `downloadclient/queue`, wait for its next release and switch both together.

### Code Refactoring

* publish the shared base modules under plurano ([#590](https://github.com/plurano/goenvoy/issues/590)) ([c792370](https://github.com/plurano/goenvoy/commit/c7923700afb53f648326f1d2671c58198ba0f8fa))

## [2.7.2](https://github.com/plurano/goenvoy/compare/arr/v2.7.1...arr/v2.7.2) (2026-12-29)


### Bug Fixes

* mark the old module paths deprecated ([#576](https://github.com/plurano/goenvoy/issues/576)) ([e58c7b6](https://github.com/plurano/goenvoy/commit/e58c7b62c9bf92ba51bb8068353a2033ed82ad30))

## [2.7.1](https://github.com/plurano/goenvoy/compare/arr/v2.7.0...arr/v2.7.1) (2026-12-22)


### Bug Fixes

* **arr:** return an error for a nil upload reader ([#459](https://github.com/plurano/goenvoy/issues/459)) ([5701342](https://github.com/plurano/goenvoy/commit/5701342483051abed07e4fe414c155fe2de7ee41))
* **deps:** move to Go 1.26.12 for the net/http advisory GO-2026-7051 ([#469](https://github.com/plurano/goenvoy/issues/469)) ([6979460](https://github.com/plurano/goenvoy/commit/697946023b9317c5c27c96c616f6bf5909539826))
* keep base URLs and parse errors out of client errors ([1e52374](https://github.com/plurano/goenvoy/commit/1e5237465713552b9f081130c943c1c1025216e3))
* keep request URLs out of request-builder errors ([#433](https://github.com/plurano/goenvoy/issues/433)) ([bed3683](https://github.com/plurano/goenvoy/commit/bed36835eb0443536351acaaa4a0f9767aa946a6))


### Code Refactoring

* **arr:** fold the sonarr and whisparr manual import queries ([74bf280](https://github.com/plurano/goenvoy/commit/74bf2808f3449de09a9ee29b673b1a6a475441a9))

## [2.7.0](https://github.com/plurano/goenvoy/compare/arr/v2.6.3...arr/v2.7.0) (2026-12-01)


### Features

* **arr:** add a shared manual import candidates query ([#405](https://github.com/plurano/goenvoy/issues/405)) ([ea8a4d2](https://github.com/plurano/goenvoy/commit/ea8a4d29ecc49ab5c828518f12e6e690b010f0d0))

## [2.6.3](https://github.com/golusoris/goenvoy/compare/arr/v2.6.2...arr/v2.6.3) (2026-11-12)


### Bug Fixes

* **deps:** move to Go 1.26.11 for the net/http advisory GO-2026-6859 ([#310](https://github.com/golusoris/goenvoy/issues/310)) ([eee19f2](https://github.com/golusoris/goenvoy/commit/eee19f20da04468690d04e67ed870cf85506218e))

## [2.6.2](https://github.com/golusoris/goenvoy/compare/arr/v2.6.1...arr/v2.6.2) (2026-10-26)


### Bug Fixes

* give every default HTTP client a private transport pool ([#183](https://github.com/golusoris/goenvoy/issues/183)) ([367d63f](https://github.com/golusoris/goenvoy/commit/367d63f8cecc2de3c4fc98a1e3d3f69c11c5080c))

## [2.6.1](https://github.com/golusoris/goenvoy/compare/arr/v2.6.0...arr/v2.6.1) (2026-10-23)


### Bug Fixes

* **deps:** move to Go 1.26.10 for the crypto/x509 advisory GO-2026-6809 ([#159](https://github.com/golusoris/goenvoy/issues/159)) ([baceba1](https://github.com/golusoris/goenvoy/commit/baceba1d84672942b8ce2e9ba0cf9b879337fac1))

## [2.6.0](https://github.com/golusoris/goenvoy/compare/arr/v2.5.0...arr/v2.6.0) (2026-10-19)


### Features

* **arr:** add GetQueuePage helper ([#154](https://github.com/golusoris/goenvoy/issues/154)) ([7e08689](https://github.com/golusoris/goenvoy/commit/7e086892543896a7edcea681755623728e91b4cc))

## [2.5.0](https://github.com/golusoris/goenvoy/compare/arr/v2.4.0...arr/v2.5.0) (2026-10-19)

### Features

* **arr:** add NewServiceClient for one-call service constructors ([#136](https://github.com/golusoris/goenvoy/issues/136)) ([0b08cf6](https://github.com/golusoris/goenvoy/commit/0b08cf6f02d3a49e60fad7e49b4ab0126e0d6c03))

### Bug Fixes

* **lint:** hold every Go file to the HISS-04 complexity limits ([#142](https://github.com/golusoris/goenvoy/issues/142)) ([2e5dea9](https://github.com/golusoris/goenvoy/commit/2e5dea9437444f670c5a628a35f8cc11e4883d46)), closes [#76](https://github.com/golusoris/goenvoy/issues/76)

## [2.4.0](https://github.com/golusoris/goenvoy/compare/arr/v2.3.0...arr/v2.4.0) (2026-10-18)

### Features

* **arr:** add GetValue, GetText and SendManualImport helpers ([#130](https://github.com/golusoris/goenvoy/issues/130)) ([a305d72](https://github.com/golusoris/goenvoy/commit/a305d728d03b2334dc30ef73023509f1d70ef310))

## [2.3.0](https://github.com/golusoris/goenvoy/compare/arr/v2.2.0...arr/v2.3.0) (2026-10-18)

### Features

* **arr:** add typed request helpers beside BaseClient ([#121](https://github.com/golusoris/goenvoy/issues/121)) ([788ff61](https://github.com/golusoris/goenvoy/commit/788ff61607deef78945f98a52cded4a6b0fd77d4))

## [2.2.0](https://github.com/golusoris/goenvoy/compare/arr/v2.1.0...arr/v2.2.0) (2026-10-17)

### Features

* **arr/cleanuparr:** add a read-only Cleanuparr client ([#97](https://github.com/golusoris/goenvoy/issues/97)) ([5afd85d](https://github.com/golusoris/goenvoy/commit/5afd85d612c57d1ab46a27e5743c7b059772582c))

## [2.1.0](https://github.com/golusoris/goenvoy/compare/arr/v2.0.0...arr/v2.1.0) (2026-04-15)

### Features

* add HeadPing, UploadBackup, GetRaw to all arr packages ([893a185](https://github.com/golusoris/goenvoy/commit/893a185c977a366421599d7d738f15f103151c2c))
* **arr/bazarr:** add Bazarr API client ([5469769](https://github.com/golusoris/goenvoy/commit/5469769c29c8ab4497cb1c3e2445b572f70eec48))
* **arr/sonarr:** add Sonarr v3/v4 API client ([bfb903b](https://github.com/golusoris/goenvoy/commit/bfb903b1c87f94f18c5cbac2e211b012ea636f29))
* bootstrap monorepo with category base modules ([ffd24fc](https://github.com/golusoris/goenvoy/commit/ffd24fc22b716b41b4a8d27a2ab80950f2c825b7))

### Bug Fixes

* BaseClient.Delete body support, URL injection, default timeouts ([59203c0](https://github.com/golusoris/goenvoy/commit/59203c0eda4c747e89c6567b91811e0cdee46e5b))
* use cloned transport in arr.NewBaseClient to prevent cross-test interference ([016baf9](https://github.com/golusoris/goenvoy/commit/016baf97bf8781f8894aa0113ffc134f33c65fc2))
