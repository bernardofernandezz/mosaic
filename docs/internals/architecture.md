# Architecture

MOSAIC is one Go program with two roles: a command line, and a background daemon that belongs to one user. It
observes agents and never changes them. What is designed but not built is marked with the version that brings it.

The reasons behind the design are in the [decision records](../adr/README.md).

## Packages

```text
  mosaic <command>                          mosaic daemon run
 ┌─────────────┐   HTTP and JSON over a   ┌──────────────────────────────┐
 │     cli     │──── Unix socket or ─────▶│            daemon            │
 └──────┬──────┘     a named pipe         │  scan loop, API, retention   │
        │                                 └──┬───────────┬────────────┬──┘
        │ discover and doctor                │           │            │
        │ need no daemon                     ▼           ▼            ▼
        ▼                               ┌─────────┐  ┌────────┐  ┌─────────┐
 ┌─────────────┐    process table       │  agent  │  │  ipc   │  │ storage │
 │  platform   │───────────────────────▶│ no I/O  │  │ per OS │  │ SQLite  │
 │   per OS    │                        └─────────┘  └────────┘  └─────────┘
 └─────────────┘
```

| Package | Owns | May import, besides the standard library |
| --- | --- | --- |
| `internal/platform` | Every read of the operating system: processes, memory, host, pressure, capabilities | `x/sys` |
| `internal/agent` | Integrations, discovery, registry, lifecycle, accounting. No I/O | `platform`, for its types |
| `internal/storage` | SQLite schema, retention, damage recovery | `agent`, `platform`, `modernc.org/sqlite` |
| `internal/ipc` | Listening and dialing on this machine, and who may connect | `x/sys`, `go-winio` |
| `internal/config` | File locations and the configuration file | `agent`, `toml` |
| `internal/api` | Wire types and the client | `agent`, `platform`, `ipc` |
| `internal/daemon` | Scan loop, API server, start and stop, lock, log file | everything except `cli` |
| `internal/cli` | Commands and rendering | everything except `storage` |

Imports point downwards only, and the linter enforces this table. A package is created when it has code that needs
its own boundary, not before.

The heart is `internal/agent`. Its input is a process table and its output is a decision, so PID reuse, orphans and
nested agents are tested on invented tables, without an operating system.

## One scan

Every 5 seconds the daemon runs these steps in one goroutine:

1. `platform` lists the processes of the current user.
2. `agent` finds the root process of each agent and assigns every other process to at most one agent.
3. `platform` measures memory, for agent processes only. This is the expensive read.
4. `agent` compares the result with the previous scan and returns what started and what exited.
5. `storage` writes those events at once. Samples are written every 30 seconds with the peak seen in between.

`mosaic discover` runs steps 1 to 3 once, in the CLI process, with the same code.

## Process identity

A PID is a slot that the system reuses, so it never identifies anything on its own.

| | Identity |
| --- | --- |
| Linux | boot ID, PID, start time in clock ticks since boot |
| Windows | PID, creation time in 100 ns units |

- The agent ID is the first 12 hex digits of the SHA-256 of that identity. It is stable across daemon restarts,
  and it names **one run** of an agent, not a conversation ([Lifecycle](lifecycle.md)).
- `exec` keeps the PID and the start time. A shell that turns into an agent keeps its identity, so a process that
  did not match once is checked again on every scan.
- A parent link counts only if the parent started no later than the child. Windows never updates the parent PID
  after the parent dies, so without this rule a reused PID adopts strangers.
- Between listing a process and measuring it, the PID can be reused. The measurement checks the start time again
  and discards the result on a mismatch.

## Discovery

Matching looks at the **program name**: the base name of `argv[0]`, without `.exe`. When the program is an
interpreter (`node`, `bun`, `deno`, `python`), the script name is used. Some programs replace `argv[0]` with their
whole command line, for example `npm exec server --key=…`. If it contains spaces, the name is the first word of the
kernel's short name, so that no argument is ever part of a name.

