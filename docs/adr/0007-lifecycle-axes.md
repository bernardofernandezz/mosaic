# 0007. Lifecycle as separate axes, runs separate from sessions

Accepted, 2026-12-28.

## Context

The brief lists ten states: discovered, managed, running, idle, checkpointing, suspended, restoring,
completed, archived, failed. As one state machine they contradict each other. An agent is managed *and*
running. It is completed *and* archived. Every combination would need its own state and its own rules.

Restoration breaks a single machine in another way. A restored session is a new process with a new
identity. If the agent is the process, it cannot come back. If the agent is the conversation, it cannot
be the thing that uses memory.

## Decision

Two entities. A **run** is one process tree from start to exit, and it is what an agent ID names. A
**session** is the provider's conversation, which can span several runs.

| Axis | Belongs to | Values |
| --- | --- | --- |
| Level | run | `observable`, `managed`, `cooperative` |
| Phase | run | `running`, `idle`, `checkpointing`, `suspended`, `exited` |
| Outcome | exited run | `unknown`, `completed`, `failed` |
| Session state | session | `live`, `hibernated`, `restoring`, `archived` |

All ten states of the brief are covered. [LIFECYCLE.md](../../LIFECYCLE.md) has the transitions.

v0.0.1 implements runs with the phases `running` and `exited` and the outcome `unknown`. The code contains
only those values.

## Consequences

- Transition rules stay small, because each axis has its own.
- Hibernation is a statement about a session, so a run that ended is never "suspended".
- The exit code of a process that MOSAIC did not start cannot be read, so its outcome stays `unknown`.
