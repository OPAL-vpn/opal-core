# 0008. Embed xray-core in one adapter

Status: accepted

## Context and Problem Statement

The first engine behind the port
([0007](0007-hide-the-engine-behind-a-port.md)) is xray-core, which is
written in Go. It can be linked into the program or run next to it.

## Considered Options

- Embed xray-core as a Go library.
- Ship the xray program and run it as a child process.

## Decision Outcome

Embed it, and let exactly one package import it: `internal/adapters/xray`.

One file is enough to install the tool, with `go install`. A child process
means a second file to find, verify and keep in step with the first, and in a
mobile application it is not an option at all.

The library is required by commit hash. The release numbers of xray do not
follow the versioning of Go modules, so a release cannot be required by its
tag.

### Consequences

- The layer map grants the library to one narrow layer. Until that adapter
  exists nobody may import it; a canary test holds this.
- `go.mod` carries a pseudo-version. Updating it is a change to a protected
  file and is reviewed line by line. `make vuln` covers what the program
  calls.
- The program grows by the size of the engine and its dependencies.
- The build stays pure Go, without cgo.
- No geo databases are loaded: a network extension on a phone gets about
  50 MB of memory.
- The adapter is tested in CI with the real library: a local SOCKS listener
  and a direct exit to a local test server.
- Logging is set by the adapter. Sections of a profile that configure logs,
  statistics or a control interface are dropped.
