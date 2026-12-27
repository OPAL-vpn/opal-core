# 0012. Report the outcome of a command as a code

Status: accepted

## Context and Problem Statement

A command changes state and returns only an error
([0002](0002-layer-the-code-as-ports-and-adapters.md)). Some commands have more
than two outcomes. Connecting can succeed, fail, or find that the connection is
already up. The last one is not a failure for the user, and the port has to
tell it from the others without reading a message.

## Considered Options

- A command may return data next to the error.
- A field in the command's input that the command fills in.
- An error with a stable code.

## Decision Outcome

An error with a stable code, such as `already-connected`. The port recognises
the code, prints an ordinary message and exits with status 0.

Returning data would let commands grow into queries, one convenient field at a
time. A field that the command fills in is the same thing, only hidden.

### Consequences

- A code is part of the contract: a script or a graphical client may rely on
  it. Its text does not change once released.
- Not every error is a failure. Which codes mean "nothing to do" is decided by
  the port, in one place.
- If the user needs data after a command, the port asks a query.
