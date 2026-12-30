# Workload lifecycle

How MOSAIC recognises an agent, which processes belong to it, which states it can be in, and who may change them.
v0.0.1 implements a small part of the states, and each row says since when it applies. The reasons for their shape are
in [ADR 0007](../adr/0007-lifecycle-axes.md).

## Process identity

A PID is a slot that the system reuses, so it never identifies anything on its own.

| | Identity |
| --- | --- |
| Linux | boot ID, PID, start time in clock ticks since boot |
| Windows | PID, creation time in 100 ns units |

- The agent ID is the first 12 hex digits of the SHA-256 of that identity. It is stable across daemon restarts,
  and it names **one run** of an agent, not a conversation.
- `exec` keeps the PID and the start time. A shell that turns into an agent keeps its identity, so a process that
  did not match once is checked again on every scan.
- A parent link counts only if the parent started no later than the child. A Windows process keeps the PID of its dead
  parent forever, so without this rule a reused PID adopts strangers.
- Between listing a process and measuring it, the PID can be reused. The measurement checks the start time again
  and discards the result on a mismatch.
- The start time in `/proc/PID/stat` counts clock ticks since boot, so it is unique only together with the boot ID.
  MOSAIC assumes 100 ticks per second, which is true on every architecture it ships for.

## Discovery

Matching looks at the **program name**: the base name of `argv[0]`, without `.exe`. When the program is an
interpreter (`node`, `bun`, `deno`, `python`), the script name is used. Some programs replace `argv[0]` with their
whole command line, for example `npm exec server --key=…`. If it contains spaces, the name is the first word of the
kernel's short name, so that no argument is ever part of a name.

It does not look at the executable path or at the rest of the command line. Both were tried on a live machine, and
both [invent agents](03_agent-integrations.md#recognising-an-agent). On Windows a match must also be a console
program, because desktop apps share the names of the CLIs.

## Ownership

Every process belongs to at most one agent. The rules apply in this order:

1. A process that matches an integration starts an agent, unless its direct parent matches the same integration.
   Then both are one agent: a launcher and the program it starts. If the launcher ends first, the program continues
   as a new run.
2. An agent below another agent is a **nested agent** with its own ID and a link to its parent. Its processes count
   for the nested agent only. Both can be of the same kind, because an agent runs another one through a shell.
3. Every other process belongs to the agent of its parent.
4. Ownership is remembered. If the parent dies, the orphan still belongs to its agent.
5. On Linux, an agent that is the first process of its cgroup and the only agent in it owns that cgroup. All
   processes in it belong to the agent, and the cgroup's own counters can be reported.

Rule 4 lives in memory. A daemon that starts later cannot know whose orphan a process is, unless rule 5 tells it.

## Runs and sessions

- A **run** is one agent process and everything it started, from the first process to the last. An agent
  ID names a run. A run that ended never comes back.
- A **session** is the conversation, owned and stored by the provider. It can continue in a new run, with
  a new process, new memory and a new agent ID.

v0.0.1 knows only runs. Sessions need the provider to report its session ID, which arrives in v0.0.2.

## Level of a run

Set once, when the run begins.

| Level | Means | Since |
| --- | --- | --- |
| `observable` | The run was discovered. It is measured, never modified | v0.0.1 |
| `managed` | MOSAIC started it inside a cgroup or a job, so limits can apply | v0.0.3 |
| `cooperative` | The provider reports its session and activity, and can be asked to checkpoint and resume. Can be combined with a managed start | v0.0.2 for reports, v0.0.5 for the rest |

A discovered run cannot become managed later ([ADR 0003](../adr/0003-management-starts-at-launch.md)).

## Phase of a run

```text
            ┌──────────── v0.0.2 ───────────┐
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
| `running` | `idle` | The provider reports that a turn ended | It also reports no background work | v0.0.2 |
| `idle` | `running` | The provider reports a new turn | None | v0.0.2 |
| `idle` | `suspended` | Freeze | Managed, the platform supports it, policy allows it, the user agreed | v0.0.4 |
| `suspended` | `idle` | Thaw | None. Thawing is always allowed | v0.0.4 |
| `idle` | `checkpointing` | Policy or user | Cooperative, and the integration declares `checkpoint` | v0.0.5 |
| `checkpointing` | `idle` | The checkpoint failed, or was only a backup | None | v0.0.5 |
| `checkpointing` | `exited` | The process was stopped | The checkpoint was verified first | v0.0.5 |

Any other change is an error in MOSAIC and is rejected. `exited` is final, in memory and in the database: a late write
cannot reopen a run.

Three rules hold in every version:

1. **Idle is reported, never guessed.** Low CPU is not idle: an agent that waits for a model looks the same
   as one that waits for you.
2. **Suspended does not mean cheap.** A frozen agent keeps its memory until the kernel reclaims it.
3. **Exit is observed.** MOSAIC reads the process table. It does not assume that a signal worked.

## Outcome of an exited run

| Outcome | Meaning | Since |
| --- | --- | --- |
| `unknown` | MOSAIC did not start the process, so the system does not tell it the exit code | v0.0.1 |
| `completed`, `failed` | From the exit code of a managed run, or from the provider | v0.0.3 |

## Times

A scan happens every few seconds, so an exit is not seen when it happens. `exited_at` is when MOSAIC
noticed. The process ended between `last_seen_at` and `exited_at`. The gap is one scan interval, or longer
if the daemon was not running. In that case the event says so.

A run that is still there after a restart of the daemon goes on under the same ID and is not announced again.

## Leftovers

If the root process exits and other processes of the run are alive, the run is `exited` and still listed, with a
process count above zero, until they are gone. This memory is easy to miss, because nothing on screen owns it. MOSAIC
can name its agent only because [ownership is remembered](#ownership).

v0.0.1 only reports leftovers. Ending them will need an explicit command from the user, and an agent that MOSAIC started
(v0.0.5).
