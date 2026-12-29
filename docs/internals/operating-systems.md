# Operating systems

What Linux, Windows and WSL2 really do with processes and memory, and what follows for MOSAIC. The facts come from
the documentation at the end of this page. What we measured ourselves is marked **measured**: on WSL2 with kernel
6.18 and systemd 259, and on Windows 10.0.26300, in December 2026.

## Linux

### Processes

- The start time in `/proc/PID/stat` counts clock ticks since boot, so it is unique only together with the boot ID.
  MOSAIC assumes 100 ticks per second, which is true on every architecture it ships for.
- **Measured**: for a process of 250 MiB, `/proc/PID/smaps_rollup` (PSS) takes about 700 µs, and `/proc/PID/stat`
  takes 7 µs. PSS is read for agent processes only.
- **Measured**: one Claude Code agent at one instant used 257 MiB of summed RSS, 134 MiB of summed PSS and 371 MiB of
  `memory.current`. All three are correct, and they answer different questions.

### Cgroups and limits

- `memory.high` throttles and reclaims. It never invokes the OOM killer, and the kernel documents it for use where
  "an external process monitors the limited cgroup". Without swap it can stall every process of the group and never
  reach a kill.
- `memory.max` invokes the OOM killer inside the cgroup. `memory.events` counts the kills and does not name the victim.
- **Moving a process to another cgroup does not move its memory.** Pages stay charged to the cgroup that first
  touched them, and the kernel discourages migration as a way to apply limits.
- `cgroup.freeze` stops execution. It releases no memory.
- `memory.reclaim` asks for reclaim, and may return `EAGAIN` or reclaim too much.
- The single-writer rule of systemd: never write the attributes of a cgroup that systemd created, never create
  children below a cgroup without `Delegate=`, and never delegate a slice. Reading is always allowed.
- **Measured**: the user manager delegates `cpu`, `memory` and `pids` without root. It does not delegate `io`.

### Pressure

- An unprivileged process may register PSI triggers if the window is a multiple of 2 s.
- Pressure of the whole machine rises when an unrelated cgroup stalls at its own limit. It says something about
  memory only while memory is actually short.

## Windows

### Processes

- A process keeps the PID of its dead parent forever, and Windows reuses PIDs. A parent link is valid only if the
  parent was created before the child.
- `GetProcessMemoryInfo` and `GetProcessTimes` need only `PROCESS_QUERY_LIMITED_INFORMATION`. Opening many processes
  with `PROCESS_VM_READ` alarms anti-cheat software.
- `PrivateWorkingSetSize` (`PROCESS_MEMORY_COUNTERS_EX2`) needs 22H2 with the update of September 2023.
- **Measured**: a process that ended can still be opened while anybody holds a handle to it, and it still reports
  40 KiB of memory. Only its exit code tells that it is over.

### Jobs and limits

- Assigning a process to a job **cannot be undone**. Its children join automatically unless breakaway is allowed.
  Processes created through WMI do not join.
- `JOB_OBJECT_LIMIT_JOB_MEMORY` limits **committed** memory. At the limit an allocation *fails*. The system neither
  throttles nor kills the process. Nothing corresponds to `memory.high`.
- Memory that was allocated before the assignment is not examined.
- `KILL_ON_JOB_CLOSE` ends every process when the last handle closes. A daemon that held such a job and crashed would
  take its agents with it.
- No documented function suspends a whole job, so MOSAIC reports freezing as unsupported.

### Pressure

There is no PSI. The documented signal is a notification with two states, low and high memory.

## WSL2

- It is a real Linux kernel with cgroup v2 and PSI, inside a virtual machine that by default gets 50% of the memory
  of the host, and swap of 25% of it.
- Memory totals and pressure describe the virtual machine, not Windows. Agents that run on the Windows side are
  invisible from inside, and the other way round. MOSAIC reports WSL2 as an environment of its own.

## Sources

- Kernel: [cgroup v2](https://docs.kernel.org/admin-guide/cgroup-v2.html),
  [PSI](https://docs.kernel.org/accounting/psi.html), [/proc](https://docs.kernel.org/filesystems/proc.html)
- systemd: [Control group APIs and delegation](https://systemd.io/CGROUP_DELEGATION/)
- Windows: [Job objects](https://learn.microsoft.com/windows/win32/procthread/job-objects),
  [nested jobs](https://learn.microsoft.com/windows/win32/procthread/nested-jobs),
  [PROCESS_MEMORY_COUNTERS_EX2](https://learn.microsoft.com/windows/win32/api/psapi/ns-psapi-process_memory_counters_ex2),
  [named pipe security](https://learn.microsoft.com/windows/win32/ipc/named-pipe-security-and-access-rights)
- WSL: [Configuration](https://learn.microsoft.com/windows/wsl/wsl-config)
- The source code of [T3 Code](https://github.com/pingdotgg/t3code), which runs every agent in a systemd scope: soft
  limits without swap, machine pressure, and anti-cheat software
