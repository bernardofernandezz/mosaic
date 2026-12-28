# 0004. Capabilities say what an operation does, not only that it exists

Accepted, 2026-12-28.

## Context

A list of "supported" and "unsupported" hides the most important difference between the two systems. Both
have a hard memory limit. On Linux the kernel kills a process of the group when *charged* memory reaches
the limit. On Windows the *commit* that crosses the limit fails, and the program decides what happens
next, which for most runtimes is a crash. A user who sets 512 MiB on both gets two different products.

There is a second trap. "Supported by the system" and "used by this version of MOSAIC" are different
statements, and mixing them would claim features that do not exist.

## Decision

A capability has a name, a `platform` answer (`supported`, `partial`, `unsupported`), an `in_use` flag and
a `detail` sentence that states the real effect or the reason it is missing. The `platform` answer is
probed at run time. `doctor` and `GET /v1/capabilities` show all of it.

## Consequences

- Clients can explain a refusal without knowing the operating system.
- v0.0.1 lists limits it does not use. That is information about the machine, and `in_use` says so.
- A new operation needs its sentence written before it can be exposed.
