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
