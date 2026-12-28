## [1.2.0](https://github.com/FournyP/deepsearch-mockgen-cli/compare/v1.1.0...v1.2.0) (2026-12-28)

### :sparkles: Features

* add --prune to delete stale mocks ([#14](https://github.com/FournyP/deepsearch-mockgen-cli/issues/14)) ([311ed66](https://github.com/FournyP/deepsearch-mockgen-cli/commit/311ed66701cacee9067ca741158e6667c5309d0f))

## [1.1.0](https://github.com/FournyP/deepsearch-mockgen-cli/compare/v1.0.13...v1.1.0) (2026-12-28)

### :sparkles: Features

* add --exclude to skip source files or directories ([#13](https://github.com/FournyP/deepsearch-mockgen-cli/issues/13)) ([7e96c21](https://github.com/FournyP/deepsearch-mockgen-cli/commit/7e96c21ee10706557f67c19f93cec7850f00ed5b))

### :bug: Bug Fixes

* generate mocks without a terminal ([#10](https://github.com/FournyP/deepsearch-mockgen-cli/issues/10)) ([2358fa8](https://github.com/FournyP/deepsearch-mockgen-cli/commit/2358fa8a3eef8b87f8639bf3ac7b2c35dfadc521))

## [1.0.13](https://github.com/FournyP/deepsearch-mockgen-cli/compare/v1.0.12...v1.0.13) (2026-12-28)

### :bug: Bug Fixes

* skip interfaces that are only type constraints ([#12](https://github.com/FournyP/deepsearch-mockgen-cli/issues/12)) ([a7a74dd](https://github.com/FournyP/deepsearch-mockgen-cli/commit/a7a74dde3317f470ceb0d12359720c015f0115aa))

## [1.0.12](https://github.com/FournyP/deepsearch-mockgen-cli/compare/v1.0.11...v1.0.12) (2026-12-28)

### :bug: Bug Fixes

* fail when the search directory or a source file cannot be read ([#11](https://github.com/FournyP/deepsearch-mockgen-cli/issues/11)) ([aa8c8de](https://github.com/FournyP/deepsearch-mockgen-cli/commit/aa8c8de997185b9a8fde27a09b705c8bd2ce25dd))

## [1.0.11](https://github.com/FournyP/deepsearch-mockgen-cli/compare/v1.0.10...v1.0.11) (2026-12-28)

### :bug: Bug Fixes

* show the mockgen output when it fails ([#9](https://github.com/FournyP/deepsearch-mockgen-cli/issues/9)) ([c7c8106](https://github.com/FournyP/deepsearch-mockgen-cli/commit/c7c8106694568e20cc570d72e92b62ebcd8d1a2e))

## [1.0.10](https://github.com/FournyP/deepsearch-mockgen-cli/compare/v1.0.9...v1.0.10) (2026-12-28)

### :bug: Bug Fixes

* exit with an error when a mock fails ([#8](https://github.com/FournyP/deepsearch-mockgen-cli/issues/8)) ([caf1fee](https://github.com/FournyP/deepsearch-mockgen-cli/commit/caf1fee4f25ba536775267f0e2af80835ba9959b))

## [1.0.9](https://github.com/FournyP/deepsearch-mockgen-cli/compare/v1.0.8...v1.0.9) (2026-12-28)

### :bug: Bug Fixes

* exit with an error when there is no terminal ([#7](https://github.com/FournyP/deepsearch-mockgen-cli/issues/7)) ([cb73269](https://github.com/FournyP/deepsearch-mockgen-cli/commit/cb7326953a61449a0a9a8debbbe8d8eec164cd8d))

## [1.0.8](https://github.com/FournyP/deepsearch-mockgen-cli/compare/v1.0.7...v1.0.8) (2026-12-28)

### :bug: Bug Fixes

* generate mocks for same-named interfaces of different packages ([#6](https://github.com/FournyP/deepsearch-mockgen-cli/issues/6)) ([d9e4b7d](https://github.com/FournyP/deepsearch-mockgen-cli/commit/d9e4b7d96a6f3ff76139d6b34ff8834a522f9465))

## [1.0.7](https://github.com/FournyP/deepsearch-mockgen-cli/compare/v1.0.6...v1.0.7) (2026-11-21)

### :wrench: Miscellaneous Chores

* upgrade Go dependencies ([#5](https://github.com/FournyP/deepsearch-mockgen-cli/issues/5)) ([f5727ad](https://github.com/FournyP/deepsearch-mockgen-cli/commit/f5727ad7bbd6a7ae17925a6fa69301d1bbde092e))

## [1.0.6](https://github.com/FournyP/deepsearch-mockgen-cli/compare/v1.0.5...v1.0.6) (2026-11-21)

### :wrench: Miscellaneous Chores

* upgrade Go to 1.27.4 ([#4](https://github.com/FournyP/deepsearch-mockgen-cli/issues/4)) ([19abce1](https://github.com/FournyP/deepsearch-mockgen-cli/commit/19abce1e60a2539c1387d70b0f78793c0d42469c))

## [1.0.5](https://github.com/FournyP/deepsearch-mockgen-cli/compare/v1.0.4...v1.0.5) (2026-09-23)

### :bug: Bug Fixes

* generate root-level interface mocks in a mocks directory ([#3](https://github.com/FournyP/deepsearch-mockgen-cli/issues/3)) ([704b934](https://github.com/FournyP/deepsearch-mockgen-cli/commit/704b9346adce7764a254d4b342b9640e8b6166b7))

## [1.0.4](https://github.com/FournyP/deepsearch-mockgen-cli/compare/v1.0.3...v1.0.4) (2026-09-23)

### :rocket: Performance Improvements

* generate mocks in parallel ([#2](https://github.com/FournyP/deepsearch-mockgen-cli/issues/2)) ([87090b2](https://github.com/FournyP/deepsearch-mockgen-cli/commit/87090b23ae95cacea9c5e050fd39f208ad7f159c))

## [1.0.3](https://github.com/FournyP/deepsearch-mockgen-cli/compare/v1.0.2...v1.0.3) (2026-09-23)

### :recycle: Code Refactors

* adopt hexagonal architecture ([#1](https://github.com/FournyP/deepsearch-mockgen-cli/issues/1)) ([000ff87](https://github.com/FournyP/deepsearch-mockgen-cli/commit/000ff87c8c3da22ff4e02d4200837fe4b7a11264))

## [1.0.2](https://github.com/FournyP/deepsearch-mockgen-cli/compare/v1.0.1...v1.0.2) (2026-09-23)

### :green_heart: CI/CD

* use built-in GITHUB_TOKEN for semantic-release ([45042c2](https://github.com/FournyP/deepsearch-mockgen-cli/commit/45042c21e7e305e5557f58c58bbf169c6626cae3))

## [1.0.1](https://github.com/FournyP/deepsearch-mockgen-cli/compare/v1.0.0...v1.0.1) (2026-04-10)

### :green_heart: CI/CD

* trigger goreleaser via workflow_run after Release succeeds ([5c0b87f](https://github.com/FournyP/deepsearch-mockgen-cli/commit/5c0b87fd9c79f04a33bfd3742b6bc0e7157ef2c0))

## 1.0.0 (2026-04-10)

### :sparkles: Features

* add `--skip-path-prompt` possibility to use computed paths only ([4681312](https://github.com/FournyP/deepsearch-mockgen-cli/commit/46813120770b33b54c4c1f5150d98684879f7ea9))
* add `-all` option to accept all generation and do not prompt for every interfaces ([bc70ef2](https://github.com/FournyP/deepsearch-mockgen-cli/commit/bc70ef23dd16758be3f73ca1b31e97aa28fb4450))
* add CTRL+C handling to get out of the CLI ([780c1c1](https://github.com/FournyP/deepsearch-mockgen-cli/commit/780c1c18e1a6e201f295a45ddf0cef82cf55f4b1))
* add progress bar and display errors only at interface generation ([49baffb](https://github.com/FournyP/deepsearch-mockgen-cli/commit/49baffb181fb0a4da056fdaa9c57c4834b7975fc))
* add setup instructions to `AGENTS.md` and `copilot-instructions.md` ([699d312](https://github.com/FournyP/deepsearch-mockgen-cli/commit/699d312c4ba118855ad691040ae3a9b581014200))
* enhance CLI usage information and update flag descriptions ([a4c321c](https://github.com/FournyP/deepsearch-mockgen-cli/commit/a4c321ce966f30885b049d2103da74f900bda6ef))
* make list display variable according to terminal size ([dc22bbc](https://github.com/FournyP/deepsearch-mockgen-cli/commit/dc22bbc38741982717ffe7090d658764b42ee707))
* publish prebuilt binaries for linux, macos and windows ([9ad5928](https://github.com/FournyP/deepsearch-mockgen-cli/commit/9ad59286302c2f8318667eb3e9a1f70ae32bc195))
* usage of bubbletea in every interactions ([483b870](https://github.com/FournyP/deepsearch-mockgen-cli/commit/483b87099c9a895cdc126390a5be1038a33209ca))

### :bug: Bug Fixes

* handle acronyms in snake_case filename conversion ([1d281a2](https://github.com/FournyP/deepsearch-mockgen-cli/commit/1d281a2ebd4106d77f275dcff2350091d2a00065))
* remove '_i' replace ([a1fe4d4](https://github.com/FournyP/deepsearch-mockgen-cli/commit/a1fe4d4d73db00c147dbfa5b52cb34de85a36e62))

### :wrench: Miscellaneous Chores

* move copilot-instructions to the right place ([f8ed57b](https://github.com/FournyP/deepsearch-mockgen-cli/commit/f8ed57b7916f0a0b69dbc2890cbfcd4c0ff5e77a))
* upgrade dependencies ([3c48e4b](https://github.com/FournyP/deepsearch-mockgen-cli/commit/3c48e4ba6417e1b84520e485fb09141e38737b18))

### :recycle: Code Refactors

* rename project and make it deepsearch by design ([068307c](https://github.com/FournyP/deepsearch-mockgen-cli/commit/068307ca427c75125ea8615b45c5ac7d79bcb458))
* suffix name of the project with `-cli` ([6c0b9f9](https://github.com/FournyP/deepsearch-mockgen-cli/commit/6c0b9f982e9f4b74696eb17799103172464740a5))

### :green_heart: CI/CD

* add build gate to prevent releasing broken code ([0b379ee](https://github.com/FournyP/deepsearch-mockgen-cli/commit/0b379eecc6e17a3dedf04d2a89b32ae65df5b986))
