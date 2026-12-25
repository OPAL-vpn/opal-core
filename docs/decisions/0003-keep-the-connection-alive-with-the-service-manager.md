# 0003. Keep the connection alive with the service manager

Status: accepted

## Context and Problem Statement

`opal up` has to switch the proxy on and give the terminal back. After that
the connection must live on its own: survive a closed terminal, come back
after a crash, and start at login if the user asks for it. Something has to
own the long-running process.

## Considered Options

- The service manager of the system. `opal up` asks it to start `opal run`
  and returns.
- A daemon of our own with a control socket.
- Detach from the terminal and keep a pid file.

## Decision Outcome

The service manager: the user manager of systemd on Linux, launchd on macOS.

Restart after a crash, a journal and start at login already exist there. A
daemon of our own needs a command protocol and rules for two clients talking
to it at once, which is more code for the same result. Detaching from the
terminal is the simplest, but nobody restarts the process when it dies.

### Consequences

- `opal run` is an ordinary foreground program. The service manager runs it;
  a person runs it by hand to debug.
- Where there is no user service manager — a container, a system with another
  init — `opal up` refuses, explains why and points at `opal run`.
- The connection lives as long as the user's login session. Start at login is
  a separate step, `opal enable`. The tool does not switch on lingering for
  the user; it says how to.
- Each service manager is one adapter. The domain does not change. In a
  mobile application the application itself owns the process, and this record
  does not apply.
- A real service manager is not part of CI. This adapter is accepted by hand,
  against a written list of scenarios.
