# Technical research report

Phase 1 output, 2026-12-28. It records what was checked before MOSAIC was designed, and where the
evidence contradicts the original brief. Every statement carries one of four labels:

- **Verified**: read in a primary source, or measured on a real machine during this research.
- **Decision**: a choice made because of the evidence. The reasoning is in the linked ADR.
- **Assumption**: believed, not proven. Do not build a safety property on it.
- **Open**: unresolved, with the version that has to resolve it.

## 1. Environment

| Item | Verified value |
| --- | --- |
| OS | Ubuntu 26.04.1 on WSL2, kernel 6.18.58.1, systemd 259 as PID 1 |
| Windows host | 10.0.26300, reachable through WSL interop; cross-compiled `.exe` files run natively |
| Go | 1.26.8 installed; current stable releases are 1.27.5 and 1.26.12 |
| Node, pnpm, Bun | 24.22.0, 12.11.2, 1.4.3 |
| Agents installed | Claude Code 2.1.358 only. OpenCode and Codex are not installed |
| Repository | One commit, a README and an icon |

There is no native (non-WSL) Linux machine here. Results labelled "measured" on Linux come from WSL2.

## 2. Linux

**Verified**, from the kernel 6.18 documentation (`cgroup-v2.rst`, `psi.rst`, `proc.rst`) and
systemd's `CGROUP_DELEGATION.md`:

- `memory.high` throttles and reclaims. It never invokes the OOM killer, and the kernel documents it
  for use where "an external process monitors the limited cgroup".
- `memory.max` invokes the OOM killer inside the cgroup.
- **Moving a process to another cgroup does not move its memory.** Pages stay charged to the cgroup
  that first touched them. The kernel discourages migration as a way to apply limits.
- `cgroup.freeze` stops execution. It says nothing about releasing memory, because it does not.
- `memory.reclaim` asks for proactive reclaim and may return `EAGAIN` or over-reclaim.
- An unprivileged process may register PSI triggers if the window is a multiple of 2 s.
- systemd's single-writer rule: never write the attributes of a cgroup systemd created, never create
  children under a cgroup without `Delegate=`, and never delegate a slice. Reading is always allowed.
- `/proc/PID/stat` start time is in clock ticks since boot, so it is only unique together with the
  boot ID.

**Measured** on this machine:

- The user manager delegates `cpu memory pids` without root. `io` is not delegated.
- One live Claude Code agent, same instant: 257 MiB summed RSS, 134 MiB summed PSS, 371 MiB
  `memory.current`. All three are correct, and they answer different questions.
- For a 250 MiB process, `/proc/PID/smaps_rollup` (PSS) costs about 700 µs, against 7 µs for
  `/proc/PID/stat`. PSS must be read for agent processes only.

## 3. Windows

**Verified**, from Microsoft's `win32` and `sdk-api` documentation:

- Assigning a process to a job **cannot be undone**. Children join automatically unless breakaway is
  allowed; processes created through WMI do not join.
- `JOB_OBJECT_LIMIT_JOB_MEMORY` limits **committed** memory. At the limit an allocation *fails*; the
  process is not throttled or killed by the system. There is no equivalent of `memory.high`.
- Memory allocated before assignment is not examined.
- `KILL_ON_JOB_CLOSE` ends every process when the last handle closes, so a crashed daemon that held
  such a job would kill its agents.
- `GetProcessMemoryInfo` and `GetProcessTimes` need only `PROCESS_QUERY_LIMITED_INFORMATION`.
- `PrivateWorkingSetSize` (`PROCESS_MEMORY_COUNTERS_EX2`) needs 22H2 with the September 2023 update.
- A process keeps its dead parent's PID forever, and Windows reuses PIDs. A parent link is only
  valid if the parent was created before the child.
- There is no PSI. The documented signal is a two-state low/high memory notification.
- **Measured**: a process that ended can still be opened while anybody holds a handle to it, and it still
  reports 40 KiB of memory. Only its exit code tells that it is over.
- No documented API suspends a whole job. **Decision**: report freezing as unsupported on Windows.

## 4. WSL2

- **Verified**: it is a real Linux kernel with cgroup v2 and PSI, inside a VM that by default gets
  50% of the host's RAM and swap equal to 25% of it.
- Memory totals and pressure describe the VM, not Windows. Agents started on the Windows side are
  invisible from inside WSL, and the reverse is also true.
- **Decision**: detect WSL2, report it as its own environment, and attach these limits to `doctor`.

## 5. Agent providers

