# Lifecycle

This document defines what an agent is over time, which states it can be in, and who may change them.
v0.0.1 implements a small part. Every row says since when it applies. The reasons for the shape are in
[ADR 0007](docs/adr/0007-lifecycle-axes.md).

## Runs and sessions

- A **run** is one agent process and everything it started, from the first process to the last. An agent
  ID names a run. A run that ended never comes back.
- A **session** is the conversation, owned and stored by the provider. It can continue in a new run, with
  a new process, new memory and a new agent ID.

v0.0.1 knows only runs. Sessions need the provider to report its session ID, which arrives in v0.1.0.

## Words that are easy to confuse

| Word | What happens | Memory |
| --- | --- | --- |
| Pause | The agent is asked to take no new turn. Its processes keep running | Unchanged |
| Freeze | The system stops scheduling the processes. Network peers may give up in the meantime | **Unchanged** |
| Reclaim | The kernel drops file cache and moves cold pages to swap | Less in RAM, more in swap |
| Checkpoint | What is needed to continue later is saved and verified | Unchanged |
| Termination | The processes end | Returned |
| Session persistence | The provider keeps the conversation on disk. This is not MOSAIC's data | Unchanged |
| Session restoration | A **new** process loads a persisted session | Used again |

Hibernation is a sequence of those: checkpoint, verify, terminate, and restore later. MOSAIC cannot
restore the memory of an arbitrary process and never will claim to. After a restoration, background
commands and subagents that were running are gone, and the provider may charge for reading the
conversation again.

## Level of a run

Set once, when the run begins.

| Level | Condition | Since |
| --- | --- | --- |
| `observable` | The run was discovered | v0.0.1 |
| `managed` | MOSAIC started it inside a cgroup or a job | v0.2.0 |
| `cooperative` | The provider reports its session and its activity. Can be combined with a managed start | v0.1.0 |

A discovered run cannot become managed later ([ADR 0003](docs/adr/0003-management-starts-at-launch.md)).

## Phase of a run

```text
            ┌──────────── v0.1.0 ───────────┐
            ▼                               │
 start ──▶ running ──────────────────────▶ idle ───▶ checkpointing
            │                               │  ▲          │
            │                               ▼  │          │
            │                           suspended         │
            │                               │             │
            └──────────────▶ exited ◀───────┴─────────────┘
```

| From | To | Trigger | Condition | Since |
| --- | --- | --- | --- | --- |
| none | `running` | A scan finds the process | Its identity is not known yet | v0.0.1 |
| any | `exited` | The root process is gone, is a zombie, or its PID has another start time | None | v0.0.1 |
| `running` | `idle` | The provider reports that a turn ended | It also reports no background work | v0.1.0 |
| `idle` | `running` | The provider reports a new turn | None | v0.1.0 |
| `idle` | `suspended` | Freeze | Managed, the platform supports it, policy allows it, the user agreed | v0.3.0 |
| `suspended` | `idle` | Thaw | None. Thawing is always allowed | v0.3.0 |
| `idle` | `checkpointing` | Policy or user | Cooperative, and the integration declares `checkpoint` | v0.4.0 |
| `checkpointing` | `idle` | The checkpoint failed, or was only a backup | None | v0.4.0 |
| `checkpointing` | `exited` | The process was stopped | The checkpoint was verified first | v0.4.0 |

Any other change is an error in MOSAIC and is rejected. `exited` is final.

Three rules hold in every version:

1. **Idle is reported, never guessed.** Low CPU is not idle: an agent that waits for a model looks the same
   as one that waits for you.
2. **Suspended does not mean cheap.** A frozen agent keeps its memory until the kernel reclaims it.
3. **Exit is observed.** MOSAIC reads the process table. It does not assume that a signal worked.

## Outcome of an exited run

| Outcome | Meaning | Since |
| --- | --- | --- |
| `unknown` | MOSAIC did not start the process, so the system does not tell it the exit code | v0.0.1 |
| `completed`, `failed` | From the exit code of a managed run, or from the provider | v0.2.0 |

## Times

A scan happens every few seconds, so an exit is not seen when it happens. `exited_at` is when MOSAIC
noticed. The process ended between `last_seen_at` and `exited_at`. The gap is one scan interval, or longer
if the daemon was not running. In that case the event says so.

## Leftovers

If the root process exits and other processes of the run are alive, the run is `exited` and still listed
with its remaining processes. v0.0.1 reports them. Ending them will need an explicit command from the
user, and that command is not part of v0.0.1.

## State of a session (v0.4.0)

| State | Meaning |
| --- | --- |
| `live` | A run is using it |
| `hibernated` | No run, and a verified checkpoint exists |
| `restoring` | A new run was started and the provider has not confirmed the session yet |
| `archived` | Kept as metadata only, by retention policy or by the user |

`restoring` leads to `live` only after the provider confirmed the session. If it does not, the session goes
back to `hibernated` and the error is shown. The checkpoint is kept in both cases.

## Mapping to the states in the brief

| Brief | Here |
| --- | --- |
| Discovered | level `observable` |
| Managed | level `managed` or `cooperative` |
| Running, Idle, Checkpointing, Suspended | phase of the run |
| Restoring, Archived | state of the session |
| Completed, Failed | outcome of the run |
