# 0005. Let probes choose the profile

Status: accepted

## Context and Problem Statement

A subscription is a list of profiles. Some profiles hold several paths and a
balancer inside the engine that picks one of them. Probes measure profiles
end to end and rank them. How far does their authority go?

## Considered Options

- Probes choose the profile. The path inside a profile is chosen by the
  engine.
- Probes choose the path inside the profile as well.

## Decision Outcome

Probes choose the profile.

Choosing the path too means replacing the balancer of the engine and owning
everything it does: when to switch, how not to flap, what happens to open
connections. That is a project of its own. It is postponed, and the probe
interface does not close the door to it.

### Consequences

- A probe is always end to end: an HTTP request through the local address of
  the engine, with the status code checked. A TCP ping does not count.
- A passed probe says "this profile works". It does not say which path
  carried the request.
- The background process never moves to another profile on its own. It does
  apply a new version of the same profile, after probing it.
- To probe a profile that is not connected, the engine adapter starts a
  temporary instance on a free loopback port.
