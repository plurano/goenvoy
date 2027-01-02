# Changelog

## [1.7.0](https://github.com/plurano/goenvoy/compare/arr/lidarr/v1.6.8...arr/lidarr/v1.7.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* the module path starts with `github.com/plurano/goenvoy` instead of `github.com/golusoris/goenvoy`. To switch an import, here for `arr/sonarr`, run `gofmt -w -r '"github.com/golusoris/goenvoy/arr/sonarr" -> "github.com/plurano/goenvoy/arr/sonarr"' .`, then `go get github.com/plurano/goenvoy/arr/sonarr` and `go mod tidy`. If your project has a `vendor` directory, run `go mod vendor` after them. The command changes every double-quoted string that equals the old path, so check the diff. Switch all goenvoy imports of a project together.

### Code Refactoring

* publish the remaining modules under plurano ([240d072](https://github.com/plurano/goenvoy/commit/240d072e1c60a6d876556837337f35f61d490ea9))

## [1.6.8](https://github.com/plurano/goenvoy/compare/arr/lidarr/v1.6.7...arr/lidarr/v1.6.8) (2026-12-30)


### Bug Fixes

* **deps:** update goenvoy modules ([#588](https://github.com/plurano/goenvoy/issues/588)) ([35559a3](https://github.com/plurano/goenvoy/commit/35559a3b62b7ebd62602b76e6497fcec0e004d6a))

## [1.6.7](https://github.com/plurano/goenvoy/compare/arr/lidarr/v1.6.6...arr/lidarr/v1.6.7) (2026-12-29)


### Bug Fixes

* **deps:** update goenvoy modules ([#511](https://github.com/plurano/goenvoy/issues/511)) ([d751486](https://github.com/plurano/goenvoy/commit/d751486bfb8a18bcdce5d6958faadc7b1c946108))
* mark the old module paths deprecated ([#576](https://github.com/plurano/goenvoy/issues/576)) ([e58c7b6](https://github.com/plurano/goenvoy/commit/e58c7b62c9bf92ba51bb8068353a2033ed82ad30))

## [1.6.6](https://github.com/plurano/goenvoy/compare/arr/lidarr/v1.6.5...arr/lidarr/v1.6.6) (2026-12-22)


### Bug Fixes

* **deps:** move to Go 1.26.12 for the net/http advisory GO-2026-7051 ([#469](https://github.com/plurano/goenvoy/issues/469)) ([6979460](https://github.com/plurano/goenvoy/commit/697946023b9317c5c27c96c616f6bf5909539826))
* **deps:** update module github.com/golusoris/goenvoy/arr/v2 to v2.7.0 ([#421](https://github.com/plurano/goenvoy/issues/421)) ([247102e](https://github.com/plurano/goenvoy/commit/247102e1e9143eef206f70109c347a898929dd1a))
* wrap goenvoy helper errors with module context ([#442](https://github.com/plurano/goenvoy/issues/442)) ([a6610fc](https://github.com/plurano/goenvoy/commit/a6610fc9c448427aeb6417d2c505515cef77d070))

## [1.6.5](https://github.com/golusoris/goenvoy/compare/arr/lidarr/v1.6.4...arr/lidarr/v1.6.5) (2026-11-20)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/arr/v2 to v2.6.3 ([#312](https://github.com/golusoris/goenvoy/issues/312)) ([f359bd3](https://github.com/golusoris/goenvoy/commit/f359bd31dbc28461a14b7144da92702fe6fbacfa))

## [1.6.4](https://github.com/golusoris/goenvoy/compare/arr/lidarr/v1.6.3...arr/lidarr/v1.6.4) (2026-11-12)


### Bug Fixes

* **deps:** move to Go 1.26.11 for the net/http advisory GO-2026-6859 ([#310](https://github.com/golusoris/goenvoy/issues/310)) ([eee19f2](https://github.com/golusoris/goenvoy/commit/eee19f20da04468690d04e67ed870cf85506218e))

## [1.6.3](https://github.com/golusoris/goenvoy/compare/arr/lidarr/v1.6.2...arr/lidarr/v1.6.3) (2026-10-27)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/arr/v2 to v2.6.2 ([#188](https://github.com/golusoris/goenvoy/issues/188)) ([8e38d2d](https://github.com/golusoris/goenvoy/commit/8e38d2d9ab3b324abdcb21630aed26e8bbcc8ce4))

## [1.6.2](https://github.com/golusoris/goenvoy/compare/arr/lidarr/v1.6.1...arr/lidarr/v1.6.2) (2026-10-25)


### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/arr/v2 to v2.6.0 ([#158](https://github.com/golusoris/goenvoy/issues/158)) ([241bfd7](https://github.com/golusoris/goenvoy/commit/241bfd7f6f13ec41ac18b28c73776ae40d368a7a))

## [1.6.1](https://github.com/golusoris/goenvoy/compare/arr/lidarr/v1.6.0...arr/lidarr/v1.6.1) (2026-10-23)


### Bug Fixes

* **deps:** move to Go 1.26.10 for the crypto/x509 advisory GO-2026-6809 ([#159](https://github.com/golusoris/goenvoy/issues/159)) ([baceba1](https://github.com/golusoris/goenvoy/commit/baceba1d84672942b8ce2e9ba0cf9b879337fac1))

## [1.6.0](https://github.com/golusoris/goenvoy/compare/arr/lidarr/v1.5.3...arr/lidarr/v1.6.0) (2026-10-19)


### Features

* **arr/lidarr:** add typed manual import candidates, command and rescore ([#156](https://github.com/golusoris/goenvoy/issues/156)) ([aa66298](https://github.com/golusoris/goenvoy/commit/aa662988d9b1d2fc31667e0b14fae38d2c3b52d6))
* **arr/readarr:** add typed manual import candidates and command ([#156](https://github.com/golusoris/goenvoy/issues/156)) ([aa66298](https://github.com/golusoris/goenvoy/commit/aa662988d9b1d2fc31667e0b14fae38d2c3b52d6))
* **arr/whisparr:** add queue options and delete options for v2 and v3 ([#156](https://github.com/golusoris/goenvoy/issues/156)) ([aa66298](https://github.com/golusoris/goenvoy/commit/aa662988d9b1d2fc31667e0b14fae38d2c3b52d6))

## [1.5.3](https://github.com/golusoris/goenvoy/compare/arr/lidarr/v1.5.2...arr/lidarr/v1.5.3) (2026-10-19)


### Code Refactoring

* **arr:** build the service clients through arr.NewServiceClient ([#137](https://github.com/golusoris/goenvoy/issues/137)) ([f3b7f95](https://github.com/golusoris/goenvoy/commit/f3b7f952b56fc34584869e2ef6ab12e25d843a9a))

## [1.5.2](https://github.com/golusoris/goenvoy/compare/arr/lidarr/v1.5.1...arr/lidarr/v1.5.2) (2026-10-19)

### Code Refactoring

* **arr:** fold log, filesystem-type and manual-import methods onto arr/v2 helpers ([#132](https://github.com/golusoris/goenvoy/issues/132)) ([76166fb](https://github.com/golusoris/goenvoy/commit/76166fb87491be769473e2eb8eaa71860eba554f))

## [1.5.1](https://github.com/golusoris/goenvoy/compare/arr/lidarr/v1.5.0...arr/lidarr/v1.5.1) (2026-10-18)

### Code Refactoring

* **arr:** fold lidarr, readarr and prowlarr onto the arr/v2 resource helpers ([#125](https://github.com/golusoris/goenvoy/issues/125)) ([0e5fc1d](https://github.com/golusoris/goenvoy/commit/0e5fc1dd3290ce665ef730519452831f7ce4207e))
* **arr:** fold the request tail of the remaining arr methods onto the arr/v2 helpers ([#126](https://github.com/golusoris/goenvoy/issues/126)) ([21144ce](https://github.com/golusoris/goenvoy/commit/21144ce9e343c81b8ce667cdc6378fcace46ba91))

## [1.5.0](https://github.com/golusoris/goenvoy/compare/arr/lidarr/v1.4.0...arr/lidarr/v1.5.0) (2026-10-18)

### Features

* **arr:** add typed manual import candidates and the ManualImport command to sonarr and radarr ([#112](https://github.com/golusoris/goenvoy/issues/112)) ([e77d452](https://github.com/golusoris/goenvoy/commit/e77d45263f3b8406c6cc01f206d60a7331293327))

## [1.4.0](https://github.com/golusoris/goenvoy/compare/arr/lidarr/v1.3.1...arr/lidarr/v1.4.0) (2026-10-17)

### Features

* **arr:** add queue options to sonarr, radarr, lidarr and readarr ([#110](https://github.com/golusoris/goenvoy/issues/110)) ([42f31c1](https://github.com/golusoris/goenvoy/commit/42f31c115d9afc057f6433fb25dd991924360a72))

## [1.3.1](https://github.com/golusoris/goenvoy/compare/arr/lidarr/v1.3.0...arr/lidarr/v1.3.1) (2026-06-19)

### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/arr/v2 to v2.1.0 ([#64](https://github.com/golusoris/goenvoy/issues/64)) ([273caf4](https://github.com/golusoris/goenvoy/commit/273caf4d61faa26b1d2b9f79e7ca4539025a5f35))

### Code Refactoring

* **arr:** split 6 monolith files into per-resource files ([2264722](https://github.com/golusoris/goenvoy/commit/2264722d503b9f2c9788f94bf99d3ec49e4f25d0))

## [1.3.0](https://github.com/golusoris/goenvoy/compare/arr/lidarr/v1.2.0...arr/lidarr/v1.3.0) (2026-04-15)

### Features

* add HeadPing, UploadBackup, GetRaw to all arr packages ([893a185](https://github.com/golusoris/goenvoy/commit/893a185c977a366421599d7d738f15f103151c2c))
* **arr/lidarr:** add Lidarr v1 API client ([67431d9](https://github.com/golusoris/goenvoy/commit/67431d93e24bbfdfa9d7adecb8635007af232ff7))

### Bug Fixes

* BaseClient.Delete body support, URL injection, default timeouts ([59203c0](https://github.com/golusoris/goenvoy/commit/59203c0eda4c747e89c6567b91811e0cdee46e5b))
