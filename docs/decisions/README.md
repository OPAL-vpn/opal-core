# Decisions

One file per decision that shaped the project: what the problem was, which
options were on the table, what was chosen and what follows from it. A new
contributor, human or not, reads these to learn why the code is the way it is
before proposing to change it.

The format is [MADR](https://adr.github.io/madr/).

## Rules

- A record is written when the decision is made and is merged with the change
  that carries it out.
- An accepted record is not rewritten. A new record replaces it and the old
  one gets `Status: superseded by NNNN`.
- Files are named `NNNN-short-title.md` and numbered without gaps.

## Template

```markdown
# NNNN. Title in the imperative

Status: accepted

## Context and Problem Statement

## Considered Options

## Decision Outcome

### Consequences
```

## Records

- [0001. Record architecture decisions](0001-record-architecture-decisions.md)
- [0002. Layer the code as ports and adapters](0002-layer-the-code-as-ports-and-adapters.md)
- [0003. Keep the connection alive with the service manager](0003-keep-the-connection-alive-with-the-service-manager.md)
- [0004. Publish status over a read-only socket](0004-publish-status-over-a-read-only-socket.md)
- [0005. Let probes choose the profile](0005-let-probes-choose-the-profile.md)
- [0006. Describe probe pipelines in Go](0006-describe-probe-pipelines-in-go.md)
- [0007. Hide the engine behind a port](0007-hide-the-engine-behind-a-port.md)
- [0008. Embed xray-core in one adapter](0008-embed-xray-core-in-one-adapter.md)
- [0009. Store tokens in a private file](0009-store-tokens-in-a-private-file.md)
- [0010. Speak English and keep text in ports](0010-speak-english-and-keep-text-in-ports.md)
- [0011. Take the version from the git tag](0011-take-the-version-from-the-git-tag.md)
- [0012. Report the outcome of a command as a code](0012-report-the-outcome-of-a-command-as-a-code.md)

Records 0003–0010 were accepted with the design, before the code. The stages
in the [README](../../README.md) carry them out one by one.
