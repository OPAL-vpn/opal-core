# 0011. Take the version from the git tag

Status: accepted

## Context and Problem Statement

A bug report starts with "which version is this?". The program has to answer
truthfully however it was built: from a checkout, or with
`go install <module>@<version>`. An answer that depends on someone remembering
a step is wrong sooner or later.

## Considered Options

- A constant in the code.
- A value passed by the build with `-ldflags -X`.
- What the Go toolchain records in the binary by itself.

## Decision Outcome

What the toolchain records. It takes the version from the git tag.

A constant repeats the tag by hand and disagrees with it as soon as one of
the two is forgotten. A flag exists only in our own build: `go install` does
not pass it, and such a program would call itself `dev`.

### Consequences

- A release is a tag. Nothing in the code changes for it.
- A build between tags shows a pseudo-version, and a build with uncommitted
  changes ends in `+dirty`.
- `go run` records no version; the program prints `dev`.
- From version 2 on, the module path has to end in the major version, or the
  toolchain ignores the tag.
- `go install` from the module proxy records no commit, so the commit is shown
  as `unknown`. The version is enough to find it.