| | Claude Code | OpenAI Codex | OpenCode |
| --- | --- | --- | --- |
| Process | native `claude` | native `codex`; npm launcher is a Node parent on Windows | native `opencode` |
| Events | command hooks: `SessionStart`, `Stop`, `Notification`, `SessionEnd`, … | the same hook model, plus App Server notifications | V2 plugin event stream |
| Turn state | `Stop`, `idle_prompt` | `thread/status/changed` with `activeFlags` | `session.status`, `session.execution.*` |
| Resume | `claude --resume <id>` | `thread/resume` | server-side sessions |
| Native unload | none | thread unloads 60 s after the last subscriber leaves | not found |
| Storage format | documented as internal and unstable | JSONL, undocumented schema | internal |

**Verified** facts that shape the integration design:

- All eight Claude Code events named in the brief exist. `SessionStart` accepts only `command` and
  `mcp_tool` hooks, so an HTTP-only integration would miss it.
- Claude Code's `Stop` payload includes `background_tasks` and `session_crons`, so a consumer can
  tell "done" from "waiting to be woken". **A stopped turn is not an idle session.**
- Resuming can cost money: a resumed session reports `context_tokens`, `prompt_cache_likely_expired`
  and `estimated_cache_write_usd`. Recovery cost is not only latency.
- Background commands and subagents that were running do not survive a resume.
- OpenCode V1 plugins do not run in V2, and npm still serves 1.19.6 as `latest` while GitHub's latest
  release is 2.6.7. Both lines are in use.
- Codex requires non-managed hooks to be reviewed and trusted by the user before they run.
- On Windows, Node's local IPC supports named pipes only. A TypeScript plugin could not reach a
  daemon listening on `AF_UNIX`.

**Measured**: what a naive process matcher gets wrong on a live machine:

- The real path of Claude Code's executable is `…/claude/versions/2.1.358`. Its base name is a
  version number.
- Claude Code runs its bundled `rg`, `grep` and `find` *as the same executable* with another
  `argv[0]`. Matching on the executable path reports every search as a new agent.
- Supervisors leave shells whose arguments contain the word `claude`. Matching on the command line
  reports those as agents too.
- Some programs write their whole command line into `argv[0]`. An MCP server started by `npx` shows up as
  `npm exec server --key=…`, so taking `argv[0]` as a name can show and store a secret.
- On Windows the Claude desktop app is also called `claude.exe`. The two differ in the PE header: the
  desktop app is a GUI program, while the Claude Code, Codex and OpenCode CLIs are console programs.
  Matching on the image name alone reports a desktop app as a coding agent.

## 6. Go libraries

| Need | Choice | Why |
| --- | --- | --- |
| SQLite | `modernc.org/sqlite` | No cgo, so one command cross-compiles Windows. Measured against `ncruces/go-sqlite3` in the same 20k-insert program: 11.6 vs 13.2 MB RSS and a 6.6 vs 7.7 MB binary. It loses on dependencies: 8 vs 4 linked modules |
| CLI | `spf13/cobra` | Flags after positional arguments, help and completion. The standard `flag` package stops at the first argument |
| Config | `BurntSushi/toml` | Comments in a file people edit, detection of unknown keys, no dependencies |
| Named pipes | `Microsoft/go-winio` | Overlapped I/O, and it rejects remote clients by default |
| System calls | `golang.org/x/sys` | Official |

**Decision** ([ADR 0008](adr/0008-native-os-interfaces.md)): no `gopsutil`, `containerd/cgroups` or
Bubble Tea. v0.0.1 needs a few files under `/proc` and a few Win32 calls with controlled access
rights, and those libraries hide exactly the details MOSAIC has to be honest about.

## 7. Repository audit

Audited at the commits current on 2026-12-28: `pingdotgg/t3code`, `openbot-hub/openbot` and
`CopilotKit/OpenBot` ("openbot" is ambiguous, so both were read), and, because those are TypeScript,
four Go projects: `containerd`, `tailscale`, `cli/cli` and `ollama`.

### What they share, and MOSAIC adopts

| Practice | Seen in | In MOSAIC |
| --- | --- | --- |
| One canonical instruction file for agents; others point to it | t3code, containerd | `CLAUDE.md` is canonical, `AGENTS.md` points to it |
| "Read this before changing that" table | t3code, containerd, gh | `CLAUDE.md` |
| Hard rules kept apart from defaults | openbot, t3code | `CLAUDE.md` |
| Complexity stays in the adapter; the core reads capabilities, never provider names | t3code, openbot | `internal/agent` providers are data |
| Scope is an allow-list | containerd | `PROJECT.md` |
| Dependency direction enforced by a linter | openbot, containerd | `depguard` rules in `.golangci.yml` |
| Tests must earn their place; no sleeps, no retries for flakes | t3code | `CONTRIBUTING.md` |
| Actions pinned by SHA, read-only token, OS matrix, `go mod tidy -diff` | gh, t3code | `.github/workflows` |
| Local IPC restricted to the current user, and the client checks who owns the pipe | tailscale | `internal/ipc` |

