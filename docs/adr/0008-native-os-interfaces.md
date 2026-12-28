# 0008. Direct operating system calls instead of a wrapper library

Accepted, 2026-12-28.

## Context

`gopsutil` offers process and memory data for both systems. `containerd/cgroups` manages cgroups. For
MOSAIC, how a number was obtained is part of the product:

- Which access right was requested on Windows decides whether anti-cheat software reacts.
- Whether a value is missing or zero must survive up to the output.
- The start time must be read again after a measurement, to detect PID reuse.

A library that returns `RSS uint64` and an error hides those points. v0.0.1 needs about a dozen small files
under `/proc` and about fifteen Win32 calls.

## Decision

Read `/proc` with the standard library. Call Win32 through `golang.org/x/sys/windows`, and declare the five
functions it lacks with `NewLazySystemDLL`. Windows processes are opened with
`PROCESS_QUERY_LIMITED_INFORMATION` and nothing more.

One exception to "documented interfaces only": the command line of a Windows process comes from an
information class of `NtQueryInformationProcess` that Microsoft does not document. `x/sys` exposes it. The
documented alternative is WMI, through COM. The query runs only for interpreters such as `node.exe` and for
programs that have the name of an agent. If it fails, the process is matched by its program name.

No terminal library either. `monitor` redraws a table, which needs a few escape sequences and the size of
the window.

## Consequences

- About 1,200 lines of platform code to maintain, all in `internal/platform`.
- Each field can state its source, which [ADR 0004](0004-capabilities-carry-semantics.md) requires.
- macOS is not free. It would need its own file with its own semantics.
