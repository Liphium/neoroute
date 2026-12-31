# Changelog

## [2.0.0](https://github.com/Liphium/neoroute/compare/client/transporter/websocket/v2.0.0-rc.2...client/transporter/websocket/v2.0.0) (2026-12-31)


### Miscellaneous Chores

* release 2.0.0 ([7bf38e1](https://github.com/Liphium/neoroute/commit/7bf38e1abdcf0e09b17cabc68a3e8897c36a68ec))

## [2.0.0-rc.2](https://github.com/Liphium/neoroute/compare/client/transporter/websocket/v2.0.0-rc.1...client/transporter/websocket/v2.0.0-rc.2) (2026-12-13)


### Features

* **client/websocket:** add configurable ReadLimit to WebSocketTransporter ([#64](https://github.com/Liphium/neoroute/issues/64)) ([29a0162](https://github.com/Liphium/neoroute/commit/29a016243911e147988a79e3dd40ff84d769bff8))

## [2.0.0-rc.1](https://github.com/Liphium/neoroute/compare/client/transporter/websocket/v1.0.2...client/transporter/websocket/v2.0.0-rc.1) (2026-11-08)


### ⚠ BREAKING CHANGES

* Neoroute v2 ([#49](https://github.com/Liphium/neoroute/issues/49))

### Features

* **neodebug:** Add playground for trying out neodebug ([fd7b428](https://github.com/Liphium/neoroute/commit/fd7b42885b8d9dee864a4bdf67087e900f12646e))
* **neodebug:** Fuzzy search for finding routes more easily ([fd7b428](https://github.com/Liphium/neoroute/commit/fd7b42885b8d9dee864a4bdf67087e900f12646e))
* **neodebug:** Input of time is now available ([fd7b428](https://github.com/Liphium/neoroute/commit/fd7b42885b8d9dee864a4bdf67087e900f12646e))
* **neodebug:** Presets: pre-defined requests ([fd7b428](https://github.com/Liphium/neoroute/commit/fd7b42885b8d9dee864a4bdf67087e900f12646e))
* **neogen:** Support to generate structs as tuples in MessagePack ([fd7b428](https://github.com/Liphium/neoroute/commit/fd7b42885b8d9dee864a4bdf67087e900f12646e))
* **neogen:** time.Time is now a specific type (not generated as struct) ([fd7b428](https://github.com/Liphium/neoroute/commit/fd7b42885b8d9dee864a4bdf67087e900f12646e))
* Neoroute v2 ([#49](https://github.com/Liphium/neoroute/issues/49)) ([fd7b428](https://github.com/Liphium/neoroute/commit/fd7b42885b8d9dee864a4bdf67087e900f12646e))


### Bug Fixes

* **neogen:** Neogen no longer generates unexported struct fields ([fd7b428](https://github.com/Liphium/neoroute/commit/fd7b42885b8d9dee864a4bdf67087e900f12646e))
* Various fixes and performance improvements ([fd7b428](https://github.com/Liphium/neoroute/commit/fd7b42885b8d9dee864a4bdf67087e900f12646e))

## [1.0.2](https://github.com/Liphium/neoroute/compare/client/transporter/websocket/v1.0.1...client/transporter/websocket/v1.0.2) (2026-09-06)


### Bug Fixes

* Make routes support pointers due to new generics ([#32](https://github.com/Liphium/neoroute/issues/32)) ([97e4cc2](https://github.com/Liphium/neoroute/commit/97e4cc2f4d4952226303df1e03a677a17eb94e65))
* **schema:** Ignore pointers on first type ([97e4cc2](https://github.com/Liphium/neoroute/commit/97e4cc2f4d4952226303df1e03a677a17eb94e65))
* Various issues introduced through 1.0.0 ([97e4cc2](https://github.com/Liphium/neoroute/commit/97e4cc2f4d4952226303df1e03a677a17eb94e65))

## [1.0.1](https://github.com/Liphium/neoroute/compare/client/transporter/websocket/v1.0.0...client/transporter/websocket/v1.0.1) (2026-09-06)


### Bug Fixes

* Make routes support pointers due to new generics ([#32](https://github.com/Liphium/neoroute/issues/32)) ([97e4cc2](https://github.com/Liphium/neoroute/commit/97e4cc2f4d4952226303df1e03a677a17eb94e65))
* **schema:** Ignore pointers on first type ([97e4cc2](https://github.com/Liphium/neoroute/commit/97e4cc2f4d4952226303df1e03a677a17eb94e65))
* Various issues introduced through 1.0.0 ([97e4cc2](https://github.com/Liphium/neoroute/commit/97e4cc2f4d4952226303df1e03a677a17eb94e65))

## [1.0.0](https://github.com/Liphium/neoroute/compare/client/transporter/websocket/v0.5.1...client/transporter/websocket/v1.0.0) (2026-08-29)


### ⚠ BREAKING CHANGES

* Upgrade everything to Go 1.27 generic methods

### Code Refactoring

* Upgrade everything to Go 1.27 generic methods ([67f0a91](https://github.com/Liphium/neoroute/commit/67f0a91e478ef21047696c4c210d9ea4c2ae4d9a))

## [0.5.1](https://github.com/Liphium/neoroute/compare/client/transporter/websocket/v0.5.0...client/transporter/websocket/v0.5.1) (2026-07-11)


### Bug Fixes

* **client/websocket:** print dial error when read fails ([3c28c07](https://github.com/Liphium/neoroute/commit/3c28c07d1b028864c602c246036b18a1cea010af))

## [0.5.0](https://github.com/Liphium/neoroute/compare/client/transporter/websocket/v0.4.1...client/transporter/websocket/v0.5.0) (2026-06-28)


### Features

* **client/websocket:** use replacer to always use the newest version of neoroute with new releases ([951f728](https://github.com/Liphium/neoroute/commit/951f728dec27256cb89b005275c601ebcac6ae63))

## [0.4.1](https://github.com/Liphium/neoroute/compare/client/transporter/websocket-v0.4.0...client/transporter/websocket/v0.4.1) (2026-06-27)


### Bug Fixes

* trigger release manually to test it ([3f0c5ce](https://github.com/Liphium/neoroute/commit/3f0c5ce22a42fc95a757d204c8cb66d287a394ad))

## [0.4.0](https://github.com/Liphium/neoroute/compare/client/transporter/websocket-v0.3.0...client/transporter/websocket-v0.4.0) (2026-06-27)


### ⚠ BREAKING CHANGES

* move transporter to extra modules, to avoid unused imports

### Bug Fixes

* **client/websocket:** make module importable ([d2e3ea7](https://github.com/Liphium/neoroute/commit/d2e3ea7ec38fbdde1888e0a567cc4793192ae407))


### Code Refactoring

* move transporter to extra modules, to avoid unused imports ([652ccd7](https://github.com/Liphium/neoroute/commit/652ccd7c425245255240e5a2918352bfc8f75d2f))

## [0.3.0](https://github.com/Liphium/neoroute/compare/v0.2.0...v0.3.0) (2026-06-27)


### ⚠ BREAKING CHANGES

* move transporter to extra modules, to avoid unused imports

### Bug Fixes

* **client/websocket:** make module importable ([d2e3ea7](https://github.com/Liphium/neoroute/commit/d2e3ea7ec38fbdde1888e0a567cc4793192ae407))


### Code Refactoring

* move transporter to extra modules, to avoid unused imports ([652ccd7](https://github.com/Liphium/neoroute/commit/652ccd7c425245255240e5a2918352bfc8f75d2f))

## [0.2.0](https://github.com/Liphium/neoroute/compare/v0.1.1...v0.2.0) (2026-06-27)


### ⚠ BREAKING CHANGES

* move transporter to extra modules, to avoid unused imports

### Bug Fixes

* **client/websocket:** make module importable ([d2e3ea7](https://github.com/Liphium/neoroute/commit/d2e3ea7ec38fbdde1888e0a567cc4793192ae407))


### Code Refactoring

* move transporter to extra modules, to avoid unused imports ([652ccd7](https://github.com/Liphium/neoroute/commit/652ccd7c425245255240e5a2918352bfc8f75d2f))
