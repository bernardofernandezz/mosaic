# Testing

The rules are in [AGENTS.md](../../AGENTS.md#testing) and the commands in
[Development](../operations/00_development.md). This page says what each layer protects, and what makes a test unreliable
here.

## Layers

| Kind | Where | Protects |
| --- | --- | --- |
| Table tests on invented process tables | `internal/agent` | Discovery, PID reuse, orphans, nested agents, CPU accounting. No operating system needed |
| Tests against child processes that the test starts | `internal/platform` | That the numbers are real, on each system |
| Tests on temporary databases | `internal/storage` | Retention, size limit, damage, newer schema, crash |
| End to end with stand-in agents | `internal/cli` | Every command, the life and death of the daemon, exit codes, the JSON contract |
| Install scripts against a local server | `scripts` | What they refuse, and that a program is replaced whole or not at all |
| Tests of the documents | `docs`, and next to the code they describe | Links, complete indexes, and that every command, capability and default is documented |

Test a rule in the lowest layer that can fail. No real system reuses a PID on request. On an invented table it takes
one line.

## Stand-ins

The end-to-end tests start their own test program again, as `mosaic` or as an agent. `MOSAIC_TEST_ROLE` tells it what
it is. A stand-in agent is a copy of that program under the name of the agent, because discovery looks at names.

So these tests prove what MOSAIC does with a program that is called `codex`. They prove nothing about Codex. What was
never tried with the real programs is in [Platforms](../user/platforms.md#known-limitations).

## Traps

- **Other agents are running.** One of them probably started the tests. Find an agent by the PID that the test
  started, never by its kind or by the number of agents.
- **A deep temporary directory breaks every test with a socket.** On Linux the path of a socket is limited to 107 bytes,
  and Go adds the name of the test to `TMPDIR`. Leave `TMPDIR` alone, or make it short.
- **A fixed sleep is too short on a busy machine.** Wait for the condition, with a deadline. A test that fails now and
  then is a bug to find, not a test to repeat.
- **A test that writes a program and starts it keeps forks out while it writes,** with `syscall.ForkLock` as in
  `startAgents`. Otherwise a parallel test can hold the file open, and Linux answers "text file busy".
- **A temporary directory is not private.** `t.TempDir()` is readable for others, and MOSAIC refuses it as a state
  directory. `newHome` and `privateDir` take care of that.
- **A daemon in the background cannot fail a test.** A race or a panic ends only the daemon. `newHome` therefore
  searches its log at the end. A test that starts a daemon in another way has to look for itself.
- **A test that is killed leaves its daemon behind,** because systemd started it and not the test. The daemon ends when
  its state directory is deleted. Delete that directory, and never look for the process by name.

## Platforms

Almost all tests run on both systems, and a file that ends in `_linux_test.go` or `_windows_test.go` has what only one
of them can do. `make test-windows` builds the test programs for Windows on WSL2 and runs them natively on the host,
without the race detector, because that needs a C compiler for Windows.

What a machine cannot do is reported by its capabilities, and the tests compare those with reality on the machine they
run on. **Not covered** is a machine that lacks something: no test takes away cgroup v2, PSI or systemd. The same is
true for a database that another program has locked.

## Failure cases

Each of these has a test, in the layer that can provoke it:

| Failure | Layer |
| --- | --- |
| A PID is reused, a parent dies, a launcher ends first, a process becomes a zombie, the clock is set back | `internal/agent` |
| A process ends, or refuses to be read, while it is measured | `internal/agent`, `internal/platform` |
| The database is damaged, newer, or was not closed | `internal/storage` |
| The database cannot be written for a while | `internal/daemon` |
| A client stays silent while the daemon stops, or the state directory disappears | `internal/daemon` |
| A socket is left by a crash, a directory is open to others, a pipe belongs to somebody else | `internal/ipc` |
| The daemon is killed, or started by many shells at once | `internal/cli` |
| An agent ends while the daemon is down | `internal/cli` |
