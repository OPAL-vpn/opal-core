# 0001. Record architecture decisions

Status: accepted

## Context and Problem Statement

Code shows what was decided, not why, and not what was rejected. Someone who
meets a constraint without its reason either works around it or removes it. A
coding agent does this faster than a person and with more confidence.

## Considered Options

- Keep the reasons in pull request descriptions and chat.
- Keep one design document and update it as the project changes.
- Keep one short record per decision in the repository.

## Decision Outcome

One short record per decision, in `docs/decisions/`, in the MADR format.

Pull request descriptions are hard to find later and are not read by someone
who starts from the code. A single design document turns into a description
of the current state and loses the rejected options, which are the most
useful part.

### Consequences

- A change that goes against a record needs a new record that replaces it.
  That makes reversing a decision a visible act.
- Records are never edited after acceptance, so a link to one stays true.
- The format is checked: `tools/gatetest` fails on a misnamed, misnumbered or
  incomplete record.
