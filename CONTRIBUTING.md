# Contributing

Read [PROJECT.md](PROJECT.md) for the scope and [ARCHITECTURE.md](ARCHITECTURE.md) for the design. If you work
with a coding agent, it has to follow [CLAUDE.md](CLAUDE.md), and so do you.

## Setup

You need Go 1.26 or newer and Git. No C compiler, no Node, no root.

```sh
go build ./cmd/mosaic
go test ./...
```

`make` is a shortcut on Linux. On Windows use the `go` commands directly. The first `make lint` compiles the
linter, which takes a few minutes.

| Task | Command |
| --- | --- |
| Everything CI checks | `make check` |
| Tests with the race detector (needs a C compiler) | `go test -race ./...` |
| Static analysis for both systems | `make lint` |
| Known vulnerabilities | `make vulnerabilities` |
| Windows tests from WSL2, run natively on the host | `make test-windows` |

To try a build without touching your own data, set `MOSAIC_HOME` to an empty directory.

## Tests

A test must be able to fail for a reason a user would care about.

- Rules about processes are tested on invented process tables in `internal/agent`. That is where PID reuse,
  orphans and nesting belong.
- Platform code is tested against child processes the test itself starts.
- A test never signals, suspends or ends a process it did not start, and never looks for one by name.
- Everything is written to `t.TempDir()`.
- No fixed sleeps. Wait for a condition, with a deadline.
- A flaky test is a bug. It is not repeated until it passes.
- A bug fix starts with the test that fails without it.

Both systems matter equally. If you could test only one of them, say so in the pull request.

## Changes

- One topic per pull request. Say what changes for the user, and how you checked it.
- [Conventional Commits](https://www.conventionalcommits.org), with the package as scope:
  `fix(agent): keep orphans with their agent`.
- No co-author trailers for AI tools. The person who opens the pull request is responsible for the change.
- Behaviour and documentation change in the same pull request.
- A change to something marked as a contract (package boundaries, capability semantics, `--json`, exit codes,
  the database schema) needs a decision record in [docs/adr](docs/adr).
- A new dependency needs a reason: what it does that the standard library or a few lines cannot.

## Recipes

**Add an integration.** If a list of program names is enough, add one entry to `BuiltIn` in
`internal/agent/integration.go`, a line to its test, and the documentation of the names you used. Verify the real process name on a running
agent, on both systems if you can. Do not add a branch on the provider's name anywhere else.

**Add a capability.** Add it to both files in `internal/platform/capability_*.go`, with a probe and a sentence
that says what the operation does. Then update the table in [ARCHITECTURE.md](ARCHITECTURE.md).

**Change the database.** Add a migration at the end of the list in `internal/storage`. Never edit an old one.

## Releases

1. Move the entries under `Unreleased` in [CHANGELOG.md](CHANGELOG.md) to the new version.
2. Tag the commit: `git tag -a v0.0.2 -m v0.0.2`. The version inside the binary comes from the tag. There is no
   version constant to edit.
3. Push the tag. The release workflow runs the tests, builds both systems, and publishes the programs with
   checksums and the licences of the libraries inside them.

Builds are reproducible: the same commit, Go version and flags give the same bytes.
