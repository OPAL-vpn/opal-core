# opal-core

The open client core of Opal VPN, written in Go.

> **Status: early development.** The repository holds the skeleton: the
> layout, the checks and the documents. There is no behaviour yet; the only
> command that does anything is `opal version`.

## Why

People connect to Opal with third-party proxy clients. Such a client can be
outdated, incompatible or fake, and nobody can tell a broken service from a
broken client.

opal-core is the part every client of our own will share. It signs in to the
account without the website, fetches and refreshes the subscription, checks
profiles end to end and connects through a proxy engine. The interface, the
engine and the operating system change; the core stays.

## A workshop, not a multitool

Every program is a small `cmd/*/main.go` that assembles itself from shared
parts. New behaviour arrives as a new adapter or a new program, not as a new
flag.

The first program is `opal`, a command-line tool for Linux and then macOS that
works as a local SOCKS and HTTP proxy.

## Install

```sh
go install github.com/OPAL-vpn/opal-core/cmd/opal@latest
opal version
```

There are no prebuilt binaries and no release process yet.

## Roadmap

After every stage the tool builds and the checks are green.

| Stage | What appears |
|---|---|
| 0. Skeleton | The module, the layout, CI, linters, layer rules, documents. No behaviour |
| 1. Domain | Session, subscription, connection and probe as types that are always valid |
| 2. Sign-in | `opal login`, `opal logout`, `opal account` |
| 3. Subscription | `opal refresh`, `opal profiles` |
| 4. Connection | `opal run` in the foreground: first traffic through the proxy |
| 5. Probes | `opal probe` |
| 6. Background | `opal up`, `opal down`, `opal status`, `opal enable`, the status socket |
| 7. macOS | The launchd adapter |

Not planned for now: capturing all traffic of the system, a terminal
interface, mobile applications, payments, switching profiles automatically,
self-update, Windows.

## Documents

- [ARCHITECTURE.md](ARCHITECTURE.md) — the layers, the packages, what checks
  the rules and what the checks do not see.
- [docs/decisions/](docs/decisions/) — why it is built this way.
- [CONTRIBUTING.md](CONTRIBUTING.md) — how to propose a change.
- [AGENTS.md](AGENTS.md) — instructions for coding agents.
- [SECURITY.md](SECURITY.md) — how to report a vulnerability.

## Development

```sh
make check
```

It runs everything CI runs. You need Go (the version in `go.mod`), GNU Make,
git, and a C compiler for the race detector. `make tools` installs the pinned
linters into `.bin/`.

## Licence

[MPL-2.0](LICENSE).
