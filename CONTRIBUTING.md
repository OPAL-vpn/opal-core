# Contributing

Thank you for considering a change. Fork the repository, make the change on a
branch and open a pull request. Nothing is committed to the main branch
directly.

## Before you open a pull request

```sh
make check
```

It runs everything CI runs, and one thing more: locally it refuses commits
that are not on a remote yet and were made with an address other than a GitHub
noreply address (`…@users.noreply.github.com`). A commit publishes its
author's address for good, so the check exists to stop that from happening by
accident. Set the address with `git config user.email` before you commit; to
fix commits already made, rewrite them with
`git rebase --exec 'git commit --amend --no-edit --reset-author'`.
CI does not check addresses.

A pull request is ready when the output of `make check` is green.

## The shape of a change

- **One pull request is one scenario through all layers.** A scenario is
  something a user can do: its acceptance test, the domain rule, the use case,
  the port and the adapters come together.
- **No code without a caller.** A type or a function nobody uses yet is not
  accepted "for later".
- **A large feature is a stack of pull requests,** each readable on its own.
  CI warns about a large diff; it does not forbid it.
- **Deleting is as welcome as adding.**
- **New behaviour is a new adapter or a new program,** not a new flag.
- **An abstraction appears with its second user,** not in advance.

## Order of work

1. The acceptance test in `test/acceptance/` says what is promised. It is the
   first commit, it fails, and the owner sees it before the implementation. The
   scenarios are set by the owner; a contributor implements them.
2. The domain: the rule itself, with types that cannot hold an invalid state.
3. The application: one command or query in one file.
4. The port and the adapters.
5. The assembly in `cmd/`.

[ARCHITECTURE.md](ARCHITECTURE.md) shows where each of these lives.

## Protected paths

The files listed in [.github/CODEOWNERS](.github/CODEOWNERS) define what gets
checked: CI, linter and leak rules, the Makefile, dependencies, scripts, the
canary tests, the acceptance tests, and the documents coding agents take their
instructions from. A change to any of them needs the
owner's review. If a check stands in your way, change the code or open a
discussion; do not relax the check in the same pull request.

A new dependency is the owner's decision: propose it before using it.

Silencing a linter needs its name and a reason on the same line:

```go
//nolint:gosec // the path comes from our own config, not from the user
```

## What must never appear

Real addresses, host names, identifiers, keys or tokens — in code, tests,
documents or commit messages. Use the ranges and names reserved for examples:
`192.0.2.0/24`, `example.com`, `00000000-0000-0000-0000-000000000001`.
`make leaks` checks this as an allowlist, and nothing inside a change can
switch it off: an inline "allow" comment is ignored and an ignore file is
refused. A host that is truly harmless goes into the allowlist in
`.gitleaks.toml`, which is a protected file.

Of Opal itself only `api.opal.stream` and the paths of its API may appear.
Nothing else about how the service is built belongs in this repository.

Test data is always invented.

## Tests

A test is never skipped: a skipped test looks like a passed one. A flaky test
is a broken test; fix it or delete it. The change report counts the tests a
pull request removes.

## Versions

The version is the git tag and nothing else: the Go toolchain writes it into
the binary. There is no constant to update.

From version 2 on, Go requires the major version in the module path
(`…/v2`). Without it the toolchain ignores the tag.

## Commits

[Conventional Commits](https://www.conventionalcommits.org/): `feat:`, `fix:`,
`docs:`, `build:`, `ci:`, `refactor:`, `test:`, `chore:`. No lines crediting a
tool or an agent.

## How a change is reviewed

The layer says what to look at:

| Changed | The reviewer asks |
|---|---|
| Domain | Is the business rule described correctly? |
| Application | Are the steps in the right order? |
| Adapters | What leaves the program, and what is written to disk? |
| Ports | Is it convenient and clear? |
| CI, linters, dependencies | Read line by line, always |

Reading order: scenarios and tests first (what is promised), then the domain,
then the rest.
