# 0002. Layer the code as ports and adapters

Status: accepted

## Context and Problem Statement

Much of the code is written by coding agents and reviewed by a person. An
agent left to choose the structure chooses a different one every time, and
the reviewer has to read every line to learn what a change means. The
structure has to leave one place for each kind of code and one way to add a
feature, and it has to be checkable by a tool.

## Considered Options

- A flat package, split when it hurts.
- Layers by technical kind: handlers, services, repositories.
- Ports and adapters with a thin application layer split into commands and
  queries, and a domain that does no input or output.

## Decision Outcome

Ports and adapters, as described in
[Go with the Domain](https://threedots.tech/go-with-the-domain/).

A flat package gives a tool nothing to check. Layers by technical kind say
where a file goes but not which way the dependencies point, so business rules
end up depending on the database. Ports and adapters fix the direction: outer
layers know inner ones, and an inner layer that needs something from outside
declares an interface.

The layout is the same in every project: `internal/domain`,
`internal/app/command`, `internal/app/query`, `internal/ports`,
`internal/adapters`, and the assembly in `cmd/`.

On top of the book:

- The domain and the application get no network, no disk, no clock and no
  randomness. Time and random values arrive as arguments.
- A foreign format is opaque to the domain. Only an adapter parses it.
- One use case lives in one file.

### Consequences

- The list of changed files tells the reviewer what changed in meaning: a
  change inside adapters cannot alter a business rule.
- The domain is tested without fakes and gives the same result on every run.
- There is more code than a flat package would need: a small scenario still
  passes through four directories. For a program that only reads and writes
  records this is not worth it.
- The rules are enforced by `make arch` and `make lint`, so they do not have
  to be repeated in instructions for agents.
