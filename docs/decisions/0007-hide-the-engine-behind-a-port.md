# 0007. Hide the engine behind a port

Status: accepted

## Context and Problem Statement

The core signs in, fetches the subscription, probes profiles and connects.
The connecting itself is done by a proxy engine, and the engine is the part
most likely to change: its version, its configuration format, even the way it
is run. If the domain understood the format of a profile, every such change
would pass through every layer.

## Considered Options

- The domain parses a profile into its own model of listeners, routes and
  servers.
- The domain keeps a profile as opaque data with a format label. One adapter
  behind an interface is the only code that reads it.

## Decision Outcome

Opaque data behind a port. A profile in the domain is a name, a format label
and bytes. The application declares what it needs:

```go
type Engine interface {
	Start(ctx context.Context, p subscription.Profile, in connection.Proxy) (Running, error)
}

type Running interface {
	Endpoint() connection.Proxy
	Done() <-chan error
	Stop(ctx context.Context) error
}
```

The interface does not say whether the engine is a library inside the process
or a separate program.

A model of the profile in the domain would mirror the format of the engine. A
mirror is always one step behind, and no business rule needs it. The rules
are about other things: connect only to a profile from your own subscription,
never to an expired one, listen on loopback unless told otherwise.

### Consequences

- "The same profile" is decided by name. "The same content" is decided by a
  hash of the data.
- The data of a profile is a secret. Printed or serialised it gives a
  placeholder; only an adapter can read the real value.
- The engine adapter enforces what only it can see: it sets the local
  addresses from the domain's proxy and refuses a profile that would listen
  on the network anywhere else.
- Acceptance tests run with a fake engine.
- The core cannot show or judge what is inside a profile beyond its name.
