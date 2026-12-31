# Changelog

## [1.5.0](https://github.com/plurano/goenvoy/compare/metadata/v1.4.7...metadata/v1.5.0) (2026-12-31)


### ⚠ BREAKING CHANGES

* the module path starts with `github.com/plurano/goenvoy` instead of `github.com/golusoris/goenvoy`. To switch an import, here for `arr/v2`, run `gofmt -w -r '"github.com/golusoris/goenvoy/arr/v2" -> "github.com/plurano/goenvoy/arr/v2"' .`, then `go get github.com/plurano/goenvoy/arr/v2` and `go mod tidy`. If your project has a `vendor` directory, run `go mod vendor` after them. The command changes every double-quoted string that equals the old path, so check the diff. If you use a service client or `downloadclient/queue`, wait for its next release and switch both together.

### Bug Fixes

* **jellyfin:** keep the Quick Connect secret and code out of errors (errors.As no longer finds *url.Error; use net.Error) ([5b5b373](https://github.com/plurano/goenvoy/commit/5b5b3735bc515b5d4efe66dfb5b2ccf435603031))


### Code Refactoring

* publish the shared base modules under plurano ([#590](https://github.com/plurano/goenvoy/issues/590)) ([c792370](https://github.com/plurano/goenvoy/commit/c7923700afb53f648326f1d2671c58198ba0f8fa))

## [1.4.7](https://github.com/plurano/goenvoy/compare/metadata/v1.4.6...metadata/v1.4.7) (2026-12-29)


### Bug Fixes

* mark the old module paths deprecated ([#576](https://github.com/plurano/goenvoy/issues/576)) ([e58c7b6](https://github.com/plurano/goenvoy/commit/e58c7b62c9bf92ba51bb8068353a2033ed82ad30))

## [1.4.6](https://github.com/plurano/goenvoy/compare/metadata/v1.4.5...metadata/v1.4.6) (2026-12-22)


### Bug Fixes

* **deps:** move to Go 1.26.12 for the net/http advisory GO-2026-7051 ([#469](https://github.com/plurano/goenvoy/issues/469)) ([6979460](https://github.com/plurano/goenvoy/commit/697946023b9317c5c27c96c616f6bf5909539826))
* keep API keys out of transport errors ([#451](https://github.com/plurano/goenvoy/issues/451)) ([5df8092](https://github.com/plurano/goenvoy/commit/5df80924ea637cb229f78706e9e91f3bcd522043))
* keep credentials out of transport errors (errors.As no longer finds *url.Error; use net.Error) ([8cae18a](https://github.com/plurano/goenvoy/commit/8cae18a16b23c451521bdfc69eccdb81f360ca90))
* keep request URLs out of request-builder errors ([#433](https://github.com/plurano/goenvoy/issues/433)) ([bed3683](https://github.com/plurano/goenvoy/commit/bed36835eb0443536351acaaa4a0f9767aa946a6))

## [1.4.5](https://github.com/golusoris/goenvoy/compare/metadata/v1.4.4...metadata/v1.4.5) (2026-11-20)


### Bug Fixes

* **metadata:** cap response bodies and fix the TVDB auth race ([e38ae3c](https://github.com/golusoris/goenvoy/commit/e38ae3c9c57372aa8f63e96d77cd5cb1a22b3867)), closes [#321](https://github.com/golusoris/goenvoy/issues/321) [#322](https://github.com/golusoris/goenvoy/issues/322)

## [1.4.4](https://github.com/golusoris/goenvoy/compare/metadata/v1.4.3...metadata/v1.4.4) (2026-11-12)


### Bug Fixes

* **deps:** move to Go 1.26.11 for the net/http advisory GO-2026-6859 ([#310](https://github.com/golusoris/goenvoy/issues/310)) ([eee19f2](https://github.com/golusoris/goenvoy/commit/eee19f20da04468690d04e67ed870cf85506218e))

## [1.4.3](https://github.com/golusoris/goenvoy/compare/metadata/v1.4.2...metadata/v1.4.3) (2026-10-26)


### Bug Fixes

* give every default HTTP client a private transport pool ([#183](https://github.com/golusoris/goenvoy/issues/183)) ([367d63f](https://github.com/golusoris/goenvoy/commit/367d63f8cecc2de3c4fc98a1e3d3f69c11c5080c))

## [1.4.2](https://github.com/golusoris/goenvoy/compare/metadata/v1.4.1...metadata/v1.4.2) (2026-10-23)


### Bug Fixes

* **deps:** move to Go 1.26.10 for the crypto/x509 advisory GO-2026-6809 ([#159](https://github.com/golusoris/goenvoy/issues/159)) ([baceba1](https://github.com/golusoris/goenvoy/commit/baceba1d84672942b8ce2e9ba0cf9b879337fac1))

## [1.4.1](https://github.com/golusoris/goenvoy/compare/metadata/v1.4.0...metadata/v1.4.1) (2026-10-19)

### Bug Fixes

* **lint:** hold every Go file to the HISS-04 complexity limits ([#142](https://github.com/golusoris/goenvoy/issues/142)) ([2e5dea9](https://github.com/golusoris/goenvoy/commit/2e5dea9437444f670c5a628a35f8cc11e4883d46)), closes [#76](https://github.com/golusoris/goenvoy/issues/76)

## [1.4.0](https://github.com/golusoris/goenvoy/compare/metadata/v1.3.1...metadata/v1.4.0) (2026-10-18)

### Features

* **metadata:** add OAuthState, PostAs and PageParams helpers ([#131](https://github.com/golusoris/goenvoy/issues/131)) ([da8c868](https://github.com/golusoris/goenvoy/commit/da8c8689c038e79e25bb8c42ac16a8a6fa871677))

## [1.3.1](https://github.com/golusoris/goenvoy/compare/metadata/v1.3.0...metadata/v1.3.1) (2026-06-19)

### Bug Fixes

* **deps:** update module github.com/golusoris/goenvoy/metadata to v1.3.0 ([#65](https://github.com/golusoris/goenvoy/issues/65)) ([127fc2d](https://github.com/golusoris/goenvoy/commit/127fc2df0eef17326e41cd0ed1a46011ff3811fe))

## [1.3.0](https://github.com/golusoris/goenvoy/compare/metadata/v1.2.0...metadata/v1.3.0) (2026-04-15)

### Features

* add 8 new service modules ([1dcd7bc](https://github.com/golusoris/goenvoy/commit/1dcd7bce5cc9cb04f5a14a7add647d1f0603f4e0))
* add Letterboxd API client (metadata/movie/letterboxd) ([773f4f2](https://github.com/golusoris/goenvoy/commit/773f4f2865d1da7820e0253c2f9584c6ff2452c2))
* bootstrap monorepo with category base modules ([ffd24fc](https://github.com/golusoris/goenvoy/commit/ffd24fc22b716b41b4a8d27a2ab80950f2c825b7))
* **metadata/anidb:** add AniDB HTTP XML API client ([072b76f](https://github.com/golusoris/goenvoy/commit/072b76f8da406c55458d23711762f6c1762625f4))
* **metadata/anilist:** add AniList GraphQL API client ([70bbb90](https://github.com/golusoris/goenvoy/commit/70bbb90267931b0ee5cb2d23c195924d3548bf52))
* **metadata/fanart:** add Fanart.tv API v3 client ([f9ee9e0](https://github.com/golusoris/goenvoy/commit/f9ee9e07ad2c51819feab8338adae47217540073))
* **metadata/kitsu:** add Kitsu JSON:API client ([5686576](https://github.com/golusoris/goenvoy/commit/56865760fb482d42e814f11adf5691333704bd9f))
* **metadata/mal:** add MyAnimeList API v2 client ([a6f331d](https://github.com/golusoris/goenvoy/commit/a6f331d17e0a8dc3e8ee68e160169160fb43b393))
* **metadata/omdb:** add OMDb API client ([1c83650](https://github.com/golusoris/goenvoy/commit/1c8365051a3ba52a5d5c013fc0e66e67d2eb4c2c))
* **metadata/tmdb:** add TMDb v3 API client ([3904e95](https://github.com/golusoris/goenvoy/commit/3904e9513d2ac0fe9f86ad73da76b2b08a352bd5))
* **metadata/tvdb:** add TheTVDB API v4 client ([93ce501](https://github.com/golusoris/goenvoy/commit/93ce501bd98c5671a77a035e7e496e285996bd4f))
* **metadata/tvmaze:** add TVmaze API client ([32b038c](https://github.com/golusoris/goenvoy/commit/32b038c26a957e5b7583926c3ce2dfe44e8bb18e))
* **metadata:** add shared BaseClient, migrate all 27 providers, restructure movie→video ([0026baa](https://github.com/golusoris/goenvoy/commit/0026baa54634fa25c00f67d9387e8013e5d70a6e))

### Bug Fixes

* BaseClient.Delete body support, URL injection, default timeouts ([59203c0](https://github.com/golusoris/goenvoy/commit/59203c0eda4c747e89c6567b91811e0cdee46e5b))
* name return values to satisfy golangci-lint unnamedResult ([9e9a97e](https://github.com/golusoris/goenvoy/commit/9e9a97e407f0b534ac82966d6d8da9cfc6e7949b))
* pass large structs by pointer to satisfy gocritic hugeParam ([b141cca](https://github.com/golusoris/goenvoy/commit/b141cca7f636ad055441e7b2b7b23b800999605a))
* resolve golangci-lint CI errors across 6 packages ([1ef79c1](https://github.com/golusoris/goenvoy/commit/1ef79c17f6c98a701f5001405a7686fb35ddc3b9))
* TMDb query/path injection, Kavita token race condition ([8be265a](https://github.com/golusoris/goenvoy/commit/8be265a4753653a2960c4e1bb4534efa44cd82c4))

### Code Refactoring

* restructure metadata into categories + fix error handling ([902861c](https://github.com/golusoris/goenvoy/commit/902861c594e4aad2ae8e249064082fa496be3f5a))
