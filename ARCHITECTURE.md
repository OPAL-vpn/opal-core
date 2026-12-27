# Architecture

This is a map, not a manual: where things live, which way the dependencies
point, and which tool enforces each rule. The reasons are in
[docs/decisions/](docs/decisions/).

The structure follows ports and adapters as described in
[Go with the Domain](https://threedots.tech/go-with-the-domain/): clean
architecture, DDD Lite and CQRS.

## Layers

Code meets the outside world in two directions: the world acts on the program,
and the program acts on the world. The first is a port, the second is an
adapter. Between them is the logic, split into the application and the domain.

| Layer | Directory | What it is |
|---|---|---|
| Domain | `internal/domain/` | The business rules: types that are always valid, with behaviour. Knows nothing about the other layers. |
| Application | `internal/app/` | Thin use cases. A command (`app/command/`) changes state and returns only an error. A query (`app/query/`) reads and changes nothing. One use case, one file. |
| Ports | `internal/ports/` | The ways into the program: a command line, an HTTP handler, a socket. A port parses input, calls one use case and shows the result. All user-facing text lives here. |
| Adapters | `internal/adapters/` | The ways out: files, the network, other programs. An adapter implements an interface declared by the use case that needs it. |
| Assembly | `cmd/<program>/main.go` | The only place that knows every layer. It creates adapters and hands them to the use cases. No logic. |

An interface is declared next to the code that uses it, not next to the code
that implements it.

## Packages

Only the `version` scenario exists today, and the domain is being written ahead
of the scenarios. This is where the rest will live; every other package appears
together with the first scenario that needs it.

```
cmd/opal/main.go          the assembly, the only place where things are wired
internal/domain/
    fault/                errors known by a stable name
    secret/               a value that never prints
    session/              a sign-in in progress, a session
    subscription/         a subscription and its profiles
    connection/           a connection and the local proxy it listens on
    probe/                a step, a pipeline, a result
internal/app/command/     commands: change state, return only an error
internal/app/query/       queries: read and change nothing
internal/ports/
    cli/                  parsing of commands, output
    run/                  the body of the background process
    statussock/           the status stream, for other programs to read
internal/adapters/
    opalapi/              the HTTPS client of the Opal API
    xray/                 the engine; the only package that imports xray-core
    store/                files on disk
    service/              the service manager: systemd, later launchd
    statusclient/         a reader of the status stream
```

A secret — a token, the data of a profile — is kept in a type that prints and
serialises as a placeholder. Only an explicit method, `Reveal`, returns the
real value, and only adapters call it.

A command reports its outcome as an error with a stable code. See
[0012](docs/decisions/0012-report-the-outcome-of-a-command-as-a-code.md).

## The engine port

The application declares what it needs from a proxy engine and knows nothing
else about it:

```go
type Engine interface {
	Start(ctx context.Context, p subscription.Profile, in connection.Proxy) (Running, error)
}

type Running interface {
	Endpoint() connection.Proxy // the local addresses actually in use
	Done() <-chan error         // closed when the engine has stopped
	Stop(ctx context.Context) error
}
```

A profile is opaque to the domain: a name, a format label and bytes. Only the
engine adapter reads them. The interface does not say whether the engine runs
inside the process or as a separate program. See
[0007](docs/decisions/0007-hide-the-engine-behind-a-port.md) and
[0008](docs/decisions/0008-embed-xray-core-in-one-adapter.md).

## Who may import whom

Outer layers know the inner ones, never the reverse. When an inner layer needs
something from outside, it declares an interface.

| Layer | May import | May not import |
|---|---|---|
| Domain | other domain packages | everything else in the project |
| Command, query | the domain | each other, ports, adapters |
| Ports | the application, the domain | adapters |
| Adapters | commands, queries, the domain | ports |
| Assembly, acceptance tests | everything | — |
| Canary tests | nothing: they run the tools, not the code | everything in the project |

The machine-readable form of this table is `.go-arch-lint.yml`.

## What is forbidden, and what checks it

| Rule | Check |
|---|---|
| A layer imports only what the table allows | `make arch` (go-arch-lint) |
| Every Go file belongs to a layer | `make arch` |
| A library is used only by the layer it was granted to | `make arch` (`vendors`, `canUse`) |
| The domain and the application, tests included, do not import the standard packages for the network, the disk, processes, logging and randomness listed in `.golangci.yml` | `make lint` (depguard) |
| Only adapters, the assembly and tests call the clock functions listed in `.golangci.yml` | `make lint` (forbidigo) |
| Only adapters and tests call `Reveal` on a secret | `make lint` (forbidigo) |
| The property testing library is imported by tests of the domain only | `make lint` (depguard), `make arch` |
| Only the assembly uses the standard streams and `os.Exit`; nobody uses the global loggers | `make lint` (forbidigo) |
| A port does not start programs and does not import `net/http` | `make lint` (depguard) |
| The proxy engine is imported by one adapter; until that adapter exists, by nobody | `make arch` (`vendors`, `canUse`) |
| A program under `cmd/` is a single `main.go` with nothing but constants and `func main`; it imports the project's `internal/` packages and `context`, `os`, `os/signal`, `syscall` | `make test` (`tools/gatetest`) |
| No test is skipped | `make lint` (forbidigo) |
| Every Go file is read by a lint run: no platform outside `PLATFORMS`, no other build tag, no cgo | `make test` (`tools/gatetest`) |
| The rules above hold on every target platform and under every build tag in use | `make lint` runs once per platform and once with the `gates` tag |
| A linter is silenced only by name and with a reason | `make lint` (nolintlint) |
| The layer rules are never silenced in the domain and the application | `make test` (`tools/gatetest`) |
| Each check reads one config file, named in the Makefile | `make test`, `make gates` (`tools/gatetest`) |
| Functions stay short and flat | `make lint` (funlen, cyclop) |
| No secret the scanner knows; no IP address, URL host, e-mail host, UUID or proxy link outside the allowlist; no host name outside it in documents, configs and scripts | `make leaks` (gitleaks, `.gitleaks.toml`) |
| No known vulnerabilities in what the program calls | `make vuln` (govulncheck) |
| No data races | `make test` (race detector) |
| The program builds for every target | `make build` |
| The checks above still catch what they are meant to | `make gates` (`tools/gatetest`) |
| CI uses pinned actions and a read-only token | `make test` (`tools/gatetest`) |
| The files that define the checks change only with the owner's review | `.github/CODEOWNERS` and the repository settings |

## What the checks do not see

A tool checks what it was told to. These are left to the reviewer:

- **The import rules are a deny list.** A standard package that reaches
  outside the program and is not listed in `.golangci.yml` passes. So does a
  function that touches the clock or the disk from an allowed package.
- **`Reveal` is recognised by the type it is called on.** Code that embeds a
  secret into another type, or puts it into an interface of its own, and calls
  the method through that passes.
- **Host names are recognised by shape.** In Go code only a string that is a
  host name and nothing else is caught; a host inside a longer string or a
  comment is not. Elsewhere only the listed file types are read, and only the
  listed top-level domains count. A URL or an e-mail address is caught
  anywhere.
- **Adapters and ports may use the network, and so may their tests.** That is
  their job. `make lint` cannot tell a request the program needs from one it
  does not; read what leaves the program.
- **The body of `func main`.** Its imports are limited, not its actions: `os`
  and `syscall` can do a lot. It is short; read it line by line.
- **A removed or weakened test.** The change report counts removed ones. A
  test that returns early, or skips through a wrapper of its own, looks like
  any other; what a test still promises is for the reviewer to read.
- **Names are not content.** A file name, a branch name or a tag message is
  not scanned.
- **A silenced linter outside the domain and the application** is allowed
  with a reason. The change report counts them; the reviewer reads them.
- **Behaviour.** Whether the business rule is right is not something a
  linter knows.

## One scenario, end to end

`version` is the smallest scenario, and the model for the next one:

1. `internal/ports/cli` parses the arguments and calls the query.
2. `internal/app/query` holds the query and the interface it needs,
   `BuildInfoReader`.
3. `internal/adapters/buildinfo` implements that interface.
4. `main.go` under `cmd/` creates the adapter and gives it to the query.
5. `test/acceptance` runs the program through the port with a fake adapter.

## Tests

| Kind | Where | What it pins down |
|---|---|---|
| Acceptance | `test/acceptance/` | A scenario, driven through a port, with fake adapters |
| Unit | next to the code | The behaviour of one package through its exported surface |
| Canary | `tools/gatetest/` | That each check catches a planted violation |

Some unit tests of the domain state a property, and
[rapid](https://pkg.go.dev/pgregory.net/rapid) looks for a counterexample. The
inputs are new on every run, so such a test can fail on a change that has
nothing to do with it. The failure is still a real defect: the output says how
to repeat it, and the example becomes an ordinary test.

A test pins behaviour, not implementation: it goes through the entrance of a
layer, not into its insides.
