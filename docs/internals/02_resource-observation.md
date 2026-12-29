# Resource observation

Where the numbers come from, and what they do not say. The facts about the systems come from the documentation at the
end of this page. What we measured ourselves is marked **measured**: on WSL2 with kernel 6.18 and systemd 259, and on
Windows 10.0.26300, in December 2026.

## Memory of an agent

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

**Measured**: one Claude Code agent at one instant used 257 MiB of summed RSS, 134 MiB of summed PSS and 371 MiB of
`memory.current`. All three are correct, and they answer different questions.

`null` means "not measured here". It is never written as zero. When a process of the agent could not be measured,
`unmeasured_processes` is above zero and the totals are lower bounds. A process that ended during the scan is not
unmeasured. It is left out.

- **The order of the measures exists twice.** A table shows proportional memory, else private, else resident.
  `Memory.Primary` in [memory.go](../../internal/platform/memory.go) decides that for a live agent, and the SQL of
  `Store.History` in [read.go](../../internal/storage/read.go) for a recorded one. Change both.
- **Two totals of one agent can cover different processes.** On Linux a process can forbid reading its PSS. Its
  resident size stays public and is added, and the process counts as unmeasured.
- **Windows keeps processes that ended.** Such a process can still be opened while anybody holds a handle to it, and it
  still reports 40 KiB of memory (**measured**). It can still be in the process list too. Only its exit code
  tells that it is over.
- **The private working set is recent.** `PrivateWorkingSetSize` (`PROCESS_MEMORY_COUNTERS_EX2`) needs 22H2 with the
  update of September 2023. Older systems reject the whole structure, not only the field.

## CPU of an agent

Coding agents spend most of their CPU in short-lived children such as compilers. A sampler misses those. Linux adds
the CPU time of a finished child to the parent that waited for it, so MOSAIC counts own time plus reaped time over the
live processes, and subtracts what it had already counted for a child that has just finished. Windows has no such
counter outside a job, so `cpu.usage` is `partial` there, and the command line calls the number a lower bound. 100%
means one full CPU.

- **Linux is close, not exact.** A child that no process of its agent waits for takes the time since the last scan
  with it. The [benchmarks](../../benchmarks/README.md#results) say how much is attributed on each system.
- **A total is not a rate.** The first scan has nothing to compare with and reports no percentage. When MOSAIC finds an
  agent that has been running for a while, its earlier CPU time is part of `cpu_seconds` and not of the percentage.

## The machine

Total and available memory, swap (Linux) or commit limit (Windows), CPU, and pressure. These numbers describe the
whole machine. They do not say which agent is the reason, and MOSAIC never divides them among agents.

- **Linux** reports PSI averages. Pressure of the whole machine rises when an unrelated cgroup stalls at its own
  limit. It says something about memory only while memory is actually short.
- An unprivileged process may register PSI triggers if the window is a multiple of 2 s.
- **Windows** has no PSI. The documented signal is a notification with two states, low and high memory, and nothing
  finer.
- **WSL2** is a real Linux kernel with cgroup v2 and PSI, inside a virtual machine that by default gets 50% of the
  memory of the host, and swap of 25% of it. Memory totals and pressure describe the virtual machine, not Windows.
  Agents that run on the Windows side are invisible from inside, and the other way round. MOSAIC reports WSL2 as an
  environment of its own.

## Cgroups

- `memory.current` is reported only for an agent that [owns its cgroup](04_workload-lifecycle.md#ownership). An agent
  in a terminal shares the cgroup with everything else that runs there.
- The single-writer rule of systemd: never write the attributes of a cgroup that systemd created, never create
  children below a cgroup without `Delegate=`, and never delegate a slice. Reading is always allowed.
- **Measured**: the user manager delegates `cpu`, `memory` and `pids` without root. It does not delegate `io`. The
  probe for limits looks at the cgroup of the user manager, because a limit would be created there.

What limits, freezing and reclaim do is in [policy and safety](06_policy-and-safety.md#what-acting-really-does).

## Capabilities

`internal/platform` has one file per topic and system behind the same functions. There is no Go interface, because
each binary contains one implementation. Any other target fails to compile with a readable message.

Every read is a [direct system call](../adr/0008-native-os-interfaces.md) or a file of the kernel. PowerShell,
`wmic` and WSL commands are not an implementation.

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

For the memory measures, the project directory and pressure, a test compares the answer with what the reader returns on
the machine it runs on. An answer that claims too much fails, and so does one that claims too little.

[Platforms](../user/platforms.md#capabilities) lists all of them. What an integration can do is a different question,
answered by its [features](03_agent-integrations.md#rules-for-every-integration).

## Scans and samples

A scan looks. A sample is what gets stored. What starts and ends between two scans is never seen. A sample carries the
peak of all scans since the previous one, so storing less often does not hide a peak that a scan saw.

What a scan costs, and where a new read belongs, is in [performance](11_performance.md).

## Sources

- Kernel: [cgroup v2](https://docs.kernel.org/admin-guide/cgroup-v2.html),
  [PSI](https://docs.kernel.org/accounting/psi.html), [/proc](https://docs.kernel.org/filesystems/proc.html)
- systemd: [Control group APIs and delegation](https://systemd.io/CGROUP_DELEGATION/)
- Windows:
  [PROCESS_MEMORY_COUNTERS_EX2](https://learn.microsoft.com/windows/win32/api/psapi/ns-psapi-process_memory_counters_ex2)
- WSL: [Configuration](https://learn.microsoft.com/windows/wsl/wsl-config)
