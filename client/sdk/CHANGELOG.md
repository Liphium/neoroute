# Changelog

## [2.0.0](https://github.com/Liphium/neoroute/compare/client/sdk/v2.0.0-rc.1...client/sdk/v2.0.0) (2026-12-31)


### Miscellaneous Chores

* release 2.0.0 ([7bf38e1](https://github.com/Liphium/neoroute/commit/7bf38e1abdcf0e09b17cabc68a3e8897c36a68ec))

## [2.0.0-rc.1](https://github.com/Liphium/neoroute/compare/client/sdk/v1.0.0...client/sdk/v2.0.0-rc.1) (2026-11-08)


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
* Readme stuff ([dfbbbeb](https://github.com/Liphium/neoroute/commit/dfbbbebcf0580607a32e4317dcfb15517d8a6a4f))
* trigger release manually to test it ([3f0c5ce](https://github.com/Liphium/neoroute/commit/3f0c5ce22a42fc95a757d204c8cb66d287a394ad))
* Various fixes and performance improvements ([fd7b428](https://github.com/Liphium/neoroute/commit/fd7b42885b8d9dee864a4bdf67087e900f12646e))

## [1.0.0](https://github.com/Liphium/neoroute/compare/client/v0.6.0...client/v1.0.0) (2026-08-29)


### ⚠ BREAKING CHANGES

* Upgrade everything to Go 1.27 generic methods

### Features

* **client:** remove unneeded generics and type casts ([af2e0c6](https://github.com/Liphium/neoroute/commit/af2e0c6f450e40fc9afd6d31217bda7446c02f03))
* More safety checks for handlers ([9d47b0a](https://github.com/Liphium/neoroute/commit/9d47b0adfd06db5f9314736c79b7c55b08c57c3a))


### Code Refactoring

* Upgrade everything to Go 1.27 generic methods ([67f0a91](https://github.com/Liphium/neoroute/commit/67f0a91e478ef21047696c4c210d9ea4c2ae4d9a))

## [0.6.0](https://github.com/Liphium/neoroute/compare/client/v0.5.0...client/v0.6.0) (2026-07-11)


### ⚠ BREAKING CHANGES

* **client:** rename the RouteNoop function to RoutePing

### Features

* **client:** add run error handler function with default logger to avoid nil pointer ([7ee50b3](https://github.com/Liphium/neoroute/commit/7ee50b310c1ffa580948bd12d4547302d5d3c87b))


### Code Refactoring

* **client:** rename the RouteNoop function to RoutePing ([a75c651](https://github.com/Liphium/neoroute/commit/a75c651a350bb0a35dc47bcbeceafb5a859fa28b))

## [0.5.0](https://github.com/Liphium/neoroute/compare/client-v0.4.0...client/v0.5.0) (2026-06-30)


### ⚠ BREAKING CHANGES

* **client:** return only one error instead of an user error string and  an error and use a custom error for user errors instead

### Features

* **client:** return only one error instead of an user error string and  an error and use a custom error for user errors instead ([5e76825](https://github.com/Liphium/neoroute/commit/5e76825a63e5a21df34bd93289f5ec71cbf81404))

## [0.4.0](https://github.com/Liphium/neoroute/compare/client-v0.3.0...client-v0.4.0) (2026-06-27)


### ⚠ BREAKING CHANGES

* move transporter to extra modules, to avoid unused imports

### Features

* add client ([1865a72](https://github.com/Liphium/neoroute/commit/1865a72bfe17567ae289ba6fa2ce6a50cb8fe8ee))
* add http transporter for client and make Receiver easier to use with send ([50dfebb](https://github.com/Liphium/neoroute/commit/50dfebb047baee3bf55b935c3d45359526209ceb))
* remove error return from client receiver ([4862728](https://github.com/Liphium/neoroute/commit/4862728bc9df031adf6589e3aad8ba16f4c0bcce))


### Bug Fixes

* **http:** return error if handshake fails or body cant be read ([5337467](https://github.com/Liphium/neoroute/commit/5337467f9474ed53384cef4ea038b292acf26e39))


### Code Refactoring

* move transporter to extra modules, to avoid unused imports ([652ccd7](https://github.com/Liphium/neoroute/commit/652ccd7c425245255240e5a2918352bfc8f75d2f))

## [0.3.0](https://github.com/Liphium/neoroute/compare/v0.2.0...v0.3.0) (2026-06-27)


### ⚠ BREAKING CHANGES

* move transporter to extra modules, to avoid unused imports

### Code Refactoring

* move transporter to extra modules, to avoid unused imports ([652ccd7](https://github.com/Liphium/neoroute/commit/652ccd7c425245255240e5a2918352bfc8f75d2f))

## [0.2.0](https://github.com/Liphium/neoroute/compare/v0.1.1...v0.2.0) (2026-06-27)


### ⚠ BREAKING CHANGES

* move transporter to extra modules, to avoid unused imports

### Bug Fixes

* **http:** return error if handshake fails or body cant be read ([5337467](https://github.com/Liphium/neoroute/commit/5337467f9474ed53384cef4ea038b292acf26e39))


### Code Refactoring

* move transporter to extra modules, to avoid unused imports ([652ccd7](https://github.com/Liphium/neoroute/commit/652ccd7c425245255240e5a2918352bfc8f75d2f))
