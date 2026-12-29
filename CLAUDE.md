# CLAUDE.md

The operating instructions of this repository, for every coding agent and every person. Read all of it before
your first change. When it disagrees with another document, this one wins and the other one has a bug.

**Hard rules** are marked **[hard]**. They have no exceptions without the owner's explicit approval in the
current conversation. Everything else is a default: deviate when you have a reason, and state the reason.

## 1. Product context

MOSAIC is a local runtime that manages what autonomous coding agents consume. It knows processes and it knows
agents, and its value is the link between the two. It is not a memory cleaner, a process monitor or a dashboard.

The current version observes and changes nothing. The [roadmap](docs/roadmap.md#scope) has the scope. Code, output and
documents use the words of the [glossary](docs/internals/glossary.md): *agent, integration, run, session, leftover,
measure, capability*.

## 2. Architectural principles

Correct before fast, explicit before clever, reported before assumed, small before general. When two of them conflict,
the earlier one wins.

1. **Honest numbers.** Every value names its measure. A value that was not measured is `null`, never zero.
   Different measures are never added together.
2. **Observed success.** Report an operation as done after checking that it happened. A request that was sent is
   not a result.
3. **Identity is PID plus start time.** On Linux the boot ID belongs to it too.
4. **Capabilities, not platforms.** Shared code asks what the machine can do. It never asks which system it is.
5. **Declarations, not names.** Core code reads what an integration declares. It never compares provider names.
6. **Management starts at launch.** A running process is never moved into a cgroup or a job.
7. **Quirks stay at the edge.** System details end in `internal/platform` and `internal/ipc`. Provider details end
   in the integration.

The reasons are in [docs/adr](docs/adr). A principle changes through a new decision record, not through code.

## 3. Repository structure

```text
cmd/mosaic         entry point, nothing else
internal/platform  reads the operating system
internal/agent     integrations, discovery, registry, lifecycle, accounting; no I/O
internal/storage   SQLite
internal/ipc       Unix socket and named pipe
internal/config    locations and configuration file
internal/api       wire types and client
internal/daemon    scan loop, API server, start and stop
internal/cli       commands and rendering
benchmarks         method, results, and the program that produces them
scripts            tasks that are too long for the Makefile
docs/user          for people who use MOSAIC
docs/internals     how it works, and what the systems and the providers really do
docs/operations    development and release
docs/adr           decisions
```

- A file holds one topic and is named after it: `retention.go`, `monitor.go`. Every command has its own file.
- The parts that differ between systems are in `_linux.go` and `_windows.go` files of the same topic.
- A test is next to what it tests: `ownership.go`, `ownership_test.go`. What the tests of a package share is in
  `harness_test.go`.
- Create a package when it has code that needs its own boundary. Isolation, scheduling, policies, an SDK and plugins
  arrive with the versions that need them.

## 4. Technology stack

Go 1.26, one module, one binary, `CGO_ENABLED=0`. Direct dependencies, each limited to the package that needs it:

| Module | Only in | Reason |
| --- | --- | --- |
| `modernc.org/sqlite` | `internal/storage` | No cgo, so one machine builds both systems (ADR 0006) |
| `github.com/Microsoft/go-winio` | `internal/ipc`, Windows files | Named pipes with overlapped I/O that reject remote clients |
| `golang.org/x/sys` | `internal/platform`, `internal/ipc`, OS files of `internal/daemon` and `internal/cli` | System calls |
| `github.com/spf13/cobra` | `internal/cli` | Flags after arguments, help, completion |
| `github.com/BurntSushi/toml` | `internal/config` | Comments in a file that people edit, and unknown keys are detected |

TypeScript starts with the OpenCode plugin in v0.1.0: strict mode, no `any`, every external input validated at run
time. Rust needs a profile that shows Go is the problem.

A new dependency needs a sentence in the pull request: what it does that the standard library or a few lines
cannot.

## 5. Platform-specific implementation rules

Linux and Windows are equal. A feature is finished when both have it, or when the missing one reports
`unsupported` with a reason. Per-system code is in `_linux.go` and `_windows.go` files behind the same function
names. No interface is needed, because a binary contains one of them.

**Linux**

- **[hard]** Never write to a cgroup that systemd created. Limits go through systemd.
- `/proc` entries vanish while you read them. That is normal, not an error.
- Read the start time again after a slow read, and discard the result if it changed.
- PSS (`smaps_rollup`) costs about 100 times more than `stat`. Read it for agent processes only.
- `cutime` and `cstime` hold the CPU of finished children. The accounting depends on them.
- `argv[0]` can hold a whole command line, secrets included (`npm exec server --key=…`). Names come from
  `programName`, never from `argv[0]` directly.
- WSL2 is reported as `wsl2`. Its numbers describe a virtual machine.

**Windows**

- **[hard]** Open processes with `PROCESS_QUERY_LIMITED_INFORMATION` only. `PROCESS_VM_READ` on many processes
  triggers anti-cheat software.
- **[hard]** Never assign a process to a job unless MOSAIC created that process. It cannot be undone.
- The parent PID is never updated. A parent counts only if it started no later than the child.
- Desktop apps share names with the CLIs (`claude.exe`). Only console programs are agents.
- No WSL command, no PowerShell and no `wmic` as an implementation.

## 6. Package boundaries

Imports point downwards: `cli` → `daemon` → `api`, `storage`, `config`, `ipc` → `agent` → `platform`. The full
table is in [Architecture](docs/internals/architecture.md#packages), and `depguard` in `.golangci.yml` enforces it.

- `internal/agent` performs no I/O. Its input is a process table and its output is a decision. This is what makes
  PID reuse and orphans testable, so keep it that way.
- `internal/platform` knows nothing about agents.
- `internal/cli` never opens the database. It asks the daemon.

## 7. Coding standards

- Idiomatic Go, formatted by `gofmt`. The simplest code that is correct.
- Errors are returned, wrapped with what was attempted, and lower case. The CLI turns them into two lines: what
  failed, and what to do.
- `context.Context` is the first parameter of anything that waits.
- One goroutine owns the registry. Others read a copy.
- Logs use `log/slog` with keys. **[hard]** Never log a command line, an environment variable or file content.
- An interface needs two implementations in the same binary, or a test that cannot work without it.
- Comments say why. A deliberate shortcut starts with `ponytail:` and names its limit and the way out.
- User-visible text follows [Command line style](docs/internals/cli-style.md).

## 8. Testing requirements

- Rules about processes: table tests on invented process tables in `internal/agent`.
- Platform code: against child processes that the test starts.
- Commands and daemon: end to end, in `internal/cli`, with stand-in agents and a private `MOSAIC_HOME`.
- Wait for conditions with a deadline. No fixed sleeps, no retries for a flaky test.
- A test that writes a program and starts it holds `syscall.ForkLock` while it writes, as `startAgents` does.
  Otherwise a parallel test can keep the file open, and Linux answers "text file busy".
- **[hard]** A test only signals processes it started and only writes to `t.TempDir()`.

```sh
make fmt            # format and sort imports
make -j check       # what CI runs: format, lint, tests with -race, vulnerabilities, both builds
make test-windows   # from WSL2: builds the Windows test programs and runs them natively on the host
```

Windows code that only compiled is not tested. Say so if you could not run it.

## 9. Security requirements

[SECURITY.md](SECURITY.md) is the reference. Short form:

- **[hard]** Observation only is the default. An operation that changes a process needs consent, an audit event, an
  entry in SECURITY.md, and a test that proves it cannot reach a process outside its target.
- **[hard]** Command lines, environment variables, prompts and provider file contents are never stored, logged or
  returned.
- **[hard]** Provider data is measured, never modified or deleted. Unknown data is treated as critical.
- No root, no TCP listener, no outgoing network connection.
- Names, paths and provider events are untrusted. Clean them before printing, and never build a path from them.

## 10. Versioning rules

Semantic Versioning, `v` prefix, starting at v0.0.1. PATCH fixes, MINOR adds, MAJOR breaks. Before v1.0.0 a MINOR
may break the API, the JSON or the configuration, and the changelog says so. The version inside the binary comes
from the Git tag. There is no constant to edit. The steps are in [Release](docs/operations/release.md).

## 11. Documentation rules

| You change | Update in the same commit |
| --- | --- |
| A command, flag, JSON key or exit code | [docs/user/cli.md](docs/user/cli.md) |
| A setting, a variable or a file location | [docs/user/configuration.md](docs/user/configuration.md) |
| A capability or a limitation | [docs/user/platforms.md](docs/user/platforms.md) |
| Discovery, accounting, an endpoint, a table | [docs/internals/architecture.md](docs/internals/architecture.md) |
| A state or a transition | [docs/internals/lifecycle.md](docs/internals/lifecycle.md) |
| What is read, written, stored or permitted | [SECURITY.md](SECURITY.md) |
| Anything a user notices | [CHANGELOG.md](CHANGELOG.md), and [README.md](README.md) if it is about first use |
| A finished or new plan item | [docs/roadmap.md](docs/roadmap.md) |
| A decision that is hard to reverse | A new record in [docs/adr](docs/adr/README.md). Old ones are replaced, not rewritten |

Each fact has one home. Link to it instead of repeating it. A new document goes into the folder of its reader and into
[docs/README.md](docs/README.md). Plans, notes and reports stay out of the repository. Numbers come from a run that
somebody can repeat. Write in plain, short sentences.

## 12. Development workflow

1. Read the documents that the table in section 15 names for your task.
2. Read the code you are about to change, its callers and its tests.
3. If the change contradicts a decision, stop and propose a decision record first.
4. Write the test that fails, then the code.
5. Run `make -j check`, and `make test-windows` when shared or Windows code changed.
6. Update the documents from section 11.
7. Commit with [Conventional Commits](https://www.conventionalcommits.org), package as scope:
   `feat(agent): attribute orphans to their agent`. **[hard]** No co-author trailer for AI tools.

Work on a branch. Pushing, tagging and publishing need a request from the owner.

## 13. Prohibited practices

- **[hard]** Selecting a process to signal by name or pattern (`pkill`, `killall`, `taskkill /IM`). On this kind of
  machine that ends other people's agents, and probably your own session.
- **[hard]** Reporting something as done, supported or tested that was not.
- **[hard]** Parsing provider transcripts or session files.
- **[hard]** Claiming that MOSAIC improves performance without a published measurement.
- Experimenting on the real state directory. Set `MOSAIC_HOME` to a temporary directory.
- Stubs, placeholder commands, empty packages, unused options.
- Decisions made by a model inside the product.

## 14. Definition of Done

- It works on Linux and Windows, or the gap is reported as a capability and documented.
- A test fails without the change.
- `make check` passes. You ran it after the last edit.
- Documents match the behaviour.
- The failure path was tried once: the daemon is down, the permission is missing, the process is gone.
- What was not verified is written down.

## 15. Instructions for AI coding sessions

You **must**:

1. Read CLAUDE.md before making changes.
2. Inspect the existing code before editing it.
3. Follow the documented architecture.
4. Avoid unnecessary dependencies.
5. Never change an architectural contract silently. Contracts are package boundaries, capability semantics, `--json`
   keys, exit codes and the database schema.
6. Run the relevant tests after every modification.
7. Update the documentation when behaviour changes.
8. Never claim that a test passed unless you ran it. Show the command.
9. Report limitations and unfinished work honestly.
10. Preserve existing functionality. Removing something needs a reason in the commit.
11. Never perform a destructive system operation without explicit authorization.

Read first, depending on the task:

| Task | Read |
| --- | --- |
| Discovery, identity or accounting | [Architecture](docs/internals/architecture.md#process-identity) from "Process identity" on, ADR 0005 and 0009 |
| Windows or Linux system calls | Section 5 above, [Operating systems](docs/internals/operating-systems.md), ADR 0008 |
| Limits, cgroups, jobs | ADR 0003 and 0004 first. Most obvious designs are ruled out there |
| Agent states, hibernation, restore | [Lifecycle](docs/internals/lifecycle.md), ADR 0007 |
| Provider hooks, plugins, sessions | [Integrations](docs/internals/architecture.md#integrations), [Agent providers](docs/internals/providers.md) |
| Commands and output | [Commands](docs/user/cli.md), [Command line style](docs/internals/cli-style.md) |
| A new integration, command, capability or migration | The recipes in [Development](docs/operations/development.md#recipes) |
| Performance | [Benchmarks](benchmarks/README.md) |

Things that cost previous sessions time:

- You are probably running inside a cgroup that another supervisor made for you. Your own processes show up in the
  results of `mosaic discover`. That is correct.
- A daemon started by hand from your shell dies with your session. `mosaic daemon start` avoids that.
- The path of a Unix socket is limited to 107 bytes. A `MOSAIC_HOME` deep inside a scratch directory fails.
  Use `mktemp -d`.
- Codex and OpenCode were never tested with the real programs, only with stand-ins of the same name.
