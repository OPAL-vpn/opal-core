# 0004. Publish status over a read-only socket

Status: accepted

## Context and Problem Statement

`opal status`, and later other interfaces, need to know what the background
process is doing: whether it is connected, to which profile, on which local
addresses, and how it reaches the API. The process is owned by the service
manager ([0003](0003-keep-the-connection-alive-with-the-service-manager.md)).

## Considered Options

- A socket that only publishes state. Commands go through the service
  manager.
- A socket with a command protocol: connect, disconnect, switch.
- A state file rewritten on every change.

## Decision Outcome

A socket that only publishes. `opal run` creates a Unix socket in the user's
runtime directory, open to its owner only. A client that connects receives
one line of JSON with the whole state and then one line per change. The
server never reads from the connection.

```
{"v":1,"state":"up","profile":"…","socks":"127.0.0.1:1080","http":"127.0.0.1:8080","api":"direct"}
{"v":1,"event":"probe","profile":"…","median_ms":84,"loss":0}
```

A command protocol would be a second way to control the process next to the
service manager, with its own rules for who may ask and what happens when two
ask at once. A state file cannot tell a live process from one that crashed a
minute ago, and it carries no events.

### Consequences

- No socket, or no answer, means "disconnected". There is no stale state to
  misread.
- A client that reads too slowly is dropped. It connects again and gets fresh
  state. The server never waits for a client.
- Every line carries the version of the format, `v`.
- Tokens and the data of a profile never appear in the stream. A property
  test holds this.
