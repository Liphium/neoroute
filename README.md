# Neoroute

![Coverage](https://img.shields.io/badge/Coverage-58.4%25-yellow)
[![Go Reference](https://pkg.go.dev/badge/github.com/Liphium/neoroute/v2.svg)](https://pkg.go.dev/github.com/Liphium/neoroute/v2)
[![Documentation](https://img.shields.io/badge/docs-liphium.dev-blue)](https://liphium.dev/neoroute)
[![Release](https://img.shields.io/github/v/release/Liphium/neoroute?include_prereleases&filter=v2.*&sort=semver)](https://github.com/Liphium/neoroute/releases)

> [!WARNING]
> Neoroute is considered stable, but we still make rapid changes. This project is about finding the perfect abstraction over networking that can do basically anything. This takes time and we think v2 already covers a lot of use cases. However, because v3 is already in the works as we discovered more things we want to solve, we can not recommend using Neoroute in production right now, unless you are ready to deal with breaking protocol changes in v3.

Neoroute is a **batteries-included remote procedure call (RPC) framework** for Golang, running on any protocol you implement (currently HTTP and WebSocket). With our rich tooling, you get **code generation**, an **interactive debugger** for sending requests and a lot more with minimal setup. We have everything you love about RPC and web frameworks, all in one **fully integrated package and ecosystem**.

## Installation

To use Neoroute you need Go version **1.27** or higher. Just add it to your project using `go`:

```bash
go get -u github.com/Liphium/neoroute/v2@latest
```

## Features

- Use the same handlers over multiple protocols
- Rich [routing system](https://liphium.dev/neoroute/guides/routing) with support for middlewares, groups and more
- [Events & adapters](https://liphium.dev/neoroute/guides/events-adapters) for easy server to client communication
- Full support for [HTTP](https://liphium.dev/neoroute/guides/http) and [WebSocket](https://liphium.dev/neoroute/guides/websocket) transporters
- Fast and small messages thanks to [MessagePack](https://msgpack.org/)
  - Some of the fastest encoding and decoding thanks to [msgp](https://github.com/tinylib/msgp)'s code generation
- Client SDKs for [Go](https://liphium.dev/neoroute/sdk/go) and [TypeScript](/neoroute/sdk/typescript)
- Full code generation support for Go and TypeScript using [neogen](https://liphium.dev/neoroute/utility/neogen)
- Interactive debugging CLI using [neodebug](https://liphium.dev/neoroute/utility/neodebug)
- Lots of [testing utilities](https://liphium.dev/neoroute/guides/testing)

## Documentation

We have official documentation available at [liphium.dev/neoroute](https://liphium.dev/neoroute). Feel free to check it out.

There are also examples in the `examples` folder right here in this repository.

## Migrating to v2

To migrate to v2, there are basically no major steps except for changing all of your install paths to the proper v2 versions of the packages. Here is a list of the new install paths:

| Module/package | New install/import path |
| --- | --- |
| Core framework | `github.com/Liphium/neoroute/v2` |
| Neogen command | `github.com/Liphium/neoroute/v2/cmd/neogen` |
| Server HTTP transporter | `github.com/Liphium/neoroute/transporter/http/v2` |
| Server WebSocket transporter | `github.com/Liphium/neoroute/transporter/websocket/v2` |
| Go client SDK | `github.com/Liphium/neoroute/client/sdk/v2` |
| Client HTTP transporter | `github.com/Liphium/neoroute/client/transporter/http/v2` |
| Client WebSocket transporter | `github.com/Liphium/neoroute/client/transporter/websocket/v2` |
| Neodebug | `github.com/Liphium/neoroute/pkg/neodebug/v2` |
| Neodebug config | `github.com/Liphium/neoroute/pkg/neodebug/v2/config` |

Each Go module has its own `/v2` suffix. Packages within a module come after that suffix, as shown by Neogen and Neodebug config above.

You can find a list of the recent major changes at [https://liphium.dev/neoroute-v2](https://liphium.dev/neoroute-v2).

## Use with AI

We provide the entire documentation you're seeing right now for AI as well. It's index is available at [ai.liphium.dev/neoroute/index.md](https://ai.liphium.dev/neoroute/index.md).

You can install our `liphium-neoroute` skill that contains this information and some rules for Neoroute using:

```sh
npx skills add liphium/dev@liphium-neoroute
```

Your agent will love it.

## Contributing

We don't have any hard rules, but please keep in mind the following:

- No full AI PRs or issues: You should know what your code and writing contains, don't commit straight up slop.
- Be friendly with everyone, we're all here working on this project in our free time.

If you then want to contribute, follow this simple process:

1. Create an issue outlining what you want to add or the bug you found.
2. If it's a feature, discuss it with us and we'll see if we add anything like it. Specify if you want to work on it or have already started working on it.
3. If you chose contribution: Create a PR and iterate on it with us, we'll check and review when we have time.
4. When the feature / bug fix is out, the issue will be closed.

We really appreciate any contribution, even if it's just fixing a little thing or improving some documentation.

Thanks to everyone who contributed to Neoroute!

Read more at [liphium.dev/neoroute](https://liphium.dev/neoroute)...
