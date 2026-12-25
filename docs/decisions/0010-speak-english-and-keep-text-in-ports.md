# 0010. Speak English and keep text in ports

Status: accepted

## Context and Problem Statement

The tool prints messages, errors, help and a log. Later interfaces — a
terminal interface, a mobile application — will talk to people in other
languages. Where does the text live, and in which language is it?

## Considered Options

- Text is written where the error arises: the domain returns finished
  sentences.
- The domain and the application return typed errors with stable codes. A
  port turns a code into text.
- A translation catalogue inside the core.

## Decision Outcome

Typed errors with stable codes in the core, text in ports. The command-line
tool speaks English: messages, errors, help and the log. Profile names are
shown as they are.

A sentence written in the domain fixes both the wording and the language for
every interface. A catalogue in the core makes the core responsible for
languages it never speaks itself.

### Consequences

- Another port can speak another language without a change in the core.
- Tests of the domain and the application compare codes. The exact wording is
  pinned once, by acceptance tests that go through the port.
- A code is part of the contract: renaming one is a breaking change.
- The linters already keep printing out of the core: only ports write to the
  writers they were given, and only the assembly owns the standard streams.