It does not look at the executable path or at the rest of the command line. Both were tried on a live machine, and
both [invent agents](providers.md#recognising-an-agent). On Windows a match must also be a console program, because
desktop apps share the names of the CLIs.

Assignment, in order:

1. A process that matches an integration starts an agent, unless its direct parent matches the same integration.
   Then both are one agent: a launcher and the program it starts. If the launcher ends first, the program continues
   as a new run.
2. An agent below another agent is a **nested agent** with its own ID and a link to its parent. Its processes count
   for the nested agent only. Both can be of the same kind, because an agent runs another one through a shell.
3. Every other process belongs to the agent of its parent.
4. Ownership is remembered. If the parent dies, the orphan still belongs to its agent.
5. On Linux, an agent that is the first process of its cgroup and the only agent in it owns that cgroup. All
   processes in it belong to the agent, and the cgroup's own counters can be reported.

**Leftovers.** When an agent exits while its processes keep running, the agent is reported as `exited` with a
process count above zero until they are gone. Rule 4 makes this possible. This memory is easy to miss, because
nothing on screen owns it.

## Resource accounting

There is no single "memory used by an agent". MOSAIC keeps each measure separate, never adds two kinds together, and
names the kind it displays ([ADR 0005](../adr/0005-memory-has-no-single-number.md)).

| Field | Linux | Windows | Adds up across processes? |
| --- | --- | --- | --- |
| `resident_bytes` | RSS | working set | No. Shared pages are counted once per process |
| `proportional_bytes` | PSS | not available | Yes |
| `private_bytes` | private clean and dirty | private working set | Yes, but leaves shared pages out |
| `commit_bytes` | not available | private commit | Yes. This is what a job limit counts |
| `swap_bytes` | proportional swap | not available | Yes |
| `cgroup_bytes` | `memory.current` | not available | Read for the whole group, only when the agent owns it |

`null` means "not measured here". It is never written as zero. When a process of the agent could not be measured,
`unmeasured_processes` is above zero and the totals are lower bounds.

**CPU.** Coding agents spend most of their CPU in short-lived children such as compilers. A sampler misses those.
Linux adds the CPU time of a finished child to the parent that waited for it, so MOSAIC counts own time plus reaped
time over the live processes, and subtracts what it had already counted for a child that has just finished. Windows
has no such counter outside a job, so `cpu.usage` is `partial` there, and the command line calls the number a lower
bound. 100% means one full CPU.

**Host.** Total and available memory, swap (Linux) or commit limit (Windows), CPU, and pressure. Linux reports PSI
averages. Windows has a low-memory flag and nothing finer.

## Capabilities

`internal/platform` has one file per topic and system behind the same functions. There is no Go interface, because
each binary contains one implementation. Any other target fails to compile with a readable message.

Each capability carries two separate answers and a sentence:

```json
{
  "name": "limit.memory.hard",
  "platform": "supported",
  "in_use": false,
  "detail": "memory.max: the kernel kills a process of the group when charged memory reaches the limit"
}
```

- `platform` says what this machine offers: `supported`, `partial` or `unsupported`. It is probed at run time, never
  assumed from the operating system's name.
- `in_use` says whether this version of MOSAIC uses it.
- `detail` says what the operation really does. The same name can mean different things on two systems
  ([ADR 0004](../adr/0004-capabilities-carry-semantics.md)).

[Platforms](../user/platforms.md#capabilities) lists all of them. What an integration can do is a different
question, answered by its features.

## Integrations

An integration is data: a name, the names of its programs, and the directories of its provider. Adding
one needs no code, and users can add their own in the [configuration](../user/configuration.md#your-own-agents).

What MOSAIC may do with an agent depends on its [level](lifecycle.md#level-of-a-run). In v0.0.1 every agent is
`observable`: found, measured, never modified.

Rules for every integration:

1. It **declares** its features: `discovery`, `usage`, `storage`, `session`, `activity`, `checkpoint`, `resume`. The
   last four are false for every integration in v0.0.1. Core code reads the declaration and never tests the
   provider's name.
2. Only documented provider interfaces are used. Transcripts and session files are never parsed.
3. Provider events are untrusted input. An unknown or malformed event is logged and dropped.
4. An idle signal is information, not permission to stop anything.
5. If the provider did not confirm an action, the action failed.

## Storage

Everything MOSAIC writes lives in one [private directory](../user/configuration.md#files). The database has three
tables:

| Table | Content | Removed |
| --- | --- | --- |
| `agents` | One row per run: identity, integration, phase, project directory, times | Retention age after exit |
| `samples` | Memory, CPU and process count per agent, every 30 s | Retention age, or oldest first when the size limit is reached |
| `events` | Audit log: agents, daemon start and stop, clean-up, recovery | Retention age |

- SQLite in WAL mode. A write is all or nothing, and a crashed daemon loses at most one sample.
- A damaged database is **moved aside, never deleted**, and the move is reported by `daemon status`.
- A database from a newer MOSAIC is refused. MOSAIC does not guess at an unknown schema.

Checkpoints and artifacts will be files next to the database, with checksums stored in it (v0.4.0). Data that
belongs to providers is measured by `storage status` and never modified. The
[data classes](glossary.md#data-classes) say what clean-up may touch.

## Local API

HTTP/1.1 with JSON over a Unix socket or a named pipe. There is no TCP listener. The API is **unstable** before
v1.0.0. Scripts should use `--json` on the command line.

| Request | Answer |
| --- | --- |
| `GET /v1/status` | Version, scan statistics, the daemon's own consumption, warnings |
| `GET /v1/capabilities` | Platform, capabilities, integrations |
| `GET /v1/host` | Host memory, CPU, pressure |
| `GET /v1/agents` | Running agents and leftovers. `?all=true` adds recorded runs |
| `GET /v1/agents/{id}` | One agent with processes, recorded history and events. A unique prefix is enough |
| `GET /v1/agents/{id}/samples` | Recorded samples |
| `GET /v1/events` | Audit log, newest first |
| `GET /v1/storage` | Size and row counts of the database |
| `POST /v1/shutdown` | Stops the daemon |

Errors are `{"error": "sentence that says what to do"}` with a matching status code. Who may connect is described in
[Security](../../SECURITY.md#threat-model).

## Starting and stopping

- **Start.** On Linux with a systemd user manager, `daemon start` creates a transient user service. That matters: a
  daemon started from an agent's shell would otherwise live in the agent's cgroup, be counted as the agent's memory,
  and die with it. Without systemd it starts a new session. On Windows it starts a detached process outside the
  caller's job where the job allows that, and says so where it does not.
- **One instance.** A file lock in the state directory, held by the system for as long as the process lives. A crash
  releases it. A second lock lets one `daemon start` run at a time, so when several shells start it at the same
  moment, one starts it and the others find it running.
- **Success is observed, not assumed.** `start` returns after the API answered. `stop` returns after the lock was
  released.

## When something fails

| Failure | Behaviour |
| --- | --- |
| A process disappears while being read | Normal. It is skipped |
| A process cannot be measured | Counted in `unmeasured_processes` |
| A scan fails | Logged, counted in `daemon status`, retried at the next interval |
| The disk is full or a write fails | Observation continues, the error is visible in `daemon status` |
| The daemon was down while an agent exited | The run is closed on the next start. The exit is known to lie between `last_seen_at` and `exited_at` |
| Invalid configuration | The daemon does not start. The message names the key |
| The clock is set back | Recording goes on. The CPU rate of that scan is unknown, the total stays right |
| The state directory is deleted while the daemon runs | The daemon ends, because nobody could reach it any more |
