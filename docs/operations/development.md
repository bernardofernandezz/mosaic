# Development

You need [Go](https://go.dev/dl/) 1.26 or newer and Git. No Node, no root, and a C compiler only for the race
detector.

```sh
git clone https://github.com/bernardofernandezz/mosaic
cd mosaic
go build ./cmd/mosaic
go test ./...
```

`make` lists the tasks. It needs Linux or WSL2. On Windows, use the `go` commands directly.

| Task | Command |
| --- | --- |
| Everything that CI runs | `make check`, or `make -j check` to run it side by side |
| Tests with the race detector | `make test` |
| One test | `go test -run TestOrphans ./internal/agent` |
| Format and sort imports | `make fmt` |
| Conventions and package boundaries, for both systems | `make lint` |
| Known vulnerabilities | `make vulnerabilities` |
| Windows tests from WSL2, run natively on the host | `make test-windows` |

The first `make lint` compiles the linter, which takes a few minutes. CI uses the same tasks with the same pinned
versions.

## Try a build

Give it a state directory of its own, so that it never touches your recorded data:

```sh
export MOSAIC_HOME=$(mktemp -d)
go run ./cmd/mosaic daemon run       # in the foreground, with the log on the terminal
```

Use the other commands in a second terminal with the same `MOSAIC_HOME`. On Linux you can also ask the daemon
directly:

```sh
curl --unix-socket "$MOSAIC_HOME/daemon.sock" http://mosaic/v1/status
```

If you work with a coding agent, that agent is in the results. That is correct.

## Tests

| Kind | Where | Protects |
| --- | --- | --- |
| Table tests on invented process tables | `internal/agent` | Discovery, PID reuse, orphans, nested agents, CPU accounting. No operating system needed |
| Tests against child processes that the test starts | `internal/platform` | That the numbers are real, on each system |
| Tests on temporary databases | `internal/storage` | Retention, size limit, damage, newer schema, crash |
| End to end with stand-in agents | `internal/cli` | Every command, the life and death of the daemon, exit codes, the JSON contract |
| Tests of the documents | `docs`, and next to the code they describe | Links, and that every command, capability and default is documented |

The end-to-end tests start their own test program again, as `mosaic` or as an agent. `MOSAIC_TEST_ROLE` tells it what
it is. The rules for tests are in [CLAUDE.md](../../CLAUDE.md#8-testing-requirements).

## Recipes

**Add an integration.** If a list of program names is enough, add one entry to `BuiltIn` in
`internal/agent/integration.go` and a line to its test. Verify the name on a running agent, on both systems if you
can, and link the provider's documentation in [Agent providers](../internals/providers.md). A branch on the
provider's name does not belong anywhere else.

**Add a command.** Give it a file in `internal/cli`, add it to `root` in `cli.go`, and list it in
[Commands](../user/cli.md). A test fails until it is listed.

**Add a capability.** Add it to `capability_linux.go` and `capability_windows.go` in `internal/platform`, with a probe
and a sentence that says what the operation does. Then list it in [Platforms](../user/platforms.md#capabilities).

**Change the database.** Add a migration at the end of the list in `internal/storage/schema.go`. An old one is never
edited.