### What MOSAIC does not copy

Vendored reference repositories (over 29,000 of t3code's 41,659 files), custom lint plugins, review
bots, task caches, and instruction files that log dated product decisions (openbot's `AGENTS.md` is
541 lines). Those answer problems of large teams and large user bases.

t3code's Windows test lane is a warning: it is manual, and its header says nothing passes there yet.
MOSAIC runs Windows in the required matrix from the first commit.

### t3code is also prior art in this domain

It launches every agent in its own `systemd --user` scope and monitors resources with a Rust helper.
Lessons taken from its source, with thanks:

- Without swap, `memory.high` stalls every agent and never reaches a kill. It disables the soft limit
  when the machine has no swap.
- Host PSI rises when an unrelated cgroup stalls at its own limit, so it only counts while memory is
  actually short.
- Opening every Windows process with `PROCESS_VM_READ` is flagged by anti-cheat software.
  MOSAIC asks for `PROCESS_QUERY_LIMITED_INFORMATION` and nothing else.
- `memory.events` counts OOM kills but does not name the victim.

**Decision**: MOSAIC observes agents that another supervisor placed in a scope, and never moves them.

## 8. Where the evidence contradicts the brief

| Brief | Evidence | Outcome |
| --- | --- | --- |
| Level 2 applies resource controls to agents | Existing memory is not covered on either platform, and a Windows job is permanent | Management starts at launch ([ADR 0003](adr/0003-management-starts-at-launch.md)) |
| `budget set <id> --memory` as one operation | Linux kills on *charged* memory; Windows fails *commit* calls | Capabilities carry semantics ([ADR 0004](adr/0004-capabilities-carry-semantics.md)) |
| `memory.high` as a plain control | Unsafe without swap or without a monitor | Conditional on swap; planned for v0.2.0 |
| One list of lifecycle states | It mixes management level, execution phase and retention. An agent is "managed" *and* "idle" | Separate axes ([ADR 0007](adr/0007-lifecycle-axes.md)) |
| `cmd/mosaic` and `cmd/mosaicd` | SQLite adds 0.45 ms to start-up, and `go install` installs one binary at a time | One binary ([ADR 0001](adr/0001-single-binary.md)) |
| `pkg/`, `plugins/`, `apps/`, twelve `internal/` packages | No code for them in v0.0.1 | Created when they have content |

## 9. Assumptions and open questions

- **Assumption**: `USER_HZ` is 100. True on every architecture MOSAIC ships for.
- **Assumption**: OpenCode and Codex processes are named as their packages declare. Neither is
  installed here, so discovery of them is tested with stand-in executables only. The same holds for
  Claude Code on Windows, where only the desktop app was available.
- **Open (v0.1.0)**: whether a hook's parent process is reliably the agent, which would link a session
  ID to a process identity.
- **Open (v0.2.0)**: how V8-based agents behave when a Windows commit limit makes an allocation fail.
  A crash is likely.
- **Open (v0.3.0)**: whether freeze plus `memory.reclaim` returns useful memory without breaking
  network streams. It needs swap, and it needs a measurement.
- **Open (v0.4.0)**: restoring an interactive agent. A terminal belongs to the user, so only headless
  agents or agents launched through MOSAIC are candidates.

## Sources

Kernel: <https://docs.kernel.org/admin-guide/cgroup-v2.html>,
<https://docs.kernel.org/accounting/psi.html>, <https://docs.kernel.org/filesystems/proc.html>.
systemd: <https://systemd.io/CGROUP_DELEGATION/>.
Windows: <https://learn.microsoft.com/windows/win32/procthread/job-objects>,
<https://learn.microsoft.com/windows/win32/procthread/nested-jobs>,
<https://learn.microsoft.com/windows/win32/api/psapi/ns-psapi-process_memory_counters_ex2>,
<https://learn.microsoft.com/windows/win32/ipc/named-pipe-security-and-access-rights>.
WSL: <https://learn.microsoft.com/windows/wsl/wsl-config>.
Providers: <https://code.claude.com/docs/en/hooks>, <https://code.claude.com/docs/en/sessions>,
<https://developers.openai.com/codex/app-server>, <https://developers.openai.com/codex/hooks>, and
the documentation sources in <https://github.com/anomalyco/opencode>.
Node: <https://nodejs.org/api/net.html#identifying-paths-for-ipc-connections>.
