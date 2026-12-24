# Changelog

## [1.18.1](https://github.com/jmischler72/mqtt-dashboard/compare/v1.18.0...v1.18.1) (2026-12-24)


### Bug Fixes

* **deps:** resolve vulnerable postcss-selector-parser and golang.org/x/net ([#293](https://github.com/jmischler72/mqtt-dashboard/issues/293)) ([64f5f68](https://github.com/jmischler72/mqtt-dashboard/commit/64f5f6887361bdb8da0754cdf8a252535005d6f4))


### Chores

* **ci:** scope desktop CI to desktop files and add fast compile check ([#295](https://github.com/jmischler72/mqtt-dashboard/issues/295)) ([1abacf5](https://github.com/jmischler72/mqtt-dashboard/commit/1abacf586f6c6e45b29935d18fb6f0872c873576))

## [1.18.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.17.0...v1.18.0) (2026-12-19)


### Features

* **desktop:** add arm64 builds, Windows metadata, faster CI, and release download tables ([#288](https://github.com/jmischler72/mqtt-dashboard/issues/288)) ([86b3b57](https://github.com/jmischler72/mqtt-dashboard/commit/86b3b57062f625ff10a1ba2dabd2371db48b64bc))

## [1.17.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.16.0...v1.17.0) (2026-12-19)


### Features

* **desktop:** add cross-platform desktop apps via Wails v3 ([#285](https://github.com/jmischler72/mqtt-dashboard/issues/285)) ([914dda5](https://github.com/jmischler72/mqtt-dashboard/commit/914dda5cd877e8c5d34532a2f2e08df0d1bd72d1))
* **mcp:** add create_broker tool & default new brokers to enabled ([#286](https://github.com/jmischler72/mqtt-dashboard/issues/286)) ([6bd5b1c](https://github.com/jmischler72/mqtt-dashboard/commit/6bd5b1ca636f85989bb075756effdcaa0ede48e4))


### Chores

* **deps-dev:** bump the dev-deps group across 1 directory with 5 updates ([#282](https://github.com/jmischler72/mqtt-dashboard/issues/282)) ([34e7054](https://github.com/jmischler72/mqtt-dashboard/commit/34e705432218595303f61a5a0f63296f1f0f5cb1))
* **deps:** bump alpine from 3.24 to 3.25 ([#275](https://github.com/jmischler72/mqtt-dashboard/issues/275)) ([255f9dc](https://github.com/jmischler72/mqtt-dashboard/commit/255f9dc25aeeb804f5a714324887dd0994ebbf6d))
* **deps:** bump cronstrue from 3.61.0 to 3.69.0 in /frontend ([#281](https://github.com/jmischler72/mqtt-dashboard/issues/281)) ([85cef91](https://github.com/jmischler72/mqtt-dashboard/commit/85cef91b17634f39c074434d70687a6e423997a3))
* **deps:** bump github.com/tidwall/gjson in /backend ([#276](https://github.com/jmischler72/mqtt-dashboard/issues/276)) ([20bbe92](https://github.com/jmischler72/mqtt-dashboard/commit/20bbe9200e17e016ff586cd2442f478ce494af24))
* **frontend:** migrate from ESLint/Prettier to Biome and upgrade TypeScript to 7.1 ([#279](https://github.com/jmischler72/mqtt-dashboard/issues/279)) ([ee9705d](https://github.com/jmischler72/mqtt-dashboard/commit/ee9705d7b52c4acafac85b61bc0c967b565adced))

## [1.16.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.15.0...v1.16.0) (2026-12-08)


### Features

* **auth:** add configurable auth page ([#266](https://github.com/jmischler72/mqtt-dashboard/issues/266)) ([0182c3b](https://github.com/jmischler72/mqtt-dashboard/commit/0182c3bd2ecd76c030672d86cb7999888660482a))


### Chores

* **deps-dev:** bump cross-spawn from 7.0.6 to 7.1.2 in /frontend ([#268](https://github.com/jmischler72/mqtt-dashboard/issues/268)) ([04d4217](https://github.com/jmischler72/mqtt-dashboard/commit/04d4217ea6dece03edb67f367d0fd64412a1d1cf))
* **deps-dev:** bump minimatch from 11.0.9 to 11.0.10 in /frontend ([#269](https://github.com/jmischler72/mqtt-dashboard/issues/269)) ([4885a1e](https://github.com/jmischler72/mqtt-dashboard/commit/4885a1ed2c41e601532d4818995fde79a141ab6d))
* **deps-dev:** bump the dev-deps group across 1 directory with 17 updates ([#265](https://github.com/jmischler72/mqtt-dashboard/issues/265)) ([aa257c7](https://github.com/jmischler72/mqtt-dashboard/commit/aa257c72c0eafb481588e65835431a5bbed70d40))
* **deps-dev:** bump the dev-deps group in /frontend with 6 updates ([#273](https://github.com/jmischler72/mqtt-dashboard/issues/273)) ([142f276](https://github.com/jmischler72/mqtt-dashboard/commit/142f2765585bd968aee8e62f2bd21a1e9849c367))
* **deps:** bump cronstrue from 3.38.0 to 3.51.0 in /frontend ([#263](https://github.com/jmischler72/mqtt-dashboard/issues/263)) ([243f9ca](https://github.com/jmischler72/mqtt-dashboard/commit/243f9cae32986df0fb1efddea14474db6c1c76cc))
* **deps:** bump cronstrue from 3.51.0 to 3.61.0 in /frontend ([#274](https://github.com/jmischler72/mqtt-dashboard/issues/274)) ([5a5deb0](https://github.com/jmischler72/mqtt-dashboard/commit/5a5deb083c89350b1fde372afa66f0fbf3adc294))
* **deps:** bump github.com/eclipse/paho.mqtt.golang from 1.5.1 to 1.5.2 in /backend ([#261](https://github.com/jmischler72/mqtt-dashboard/issues/261)) ([5046bdd](https://github.com/jmischler72/mqtt-dashboard/commit/5046bddc68ed6d4d740a25b882a87e3b1c4ce5bc))
* **deps:** bump github.com/go-co-op/gocron/v2 in /backend ([#257](https://github.com/jmischler72/mqtt-dashboard/issues/257)) ([2b353f9](https://github.com/jmischler72/mqtt-dashboard/commit/2b353f95ac763af6319fee3f056b631d24c84647))
* **deps:** bump github.com/tidwall/gjson in /backend ([#264](https://github.com/jmischler72/mqtt-dashboard/issues/264)) ([0150587](https://github.com/jmischler72/mqtt-dashboard/commit/01505872844e3e3c6c3ba3c7c8192c4624420b78))
* **deps:** bump github.com/tidwall/gjson in /backend ([#271](https://github.com/jmischler72/mqtt-dashboard/issues/271)) ([ca8581b](https://github.com/jmischler72/mqtt-dashboard/commit/ca8581ba3bc5367c043839d91634ada2e96f40f8))
* **deps:** bump modernc.org/sqlite from 1.61.0 to 1.64.0 in /backend ([#262](https://github.com/jmischler72/mqtt-dashboard/issues/262)) ([4ef89f3](https://github.com/jmischler72/mqtt-dashboard/commit/4ef89f3ae4d6131bb82da8fac4d4f21002a332b2))
* **deps:** bump react-router and react-router-dom in /frontend ([#270](https://github.com/jmischler72/mqtt-dashboard/issues/270)) ([74ebfa9](https://github.com/jmischler72/mqtt-dashboard/commit/74ebfa91ba81a122507d979f5258d72b6679f14b))
* **deps:** bump the react-ecosystem group across 1 directory with 3 updates ([#272](https://github.com/jmischler72/mqtt-dashboard/issues/272)) ([fb79146](https://github.com/jmischler72/mqtt-dashboard/commit/fb791465d6bef9a9a2fd277372f8c601c88c6795))

## [1.15.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.14.2...v1.15.0) (2026-11-04)


### Features

* **mcp:** add built-in Model Context Protocol server and configuration UI ([#238](https://github.com/jmischler72/mqtt-dashboard/issues/238)) ([e2b124b](https://github.com/jmischler72/mqtt-dashboard/commit/e2b124b0d890e92df59e41f0bdac459a2290fb26))


### Bug Fixes

* **demo:** reset mcp server state and active sessions on demo auto-reset ([#239](https://github.com/jmischler72/mqtt-dashboard/issues/239)) ([d6c4c86](https://github.com/jmischler72/mqtt-dashboard/commit/d6c4c86703cd58a1f5f2af2ec2975d842ae8480e))
* **navbar:** collapse page selector when too many element in navbar ([#235](https://github.com/jmischler72/mqtt-dashboard/issues/235)) ([072749a](https://github.com/jmischler72/mqtt-dashboard/commit/072749a83b85319b9d55dfe992c33a726ed756f2))
* **payload-system:** better design and handling of templating system ([#247](https://github.com/jmischler72/mqtt-dashboard/issues/247)) ([d49f57c](https://github.com/jmischler72/mqtt-dashboard/commit/d49f57ca58b45951fcb1a7626bba91c6faa5aee9))


### Code Refactoring

* **frontend:** enforce consistent DaisyUI semantic theme tokens and components ([#236](https://github.com/jmischler72/mqtt-dashboard/issues/236)) ([af12f55](https://github.com/jmischler72/mqtt-dashboard/commit/af12f55c43089d36aad327fbede4550b5e8547e1)), closes [#136](https://github.com/jmischler72/mqtt-dashboard/issues/136)
* **ui:** clean up UI wordings, icon-driven UX, and payload preview ([#248](https://github.com/jmischler72/mqtt-dashboard/issues/248)) ([1a73614](https://github.com/jmischler72/mqtt-dashboard/commit/1a73614011a34c9d80b3e22d35735f3a42e7004c))


### Chores

* **deps-dev:** bump the dev-deps group in /frontend with 2 updates ([#245](https://github.com/jmischler72/mqtt-dashboard/issues/245)) ([f1e6a59](https://github.com/jmischler72/mqtt-dashboard/commit/f1e6a59c45a6e8d2aa50511a88c9d13a1ec7a2ff))
* **deps-dev:** bump the dev-deps group in /frontend with 3 updates ([#241](https://github.com/jmischler72/mqtt-dashboard/issues/241)) ([ff1b288](https://github.com/jmischler72/mqtt-dashboard/commit/ff1b28803b9f545df11d6056caa58c60b148e71a))
* **deps-dev:** bump the dev-deps group in /frontend with 7 updates ([#231](https://github.com/jmischler72/mqtt-dashboard/issues/231)) ([7d401f1](https://github.com/jmischler72/mqtt-dashboard/commit/7d401f11ffcd52c7e75e70369fc75c16bdf19451))
* **deps:** bump cronstrue from 3.31.0 to 3.32.0 in /frontend ([#232](https://github.com/jmischler72/mqtt-dashboard/issues/232)) ([c8b7ea2](https://github.com/jmischler72/mqtt-dashboard/commit/c8b7ea2a54fb4470df3b04a2633943de4f62bcef))
* **deps:** bump cronstrue from 3.32.0 to 3.38.0 in /frontend ([#242](https://github.com/jmischler72/mqtt-dashboard/issues/242)) ([ac1efb6](https://github.com/jmischler72/mqtt-dashboard/commit/ac1efb6a93a437b044945bbfb412094a57286fce))
* **deps:** bump github.com/go-chi/chi/v5 in /backend ([#229](https://github.com/jmischler72/mqtt-dashboard/issues/229)) ([9dd6907](https://github.com/jmischler72/mqtt-dashboard/commit/9dd6907bb22b498b1632b7797cf72a44cc451fd4))
* **deps:** bump github.com/go-co-op/gocron/v2 in /backend ([#244](https://github.com/jmischler72/mqtt-dashboard/issues/244)) ([cf352e1](https://github.com/jmischler72/mqtt-dashboard/commit/cf352e1e64b0741e781fa5749f53eea98432a8fa))
* **deps:** bump modernc.org/sqlite from 1.60.1 to 1.61.0 in /backend ([#243](https://github.com/jmischler72/mqtt-dashboard/issues/243)) ([31d9931](https://github.com/jmischler72/mqtt-dashboard/commit/31d99314f1d904c8e8f5ffa46fb944d162151800))

## [1.14.2](https://github.com/jmischler72/mqtt-dashboard/compare/v1.14.1...v1.14.2) (2026-10-18)


### Performance Improvements

* **docker:** optimize multi-arch build and adopt httplog for request logging ([#227](https://github.com/jmischler72/mqtt-dashboard/issues/227)) ([5f4d266](https://github.com/jmischler72/mqtt-dashboard/commit/5f4d266b0ef9c8853a8aea253611aabb585079b4))

## [1.14.1](https://github.com/jmischler72/mqtt-dashboard/compare/v1.14.0...v1.14.1) (2026-10-18)


### Bug Fixes

* **config:** show warning outline on entire broker/topic input and fix dark mode ([#224](https://github.com/jmischler72/mqtt-dashboard/issues/224)) ([d0730f5](https://github.com/jmischler72/mqtt-dashboard/commit/d0730f548afa10908c26c8f96d02a868d23fa64e))
* **dashboard:** resolve clipped panel highlight on redirect ([#217](https://github.com/jmischler72/mqtt-dashboard/issues/217)) ([#225](https://github.com/jmischler72/mqtt-dashboard/issues/225)) ([2463205](https://github.com/jmischler72/mqtt-dashboard/commit/2463205aba9f1bdc69402c191c983d79db5ec1db))
* **dashboard:** use overlay pseudo-element to prevent clipped panel highlight ([#226](https://github.com/jmischler72/mqtt-dashboard/issues/226)) ([37b1960](https://github.com/jmischler72/mqtt-dashboard/commit/37b1960b7fa35a0c70267b0dea9fcde808de2469))
* **demo:** handle demo database auto-reset in backend and fix release webhook ([#219](https://github.com/jmischler72/mqtt-dashboard/issues/219)) ([044f734](https://github.com/jmischler72/mqtt-dashboard/commit/044f73457ee015c31e23f8e76060051fd9170648))
* **demo:** prevent opacity leak on sticky demo banner when scrolling ([#222](https://github.com/jmischler72/mqtt-dashboard/issues/222)) ([e8c927d](https://github.com/jmischler72/mqtt-dashboard/commit/e8c927d2db3965d55cd5c5c5acaab0877046efa0))
* **layout:** remove edit mode blue line when changing page ([#223](https://github.com/jmischler72/mqtt-dashboard/issues/223)) ([44cedb8](https://github.com/jmischler72/mqtt-dashboard/commit/44cedb84b1a3b20980de50ba0ff0610e4006941b)), closes [#213](https://github.com/jmischler72/mqtt-dashboard/issues/213)

## [1.14.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.13.1...v1.14.0) (2026-10-18)


### Features

* **demo:** add demo notice banner and deployment configuration ([#199](https://github.com/jmischler72/mqtt-dashboard/issues/199)) ([#201](https://github.com/jmischler72/mqtt-dashboard/issues/201)) ([6d1bc0c](https://github.com/jmischler72/mqtt-dashboard/commit/6d1bc0c7de080b50022556d4cf1105d94f97c567))
* **layout:** add duplicate and copy/move panel across dashboards ([#197](https://github.com/jmischler72/mqtt-dashboard/issues/197)) ([#198](https://github.com/jmischler72/mqtt-dashboard/issues/198)) ([cbb51da](https://github.com/jmischler72/mqtt-dashboard/commit/cbb51da3f42caf0b6082da32f09bcf12fc834e21))
* **logic-panel:** add panel + config and entries in automations page ([#194](https://github.com/jmischler72/mqtt-dashboard/issues/194)) ([3ddc248](https://github.com/jmischler72/mqtt-dashboard/commit/3ddc248641631b7467840c048e32a12f405fafbc))
* **panels:** add date to tooltip and midnight line markers on graph ([#215](https://github.com/jmischler72/mqtt-dashboard/issues/215)) ([7950bde](https://github.com/jmischler72/mqtt-dashboard/commit/7950bdeea28c130b2181a3f503ef45f51f1dcf82)), closes [#211](https://github.com/jmischler72/mqtt-dashboard/issues/211)


### Bug Fixes

* **dashboard:** allow bottom panels to be resized in height ([#210](https://github.com/jmischler72/mqtt-dashboard/issues/210)) ([#212](https://github.com/jmischler72/mqtt-dashboard/issues/212)) ([d1936c2](https://github.com/jmischler72/mqtt-dashboard/commit/d1936c211bd37ee7deb6d447b181e0bb853d5d8f))
* **release:** resolve goreleaser build flags and unhide chores in changelog ([#216](https://github.com/jmischler72/mqtt-dashboard/issues/216)) ([f369b4e](https://github.com/jmischler72/mqtt-dashboard/commit/f369b4eeae2a59260817d113baf84599138a8284))


### Chores

* **deps-dev:** bump brace-expansion from 5.0.7 to 5.0.12 in /frontend ([#196](https://github.com/jmischler72/mqtt-dashboard/issues/196)) ([18b2058](https://github.com/jmischler72/mqtt-dashboard/commit/18b2058ecb83790e07e713837a3e4860083fe4ee))
* **deps-dev:** bump source-map-js from 1.2.1 to 1.2.2 in /frontend ([#206](https://github.com/jmischler72/mqtt-dashboard/issues/206)) ([c141a21](https://github.com/jmischler72/mqtt-dashboard/commit/c141a217470c6de42b87fc44d04651c930733334))
* **deps-dev:** bump the dev-deps group in /frontend with 6 updates ([#208](https://github.com/jmischler72/mqtt-dashboard/issues/208)) ([a1820c1](https://github.com/jmischler72/mqtt-dashboard/commit/a1820c1fac649be57de18149474aa51dc930f810))
* **deps-dev:** bump the dev-deps group in /frontend with 7 updates ([#203](https://github.com/jmischler72/mqtt-dashboard/issues/203)) ([d6df2cf](https://github.com/jmischler72/mqtt-dashboard/commit/d6df2cf212926c393e6fc64e83d2ce4c329f62e5))
* **deps:** bump cronstrue from 3.27.0 to 3.31.0 in /frontend ([#209](https://github.com/jmischler72/mqtt-dashboard/issues/209)) ([1c0d0ec](https://github.com/jmischler72/mqtt-dashboard/commit/1c0d0ec962b1b7ae7501f9ec781177371f4f74b2))
* **deps:** bump modernc.org/sqlite from 1.59.0 to 1.60.1 in /backend ([#202](https://github.com/jmischler72/mqtt-dashboard/issues/202)) ([48f0357](https://github.com/jmischler72/mqtt-dashboard/commit/48f0357376f2db9d3973d8e81b6e19dca69d05fe))
* **deps:** bump react-grid-layout from 2.2.4 to 2.3.0 in /frontend in the react-ecosystem group across 1 directory ([#207](https://github.com/jmischler72/mqtt-dashboard/issues/207)) ([b04fb5e](https://github.com/jmischler72/mqtt-dashboard/commit/b04fb5ea027fb8f2c9efe7395d27c1f409ea30e5))
* **docker:** optimize Dockerfile and bump Go to 1.27 ([#204](https://github.com/jmischler72/mqtt-dashboard/issues/204)) ([5dea612](https://github.com/jmischler72/mqtt-dashboard/commit/5dea612f3a279eff1e7f7044a6af8db156c4c08f))

## [1.13.1](https://github.com/jmischler72/mqtt-dashboard/compare/v1.13.0...v1.13.1) (2026-09-29)


### Bug Fixes

* **frontend:** wrong sorting in topic msg and next run in automations ([#193](https://github.com/jmischler72/mqtt-dashboard/issues/193)) ([577f31e](https://github.com/jmischler72/mqtt-dashboard/commit/577f31eb2cddfa0c65127e203c1a26c2e3a896aa))

## [1.13.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.12.0...v1.13.0) (2026-09-27)


### Features

* add runtime deployment configuration ([#186](https://github.com/jmischler72/mqtt-dashboard/issues/186)) ([810c858](https://github.com/jmischler72/mqtt-dashboard/commit/810c8585e644d96d1961ba41bf8500fc68f52295))


### Bug Fixes

* **runtime:** resolve sub-path routing, image resolution, and seed configuration ([#187](https://github.com/jmischler72/mqtt-dashboard/issues/187)) ([#190](https://github.com/jmischler72/mqtt-dashboard/issues/190)) ([d78b4c8](https://github.com/jmischler72/mqtt-dashboard/commit/d78b4c85e688a789fdf59e14064ace8555dc13d2))

## [1.12.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.11.0...v1.12.0) (2026-09-23)


### Features

* **automations:** view and manage scheduled cron messages ([#149](https://github.com/jmischler72/mqtt-dashboard/issues/149)) ([#171](https://github.com/jmischler72/mqtt-dashboard/issues/171)) ([0d8e524](https://github.com/jmischler72/mqtt-dashboard/commit/0d8e524002b00a9af18ec02d3eac216fe7625527))
* **config-modal:** redesign broker/topic card and payload card ([#184](https://github.com/jmischler72/mqtt-dashboard/issues/184)) ([59e38e7](https://github.com/jmischler72/mqtt-dashboard/commit/59e38e7a455ce1c5f580f884c66d4cebe8de5542))
* **log-panel:** show originating panel badge in logs ([#148](https://github.com/jmischler72/mqtt-dashboard/issues/148)) ([#175](https://github.com/jmischler72/mqtt-dashboard/issues/175)) ([acbf77a](https://github.com/jmischler72/mqtt-dashboard/commit/acbf77ac4e994a4c0ec30188b3ffcf9d7b72b525))
* **panels:** add graph panel ([#158](https://github.com/jmischler72/mqtt-dashboard/issues/158)) ([635c0c7](https://github.com/jmischler72/mqtt-dashboard/commit/635c0c704bc22b58ada133c74ce8e201ca5cd7e4))


### Bug Fixes

* **automations:** improve sub-navbar design, dashboard filter, and table render ([#172](https://github.com/jmischler72/mqtt-dashboard/issues/172)) ([6d42a80](https://github.com/jmischler72/mqtt-dashboard/commit/6d42a80cb805ac0288b855bd279b2bb412fb5831))
* **core:** release audit fixes & security hardening (WS race, SVG XSS, upload limits, history bounding) ([#178](https://github.com/jmischler72/mqtt-dashboard/issues/178)) ([e69ffd1](https://github.com/jmischler72/mqtt-dashboard/commit/e69ffd187c2e3a68b0d225af8e00d7dff98de58b))

## [1.11.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.10.0...v1.11.0) (2026-09-02)


### Features

* **panels:** add slider panel ([#150](https://github.com/jmischler72/mqtt-dashboard/issues/150)) ([e0a4b3c](https://github.com/jmischler72/mqtt-dashboard/commit/e0a4b3c6e5baf973ef1f1ff4b710a9898793c6a2))
* **panels:** add toggle panel ([#144](https://github.com/jmischler72/mqtt-dashboard/issues/144)) ([016104d](https://github.com/jmischler72/mqtt-dashboard/commit/016104dd143c73e08436f0c7ec9d39afe41f034e))
* **panels:** rebuild config modals around one payload builder ([#153](https://github.com/jmischler72/mqtt-dashboard/issues/153)) ([b74ffef](https://github.com/jmischler72/mqtt-dashboard/commit/b74ffef1cce63c04f441870e184dd19c14edf674))
* **panels:** scale button and cron panels with panel size ([#143](https://github.com/jmischler72/mqtt-dashboard/issues/143)) ([21e0d8e](https://github.com/jmischler72/mqtt-dashboard/commit/21e0d8ef64a3703100be97f0e36062710be22212))


### Bug Fixes

* **frontend:** correct cron step matching, cron search cost, and topic filter wildcards ([#157](https://github.com/jmischler72/mqtt-dashboard/issues/157)) ([bb97fb0](https://github.com/jmischler72/mqtt-dashboard/commit/bb97fb07411dcdef98057d6961a6987dfb615571)), closes [#154](https://github.com/jmischler72/mqtt-dashboard/issues/154) [#155](https://github.com/jmischler72/mqtt-dashboard/issues/155) [#156](https://github.com/jmischler72/mqtt-dashboard/issues/156)

## [1.10.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.9.1...v1.10.0) (2026-08-27)


### Features

* **config:** support seeding dashboards and panels from config file and add dev showcase ([#137](https://github.com/jmischler72/mqtt-dashboard/issues/137)) ([5c6db00](https://github.com/jmischler72/mqtt-dashboard/commit/5c6db00201e35cb58d6e7bdc89d4fe5db51b0450))
* **explorer:** add topic filtering and search highlighting ([#129](https://github.com/jmischler72/mqtt-dashboard/issues/129)) ([a04ec60](https://github.com/jmischler72/mqtt-dashboard/commit/a04ec6039a9b3409154214ba87930665a348ebba))
* **navbar:** redesign navbar and dashboard selector ([#139](https://github.com/jmischler72/mqtt-dashboard/issues/139)) ([4e5149b](https://github.com/jmischler72/mqtt-dashboard/commit/4e5149bb5b93a0650c5e372c72ff441ae0aefdf8))


### Bug Fixes

* **dashboard:** polish edit flow, add unified panel library ([#138](https://github.com/jmischler72/mqtt-dashboard/issues/138)) ([24fbecc](https://github.com/jmischler72/mqtt-dashboard/commit/24fbecce4c44348ee5f9c8c81555b7e592a24c0f))
* **docker:** wait for mosquitto healthcheck before starting dashboard ([#140](https://github.com/jmischler72/mqtt-dashboard/issues/140)) ([7bdcf4e](https://github.com/jmischler72/mqtt-dashboard/commit/7bdcf4e8205e2456bf0cb2a6a9d65fa00a63d3c8))


### Code Refactoring

* **dashboard:** implement generalized panel registry and plugin architecture ([#134](https://github.com/jmischler72/mqtt-dashboard/issues/134)) ([677e673](https://github.com/jmischler72/mqtt-dashboard/commit/677e67373b17ef25e9c8d7a4bb6957ba8c9fad69))
* **panel:** standardize empty states, validation and config modal across panels ([#135](https://github.com/jmischler72/mqtt-dashboard/issues/135)) ([d2ceabf](https://github.com/jmischler72/mqtt-dashboard/commit/d2ceabf6fd97167dd40f48af5ae97a25274ed6ba))

## [1.9.1](https://github.com/jmischler72/mqtt-dashboard/compare/v1.9.0...v1.9.1) (2026-08-23)


### Bug Fixes

* **cron:** fix panel switch toggle, stuck waiting state, and progress bar reset ([#113](https://github.com/jmischler72/mqtt-dashboard/issues/113)) ([#123](https://github.com/jmischler72/mqtt-dashboard/issues/123)) ([a1d02e4](https://github.com/jmischler72/mqtt-dashboard/commit/a1d02e429771668a00097e2a70a869a04f67bcea))

## [1.9.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.8.0...v1.9.0) (2026-08-20)


### Features

* **config:** add initial brokers seeding from config file and dev environment setup ([#116](https://github.com/jmischler72/mqtt-dashboard/issues/116)) ([fdea283](https://github.com/jmischler72/mqtt-dashboard/commit/fdea2837b7b209d51d5f12a1a32264ff6fef81bc))
* **config:** fix client cert layout, unify topic selector & handle wildcard warnings ([#109](https://github.com/jmischler72/mqtt-dashboard/issues/109)) ([f22186f](https://github.com/jmischler72/mqtt-dashboard/commit/f22186f76c66da928433cd4f49ddffaf05a1ddad))
* **gauge:** implement gauge panel type for numbers, booleans, and strings ([#114](https://github.com/jmischler72/mqtt-dashboard/issues/114)) ([2858763](https://github.com/jmischler72/mqtt-dashboard/commit/2858763dddbe867f0dda25bce4b1e7d1eea1a9ed))


### Bug Fixes

* **dashboard:** better starter templates and dev worktree info in credits ([#118](https://github.com/jmischler72/mqtt-dashboard/issues/118)) ([6ce4978](https://github.com/jmischler72/mqtt-dashboard/commit/6ce49788e2145c591f187cb00784b69f943f9502))
* **dashboard:** refine dashboard panel UI logic and wildcard validation ([#117](https://github.com/jmischler72/mqtt-dashboard/issues/117)) ([ba22479](https://github.com/jmischler72/mqtt-dashboard/commit/ba22479ec8d365afafb77c7c101afe3293433e33))

## [1.8.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.7.2...v1.8.0) (2026-08-16)


### Features

* **button-panel:** add option to add confirm dialog before sending message ([#92](https://github.com/jmischler72/mqtt-dashboard/issues/92)) ([#106](https://github.com/jmischler72/mqtt-dashboard/issues/106)) ([04a91d3](https://github.com/jmischler72/mqtt-dashboard/commit/04a91d3bd835be9495bcc248dade6c87c0afd2ab))
* **dashboard:** add import/export of dashboards with json files ([#91](https://github.com/jmischler72/mqtt-dashboard/issues/91)) ([12b326f](https://github.com/jmischler72/mqtt-dashboard/commit/12b326fb12b7d40b0453962305fd5d7d41d10d9b))

## [1.7.2](https://github.com/jmischler72/mqtt-dashboard/compare/v1.7.1...v1.7.2) (2026-07-22)


### Bug Fixes

* **cron:** add expression validation and improve UI feedback ([#89](https://github.com/jmischler72/mqtt-dashboard/issues/89)) ([ae83d29](https://github.com/jmischler72/mqtt-dashboard/commit/ae83d29effbabf94cdd69c6d4e128cc476b3784e))

## [1.7.1](https://github.com/jmischler72/mqtt-dashboard/compare/v1.7.0...v1.7.1) (2026-07-16)


### Bug Fixes

* **tabs:** use correctly daisyui tabs + fix deps ([#85](https://github.com/jmischler72/mqtt-dashboard/issues/85)) ([0c5914f](https://github.com/jmischler72/mqtt-dashboard/commit/0c5914f7ee3c20a3ebaef6eeed8d00094cacce91))

## [1.7.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.6.0...v1.7.0) (2026-07-16)


### Features

* **responsive:** implement mobile navigation and layout adjustments ([#84](https://github.com/jmischler72/mqtt-dashboard/issues/84)) ([0936ab8](https://github.com/jmischler72/mqtt-dashboard/commit/0936ab8b4529f1da5398c6415b91074e2944c635))


### Bug Fixes

* **layout:** adjust panel dimensions for separator type in CreatePanel method ([#79](https://github.com/jmischler72/mqtt-dashboard/issues/79)) ([755f76d](https://github.com/jmischler72/mqtt-dashboard/commit/755f76d1ab49b480d08b8d4af0a3031e4c9a12a0))
* **panel:** better style for image and text panels edit modal ([#83](https://github.com/jmischler72/mqtt-dashboard/issues/83)) ([fc6da5b](https://github.com/jmischler72/mqtt-dashboard/commit/fc6da5bde3bb48eb3277235fe05fef8d3adf4e41))

## [1.6.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.5.0...v1.6.0) (2026-06-12)


### Features

* **explorer:** expand/collapse all, wildcard root node, default collapsed tree ([#66](https://github.com/jmischler72/mqtt-dashboard/issues/66)) ([2109beb](https://github.com/jmischler72/mqtt-dashboard/commit/2109bebc74e0b7e1fa068dc11aa68125b72c55d8))


### Bug Fixes

* **panel:** align payload popover position to the right of the label ([#65](https://github.com/jmischler72/mqtt-dashboard/issues/65)) ([6a7fa98](https://github.com/jmischler72/mqtt-dashboard/commit/6a7fa98f7be4db8de6a64b72a389170848c9ce9a))

## [1.5.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.4.0...v1.5.0) (2026-06-12)


### Features

* **dependabot:** enhance React update grouping with additional patterns for types and dev-deps ([#60](https://github.com/jmischler72/mqtt-dashboard/issues/60)) ([46b2718](https://github.com/jmischler72/mqtt-dashboard/commit/46b2718a6456a0c5be719202a3deaf202103f0e0))
* **mqtt:** store qos/retain flags in db + show badges in log panels ([#58](https://github.com/jmischler72/mqtt-dashboard/issues/58)) ([5e419b7](https://github.com/jmischler72/mqtt-dashboard/commit/5e419b7eb86b2995386f2c4116797c38aa272978))


### Bug Fixes

* **mqtt:** improve mutex handling in Connect and Subscribe methods ([#64](https://github.com/jmischler72/mqtt-dashboard/issues/64)) ([6f5c3de](https://github.com/jmischler72/mqtt-dashboard/commit/6f5c3defcf12423026d6d71394a5a9e64caf3d1e))

## [1.4.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.3.0...v1.4.0) (2026-06-11)


### Features

* **panels:** add visual panels + preview ([#55](https://github.com/jmischler72/mqtt-dashboard/issues/55)) ([eccdd4d](https://github.com/jmischler72/mqtt-dashboard/commit/eccdd4d6bc0b24ddf5555229379454ef896be6d4))

## [1.3.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.2.0...v1.3.0) (2026-06-09)


### Features

* **explorer:** add cumulative show toggle for parent topic messages ([#52](https://github.com/jmischler72/mqtt-dashboard/issues/52)) ([da9898e](https://github.com/jmischler72/mqtt-dashboard/commit/da9898e475766e9bde506dc45e6923d6cba51724))
* **panels:** add a new stats panel for topics ([#53](https://github.com/jmischler72/mqtt-dashboard/issues/53)) ([32beeef](https://github.com/jmischler72/mqtt-dashboard/commit/32beeef3a53961c560c15a393e84d7badd6087e5))


### Bug Fixes

* **CronPanel:** adjust width styling for countdown display ([#51](https://github.com/jmischler72/mqtt-dashboard/issues/51)) ([aa616d6](https://github.com/jmischler72/mqtt-dashboard/commit/aa616d656de8b5cd2eb34ad177a2ddb0dcc23fb4))
* **panel:** correct hover popovers for topic summary and payload preview ([#48](https://github.com/jmischler72/mqtt-dashboard/issues/48)) ([ac374d3](https://github.com/jmischler72/mqtt-dashboard/commit/ac374d3334f7e203a46f013ac9b2c51de9acc0a9))
* **sys_topics:** rename show_sys_topics to save_sys_topics and update show sys topic in explorer ([#50](https://github.com/jmischler72/mqtt-dashboard/issues/50)) ([719a808](https://github.com/jmischler72/mqtt-dashboard/commit/719a8085dd606f83f81b51281b2f35ab054be8f6))

## [1.2.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.1.3...v1.2.0) (2026-06-09)


### Features

* **config:** show and clear MQTT history size ([#47](https://github.com/jmischler72/mqtt-dashboard/issues/47)) ([66d4502](https://github.com/jmischler72/mqtt-dashboard/commit/66d4502e855944f2b7b4749da748f81163985c42))
* **panel:** add arrow icon for meta popover toggle in PanelWrapper ([#39](https://github.com/jmischler72/mqtt-dashboard/issues/39)) ([7c46312](https://github.com/jmischler72/mqtt-dashboard/commit/7c463129b0f61eb78dcc0b082d5e6b137d2e11d2))
* **panels:** add pinable sub-header that shows infos about panel + redesign cron/input panels  ([#37](https://github.com/jmischler72/mqtt-dashboard/issues/37)) ([392a7c3](https://github.com/jmischler72/mqtt-dashboard/commit/392a7c33f25b7640cf86aad43c507ee832f809c6))


### Bug Fixes

* **panel:** prevent event propagation on title input mouse down in PanelWrapper ([#46](https://github.com/jmischler72/mqtt-dashboard/issues/46)) ([47468e9](https://github.com/jmischler72/mqtt-dashboard/commit/47468e97effc875ea2c4261e245af87cee6802c6))
* **registry:** update MQTT message topics for 5-minute stats in registry.go ([#45](https://github.com/jmischler72/mqtt-dashboard/issues/45)) ([fb1bd3d](https://github.com/jmischler72/mqtt-dashboard/commit/fb1bd3ddd28ee0f8e89a6ecdf1bcb1b49fc3a3e1))
* **ws:** fix websocket connection origin check in production docker compose ([#44](https://github.com/jmischler72/mqtt-dashboard/issues/44)) ([00d2d93](https://github.com/jmischler72/mqtt-dashboard/commit/00d2d9386d7bf968b5e7f5a98afadfb54f86b39e))

## [1.1.3](https://github.com/jmischler72/mqtt-dashboard/compare/v1.1.2...v1.1.3) (2026-05-28)


### Bug Fixes

* **build:** push package to arm arch for raspi ([#29](https://github.com/jmischler72/mqtt-dashboard/issues/29)) ([5c393b1](https://github.com/jmischler72/mqtt-dashboard/commit/5c393b10c19aaafb52fdb1737387154e1620f0f1))

## [1.1.2](https://github.com/jmischler72/mqtt-dashboard/compare/v1.1.1...v1.1.2) (2026-05-23)


### Bug Fixes

* **deps:** update GitHub Actions to latest ver + create release ([040286b](https://github.com/jmischler72/mqtt-dashboard/commit/040286b403b10d43aef1c1b876bb27fc416edb1d))

## [1.1.1](https://github.com/jmischler72/mqtt-dashboard/compare/v1.1.0...v1.1.1) (2026-05-23)


### Bug Fixes

* **dev:** title + dev issues ([fef0291](https://github.com/jmischler72/mqtt-dashboard/commit/fef0291c6a450f1136e1aaffb20ae57004b519b2))
* **security:** run Dockerfile with appuser permissions and add dependabot configuration ([02b0291](https://github.com/jmischler72/mqtt-dashboard/commit/02b029132c81126042f17d393f2fa6e406be375d))

## [1.1.0](https://github.com/jmischler72/mqtt-dashboard/compare/v1.0.0...v1.1.0) (2026-05-23)


### Features

* **broker:** implement TLS and authentication options for MQTT brokers ([#10](https://github.com/jmischler72/mqtt-dashboard/issues/10)) ([24fe4fa](https://github.com/jmischler72/mqtt-dashboard/commit/24fe4fa96a45989ce78d666784f88ce8182fc05e))
* **explorer:** enhance topic with breadcrumb clickable path segments ([c251842](https://github.com/jmischler72/mqtt-dashboard/commit/c2518427a00ca19cfc3473f1ab969518b9a8937f))
* **explorer:** implement topic picker ([#7](https://github.com/jmischler72/mqtt-dashboard/issues/7)) ([0171192](https://github.com/jmischler72/mqtt-dashboard/commit/0171192ab73003d54fd7e6c67a15ab94cd8af26d))
* **mqtt:** add QoS and retain options for message publishing ([#9](https://github.com/jmischler72/mqtt-dashboard/issues/9)) ([a6ec1fe](https://github.com/jmischler72/mqtt-dashboard/commit/a6ec1fe7c7ae975c909a381143602aada42322a4))
* **navbar:** redirect to config on broker click ([807c274](https://github.com/jmischler72/mqtt-dashboard/commit/807c2744a55d2878d5fa2a5a2291945ecd9401bb))
* **panel:** add position parameters for panel creation and auto-positioning logic ([1899efd](https://github.com/jmischler72/mqtt-dashboard/commit/1899efde8411008db00d89805186bb7c89b39e8c))
* **panels:** scroll on new panel + empty state config when no brokers ([d4e4258](https://github.com/jmischler72/mqtt-dashboard/commit/d4e42581ac535a6a40357d55f3e4983d2a09d7ad))


### Bug Fixes

* **backend:** history storing using worker to handle quick topic sent ([#8](https://github.com/jmischler72/mqtt-dashboard/issues/8)) ([f2367c0](https://github.com/jmischler72/mqtt-dashboard/commit/f2367c00bc949b4b0f4495dc70a912f8b5f59347))
* **db:** serialize DB access to prevent SQLITE_BUSY errors and optimize concurrent access ([70463cc](https://github.com/jmischler72/mqtt-dashboard/commit/70463ccff66e107073d0b13f6e57040ecf19c809))
* **panel:** prevent dragging of panel content by blocking drag events on body ([e297772](https://github.com/jmischler72/mqtt-dashboard/commit/e29777220c52c6a2ef90e8495c32b14ac523f0d6))
* **subscribe:** implement correctly wildcard support for topic filtering ([4386ebb](https://github.com/jmischler72/mqtt-dashboard/commit/4386ebb46bd952f33897130c07b7b887ce154728))

## 1.0.0 (2026-05-20)


### Features

* Add CI workflows for backend and frontend with testing and build steps ([f9eae74](https://github.com/jmischler72/mqtt-dashboard/commit/f9eae742aa5f01f2ee2ec61e0d7be447b970c745))
* add credits modal to Layout component and update logo dimensions ([f34b7b0](https://github.com/jmischler72/mqtt-dashboard/commit/f34b7b031b2f0d3dc902610a7b828b1c9fa889df))
* add logging configuration to mosquitto ([030dc7a](https://github.com/jmischler72/mqtt-dashboard/commit/030dc7abe604cab9c9fe1a0c3c5e6590fb711d9c))
* add StatsCache for MQTT broker statistics and BrokerInfoPanel c… ([#3](https://github.com/jmischler72/mqtt-dashboard/issues/3)) ([6d6fa04](https://github.com/jmischler72/mqtt-dashboard/commit/6d6fa0418440cdacc9e81f4a08a1b525a17aa46b))
* add TODO for multi-broker feature improvements ([864ca24](https://github.com/jmischler72/mqtt-dashboard/commit/864ca246ec37b89f9dd780b79b3d540762bdd97c))
* Add unit tests for MQTT handlers, settings, and WebSocket funct… ([73c82b0](https://github.com/jmischler72/mqtt-dashboard/commit/73c82b065e45d7416f740246d56e68e9d7879114))
* Add unit tests for MQTT handlers, settings, and WebSocket functionality ([e694e04](https://github.com/jmischler72/mqtt-dashboard/commit/e694e04eb5ab14fc95d0f203640bcc782f2c398d))
* **dashboard:** enhance panel drag-and-drop functionality with static layout in edit mode ([c9c687d](https://github.com/jmischler72/mqtt-dashboard/commit/c9c687d6002b298ed62a41d856bcf6b8f2a7ba87))
* **dashboard:** implement dashboard management with create, rename, and delete functionalities ([4594fa8](https://github.com/jmischler72/mqtt-dashboard/commit/4594fa870c8103085dabe0044ea9ce8bb0345bba))
* **dashboard:** implement edit mode toggle and integrate with layout context ([a758c80](https://github.com/jmischler72/mqtt-dashboard/commit/a758c80240c33eabe00596b5a86e9dd874e47fe2))
* **dashboard:** improve loading state handling and UI feedback ([9b56cce](https://github.com/jmischler72/mqtt-dashboard/commit/9b56cce0da8c265ed47922a407cde08c6e3701cf))
* enhance modal box styling and improve log panel auto-scroll functionality ([63f7cd5](https://github.com/jmischler72/mqtt-dashboard/commit/63f7cd52185022fb2fc9daf93e5e6717010ac6bf))
* **explorer:** add Product Requirement Document for MQTT Topic Explorer & History Tracking ([1156663](https://github.com/jmischler72/mqtt-dashboard/commit/1156663ca42ba9171f222ff2c8aadff5a85f85b9))
* implement data retention settings and explorer functionality; add pruning job for mqtt_history ([cfbdd89](https://github.com/jmischler72/mqtt-dashboard/commit/cfbdd89ba4d2ba6db822e6c7c5b3b53057973082))
* implement multi-broker support with UI updates and backend registry ([662e068](https://github.com/jmischler72/mqtt-dashboard/commit/662e068322324a04ed5c26e5421cf1ae5af786bf))
* **layout:** conditionally render dashboard controls based on current route ([28f2125](https://github.com/jmischler72/mqtt-dashboard/commit/28f21250c268cd787ed10a9b6353ed0b6721fa71))
* **log-panel:** add date format selection to log configuration modal ([a736621](https://github.com/jmischler72/mqtt-dashboard/commit/a7366219883541203b681b0917e69c3be767f405))
* **panel:** update minimum height for panels + fix editing modal ([73850e3](https://github.com/jmischler72/mqtt-dashboard/commit/73850e39396c25cbd6398b2603eb9ac604cece79))
* **release:** add prod Dockerfile + release resource for release-please ([#4](https://github.com/jmischler72/mqtt-dashboard/issues/4)) ([a0af6b4](https://github.com/jmischler72/mqtt-dashboard/commit/a0af6b4c2294e30680c1c84733f519a49f3d26ff))
* update favicon and logo SVG files; add new Ideas.md for future enhancements ([825ea27](https://github.com/jmischler72/mqtt-dashboard/commit/825ea27c0dfafe1b9ba067490385fba677f3b203))
* update TODO for multi-broker feature improvements and design adjustments ([a475ca0](https://github.com/jmischler72/mqtt-dashboard/commit/a475ca0f8b3a8c32195e8c013b0aae9145139dbe))


### Bug Fixes

* add panel button not working ([6d67325](https://github.com/jmischler72/mqtt-dashboard/commit/6d67325b8894c79531333185f66cea6e9c8fe8f3))
* **backend:** add test to get above 70 percent code coverage ([574da96](https://github.com/jmischler72/mqtt-dashboard/commit/574da96d57ea36f251d12a25dbafb8f833be5381))
* better loading state + log panel self fetch history + config page layout ([c5a05e5](https://github.com/jmischler72/mqtt-dashboard/commit/c5a05e5bada8b56754876b7a691b47c34d09e559))
* **build:** some build issue and prettier config ([6fd8b59](https://github.com/jmischler72/mqtt-dashboard/commit/6fd8b59f85451b5542e67167f004e389632a7ddf))
* config page default broker name ([cb333b8](https://github.com/jmischler72/mqtt-dashboard/commit/cb333b8bcdf4dbf9e886f08e7400b040c649b3c5))
* enhance MQTTManager with separate live and history harvesters; update ExplorerPage and LogPanel for improved message handling ([82bff9a](https://github.com/jmischler72/mqtt-dashboard/commit/82bff9a22cb48d93a06251ad2549d5a054e8d439))
* ensure prunehistory job starts immediately ([d33436d](https://github.com/jmischler72/mqtt-dashboard/commit/d33436dae5445d6ac55f7b093be9e6aaa532d54f))
* **explorer:** collapse node tree only by clicking the arrow ([0796ece](https://github.com/jmischler72/mqtt-dashboard/commit/0796ece828a007fc84314a86c4cf93bb75a1545c))
* **lint:** fix all errors ([076c102](https://github.com/jmischler72/mqtt-dashboard/commit/076c1027e29a2656c76dd103157d171582557a46))
* **log-panel:** duplicate msg because of react strictmode ([2aa498c](https://github.com/jmischler72/mqtt-dashboard/commit/2aa498cedfd64d37aed6c2a8a72e98b8122f265f))
* **panel:** dont drag and resize when modal is opened ([095c3cf](https://github.com/jmischler72/mqtt-dashboard/commit/095c3cf7d770202a580fc4330a837592e41a80c5))
* **panel:** improve panel visibility logic when editing ([8eca07b](https://github.com/jmischler72/mqtt-dashboard/commit/8eca07bc3ec8e8afc75545b80cd356fee0179ba5))
* some multi-broker feedbacks ([448609c](https://github.com/jmischler72/mqtt-dashboard/commit/448609ce737a5d0ac834ce56ce416eeb7d44201f))
* update config link text to 'Configuration' ([9184ad7](https://github.com/jmischler72/mqtt-dashboard/commit/9184ad78c0a43b55f891ef6ef59f43f77b6035e0))
* **workflows:** remove push triggers from backend and frontend CI configurations ([891c821](https://github.com/jmischler72/mqtt-dashboard/commit/891c8219248c3edcbb8b705c07c8c9fb74ab3490))
* **ws:** fix duplicate msg when # and topic subscriptions are made + cleanup wrong fix of registry ([68d4df0](https://github.com/jmischler72/mqtt-dashboard/commit/68d4df0db4df237abaeb5127ce8830c094e8ca53))


### Code Refactoring

* migrate logging to the slog library for improved consistency and structure + chi middleware skip log for status poll ([3c51073](https://github.com/jmischler72/mqtt-dashboard/commit/3c51073d9bb7ec2e176c7b10ce951d4ea98c7f7d))
* update form structure to use fieldsets for better accessibility and styling ([4d77831](https://github.com/jmischler72/mqtt-dashboard/commit/4d77831d23e45c36ded50534a9d7540769ea7f9c))
