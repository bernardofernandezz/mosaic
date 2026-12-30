# Platforms

| | Linux | WSL2 | Windows |
| --- | --- | --- | --- |
| Agents, processes, memory, CPU | yes | yes | yes |
| Proportional memory (PSS), project directory, pressure averages | yes | yes, for the virtual machine | no |
| CPU of short-lived children | yes | yes | no |
| Agents on the other side of WSL | – | no | no |

MOSAIC runs on x86-64 and ARM64. CI runs all tests natively on both, on Linux and on Windows. v0.0.1 has programs for
x86-64 only. Later releases have them for ARM64 as well. The [install scripts](../../README.md#install) choose the right
one. macOS is not supported.

## WSL2

WSL2 is Linux in a virtual machine. Memory totals and pressure describe that machine, not Windows. Agents that
run on the Windows side are invisible from inside, and the other way round. If you use agents on both sides, run
MOSAIC on both.

## Capabilities

`mosaic doctor` asks your machine what it can do and prints the answer. For each capability it says whether the
system supports it, whether this version uses it, and what the operation really does.

| Capability | Linux | Windows | v0.0.1 |
| --- | --- | --- | --- |
| `process.discovery` | supported | supported | used |
| `process.scripts` | supported | partial: undocumented system query | used |
| `process.project` | supported | unsupported | used on Linux |
| `memory.resident` | supported | supported | used |
| `memory.proportional` | from Linux 4.14 | unsupported | used on Linux |
| `memory.private` | from Linux 4.14 | from Windows 10 22H2 | used |
| `memory.commit` | unsupported | supported | used on Windows |
| `memory.swap` | from Linux 4.14 | unsupported | used on Linux |
| `memory.group` | with cgroup v2 | partial: only for processes in a job | used on Linux |
| `cpu.usage` | supported | partial: misses short-lived children | used |
| `pressure` | with PSI | partial: one low-memory signal | used |
| `storage.usage` | supported | supported | used |
| `limit.memory.soft` | with delegation; partial without swap | unsupported | not used |
| `limit.memory.hard` | with delegation; kills | supported; the allocation fails | not used |
| `limit.cpu` | with delegation | supported | not used |
| `limit.processes` | with delegation; counts threads | supported | not used |
| `freeze` | with delegation; frees nothing | unsupported | not used |
| `reclaim` | with delegation; partial without swap | partial: trims the working set | not used |
| `terminate.group` | with delegation | supported | not used |

"With delegation" means cgroup v2 and a systemd user manager that may use the controller.

## Known limitations

**Not tested.** The real Codex, OpenCode and Claude Code were tested
[on WSL2 and on Windows](../internals/03_agent-integrations.md#tests-with-the-real-programs). Codex and OpenCode, and
Claude Code on Windows, ran only without an account. What they start in a signed-in session was not seen.
Linux outside WSL2 and ARM64 were tested by CI only, on Ubuntu and Windows 11, with stand-in agents.

**Not seen.**

- Processes of other users, including what an agent starts with `sudo`.
- An agent that starts and exits between two scans.
- Work that an agent hands to a container or to another machine.
- Orphans from before the daemon started, except in a cgroup that belongs to the agent.

**Not certain.**

- MOSAIC does not know whether an agent works or waits. That needs v0.0.2.
- An agent that starts another one of the same kind directly, without a shell in between, looks like a launcher.
  Both count as one.
- OpenCode 2 keeps one background server for all its windows. The server counts for the window that started it, with
  everything that the other windows run in it. When that window closes, the server goes on as an agent of its own.
- On Linux the OpenCode desktop app is also called `opencode` and is reported as an agent. On Windows, desktop apps are
  ignored.

**Windows.**

- The project directory is unknown.
- The CPU time of children that end between two scans is missed. For an agent that mostly compiles or runs tests,
  that is most of its CPU time. The [benchmarks](../../benchmarks/README.md#results) have a number.
