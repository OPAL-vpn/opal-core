# 0009. Store tokens in a private file

Status: accepted

## Context and Problem Statement

After sign-in the core holds an access token and a refresh token. The refresh
token is exchanged for a new pair, after which the old one is dead. The
server treats a second use of an exchanged refresh token as theft and revokes
the whole chain. The pair has to be kept somewhere between runs, and both the
foreground commands and the background process have to reach it.

## Considered Options

- A file readable only by its owner, in the user's state directory.
- The secret store of the system: Secret Service, Keychain.

## Decision Outcome

A file with mode 0600 now. The secret store comes later, as another adapter
behind the same repository interface.

A background process cannot always reach the secret store: there may be no
desktop session to unlock it. A headless gateway has none at all.

### Consequences

- The pair is updated under a file lock and written atomically. After a
  failure at any moment the disk holds either the old pair whole or the new
  pair whole, and the new pair is on disk before anyone uses it. A property
  test holds this.
- Two processes never refresh at the same time.
- If the answer to a refresh is lost on the way, the session is lost and the
  user signs in again. The client cannot close this window.
- The cached subscription holds credentials too and gets the same mode. The
  code from the e-mail and passwords are never stored.
- Whoever can read the user's files can read the tokens.
- Settings live in `~/.config/opal`, state and tokens in
  `~/.local/state/opal`.
