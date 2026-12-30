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

## Dependencies

One module and one binary ([ADR 0001](../adr/0001-single-binary.md)), without cgo. Each direct dependency does
something that the standard library or a few lines cannot, and the linter keeps it where it belongs:

| Module | Only in | Reason |
| --- | --- | --- |
| `modernc.org/sqlite` | `internal/storage` | No cgo, so one machine builds both systems ([ADR 0006](../adr/0006-sqlite-without-cgo.md)) |
| `github.com/Microsoft/go-winio` | `internal/ipc`, Windows files | Named pipes with overlapped I/O that reject remote clients |
| `golang.org/x/sys` | `internal/platform`, `internal/ipc`, system files of `internal/daemon` and `internal/cli` | System calls |
| `github.com/spf13/cobra` | `internal/cli` | Flags after arguments, help, completion |
| `github.com/BurntSushi/toml` | `internal/config` | Comments in a file that people edit, and unknown keys are detected |

## One scan

Every 5 seconds the daemon runs these steps in one goroutine:

1. `platform` lists the processes of the current user.
2. `agent` finds the root process of each agent and assigns every other process to at most one agent.
3. `platform` measures memory, for agent processes only. This is the expensive read.
4. `agent` compares the result with the previous scan and returns what started and what exited.
5. `storage` writes those events at once. Samples are written every 30 seconds with the peak seen in between.

`mosaic discover` runs steps 1 to 3 once, in the CLI process, with the same code.

Three rules hold for every scan:

- **An incomplete process table is an error.** A process that is missing from the table looks like a process that
  exited. So a scan that could not read everything concludes nothing and counts as failed.
- **One goroutine owns the registry.** Requests read the view that the last scan published. All requests share that
  view, so a handler copies a list before it sorts or extends it.
- **The process that scans is never part of an agent**, even if an agent started it. Otherwise MOSAIC would charge its
  own cost to that agent.

## The daemon process

- **Start.** On Linux with a systemd user manager, `daemon start` creates a transient user service. That matters: a
  daemon started from an agent's shell would otherwise live in the agent's cgroup, be counted as the agent's memory,
  and die with it. Without systemd it starts a new session. On Windows it starts a detached process outside the
  caller's job where the job allows that, and says so where it does not.
- **Environment.** A systemd service does not inherit the variables of the shell. `environment` in
  [start_linux.go](../../internal/daemon/start_linux.go) passes on `MOSAIC_*`, `XDG_STATE_HOME`, `XDG_CONFIG_HOME` and
  the variables that [move provider data](03_agent-integrations.md#rules-for-every-integration), and nothing else. A
  provider variable comes along when `BuiltIn` asks for it. Any other new variable that the daemon has to know belongs
  there. Started in the foreground the daemon sees all of them, so a missing one is easy to overlook.
- **One instance.** A file lock in the state directory, held by the system for as long as the process lives. A crash
  releases it. A second lock lets one `daemon start` run at a time, so when several shells start it at the same
  moment, one starts it and the others find it running.
- **Success is observed, not assumed.** `start` returns after the API answered. `stop` returns after the lock was
  released. That is why the daemon releases the lock last, when everything is written.

What happens when one of these goes wrong is in [Troubleshooting](../user/troubleshooting.md#when-something-fails).
