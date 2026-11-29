# Kura

[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](https://www.gnu.org/licenses/gpl-3.0)
[![Build Status](https://img.shields.io/github/actions/workflow/status/swiftly-headquarters/kura/build.yml?branch=main)](https://github.com/swiftly-headquarters/kura/actions)

Bootstraps new apps on the SwiftlyLabs stack.

## Install

With Go installed:

```bash
go install github.com/swiftly-headquarters/kura@latest
```

This puts `kura` in `$(go env GOPATH)/bin` (or `GOBIN`), which must be on your `PATH`. The binary is static and has the templates built in, so you can copy it anywhere.

Or grab an archive from the [latest release](https://github.com/swiftly-headquarters/kura/releases/latest):

| Archive                                                                                                                 | Use when            |
| ----------------------------------------------------------------------------------------------------------------------- | ------------------- |
| [`kura-win-x64.zip`](https://github.com/swiftly-headquarters/kura/releases/latest/download/kura-win-x64.zip)             | Windows             |
| [`kura-linux-x64.zip`](https://github.com/swiftly-headquarters/kura/releases/latest/download/kura-linux-x64.zip)         | Linux               |
| [`kura-linux-arm64.zip`](https://github.com/swiftly-headquarters/kura/releases/latest/download/kura-linux-arm64.zip)     | Linux on ARM        |
| [`kura-osx-arm64.zip`](https://github.com/swiftly-headquarters/kura/releases/latest/download/kura-osx-arm64.zip)         | macOS Apple Silicon |

On Linux and macOS, `chmod +x kura` after unzipping.

To build it yourself: `CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o kura .`

## Usage

```bash
kura new web [-module github.com/acme/my-app] my-app
```

`kura new` needs Go, Node 22+ and npm on `PATH`, and network access. The app it creates does not need Kura to run or build.

## Templates

| Template | Creates |
| -------- | ------- |
| `web`    | `server/`: Go server on [minato](https://github.com/swiftly-headquarters/minato). `web/`: React app with Vite and [Kumiko](https://kumiko.swiftlylabs.net). `railpack.json`: builds both into one image. |

`kura new web` writes the template, then runs:

1. `go mod tidy` in `server`, which picks the latest minato.
2. `npm install` in `web`.
3. `npx shadcn add @kumiko/button @kumiko/card @kumiko/input`, for the example page.
4. `npm run sdk`: the server writes its gRPC contract (`server/api.proto`), and [takumi](https://github.com/swiftly-headquarters/takumi) turns it into a gRPC-web TypeScript client in `web/src/sdk`.

How the app works:

- **Production:** `npm run build` writes the web app to `server/dist/web`, and the server embeds it with `go:embed` and serves it as an SPA. The same port serves REST, gRPC and gRPC-web.
- **Development:** `go run . -dev` proxies everything that is not an API route to Vite on `:5173`, including the hot-reload WebSocket.
- **Railpack:** `go.work` makes Railpack use its Go provider. The build step first runs `npm ci && npm run build` in `web`, then builds the Go server, and the image holds only the binary.

## Commands in an app

Run these from the app root (the folder with `server/` and `web/`):

| Command | Does |
| ------- | ---- |
| `kura dev [-addr :8080]` | Builds the server, then runs it in dev-proxy mode next to Vite. Open the server's address, not :5173. Ctrl-C stops both. |

`kura dev` watches `server/` (`.go` files, `go.mod`, `go.sum`). On each save it rebuilds and restarts the server. If the API changed, it also rewrites `server/api.proto` and `web/src/sdk`, and Vite hot-reloads the page. A build error is printed and the previous server keeps running. If the server crashes, `kura dev` waits for the next save. If Vite exits, everything stops. Changes outside `server/` (a local module in `go.work`, for example) are not watched.
| `kura build [flags]` | Runs `railpack build .` and passes the flags on, for example `kura build --name my-app`. Needs [Railpack](https://railpack.com/installation) on `PATH` and a BuildKit it can reach. |

`kura dev` needs `npm install` to have run in `web`, which `kura new` does. To regenerate the SDK after changing routes, run `npm run sdk` in `web`.

The generated README covers the day-to-day commands.

## Layout

| Path                 | Purpose |
| -------------------- | ------- |
| `main.go`            | CLI: arguments, rendering, the post-render commands. |
| `templates`          | Embedded templates. Files ending in `.tmpl` go through `text/template` (`.Name`, `.Module`, `.Package`); a leading `_` becomes `.`. |
| `tests`              | External tests, mirroring the package layout. |

## Development

```bash
go vet ./...
go test ./...
```

## License

GPL-3.0. See [LICENSE](LICENSE).
