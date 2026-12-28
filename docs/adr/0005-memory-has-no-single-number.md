# 0005. Memory measures stay separate

Accepted, 2026-12-28.

## Context

One live Claude Code agent, measured at one instant:

| Measure | Value |
| --- | --- |
| Sum of RSS | 257 MiB |
| Sum of PSS | 134 MiB |
| cgroup `memory.current` | 371 MiB |

RSS counts shared pages once per process. PSS divides them. The cgroup also contains file cache and
kernel memory, and is the number a limit applies to. Windows adds commit charge, which is what a job
limit counts and can be far above resident memory.

## Decision

Each measure is its own field. A measure that a system does not offer is `null`. Different measures are
never added, averaged or used as a fallback for each other without naming the switch. Tables show one
column, and its header names the measure: PSS on Linux, private working set on Windows, and resident
memory where Windows does not offer the private figure.

## Consequences

- Two machines can show different columns. That is correct.
- "How much would I get back by closing it?" is best answered by PSS or private memory. "How close is it
  to a limit?" is answered by the cgroup or by commit. The interface can answer both.
- PSS costs about 100 times more to read than RSS, so it is read for agent processes only.
