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

The machine-readable form of this table is `.go-arch-lint.yml`.

## What is forbidden, and what checks it

| Rule | Check |
|---|---|
| A layer imports only what the table allows | `make arch` (go-arch-lint) |
| Every Go file belongs to a layer | `make arch` |
| A library is used only by the layer it was granted to | `make arch` (`vendors`, `canUse`) |
| The domain and the application do not import the standard packages for the network, the disk, processes, logging and randomness listed in `.golangci.yml` | `make lint` (depguard) |
| Only adapters, the assembly and tests call the clock functions listed in `.golangci.yml` | `make lint` (forbidigo) |
| Only the assembly uses the standard streams, the global loggers and `os.Exit` | `make lint` (forbidigo) |
| A port does not start programs | `make lint` (depguard) |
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
- **Host names are recognised by shape.** In Go code only a string that is a
  host name and nothing else is caught; a host inside a longer string or a
  comment is not. Elsewhere only the listed file types are read, and only the
  listed top-level domains count. A URL or an e-mail address is caught
  anywhere.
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

A test pins behaviour, not implementation: it goes through the entrance of a
layer, not into its insides.
