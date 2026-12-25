# 0006. Describe probe pipelines in Go

Status: accepted

## Context and Problem Statement

A probe pipeline is a list of steps: make a request, repeat it, drop the
candidates that lose too much, keep the fastest. Different programs want
different pipelines. Where is a pipeline written down?

## Considered Options

- Go values: a pipeline is a list of steps in code.
- A YAML file read at start.

## Decision Outcome

Go values.

```go
var Default = probe.Pipeline{
	probe.HTTP("https://example.com/generate_204", probe.Expect(204), probe.Timeout(3*time.Second)),
	probe.Repeat(3, probe.MaxLoss(0.34)),
	probe.Keep(1, probe.ByMedian),
}
```

A file can be changed without a rebuild, but it is a small language of our
own: a parser, validation, error messages and documentation, and still no way
to express a step nobody foresaw. A Go value is checked by the compiler.

### Consequences

- Changing a pipeline means rebuilding the program.
- Pipelines have names; `opal probe <name>` runs one.
- Logic that does not fit becomes a separate small program in `cmd/` built
  from the same steps: a workshop, not a multitool.
- A step is a small type in the domain. It does not touch the network; it
  receives "make a request through this profile" as a port. So a pipeline is
  tested without a network.
