# Checkpointing

**Nothing on this page is built.** Checkpoints arrive with [v0.4.0](../roadmap.md#v040-hibernate-and-restore), and no
integration declares `checkpoint` or `resume` today. The decisions are here because earlier versions must not make them
impossible.

## What a checkpoint is

A checkpoint is what is needed to continue a session later, saved and verified. It is not a copy of memory. MOSAIC
cannot restore the memory of an arbitrary process and never will claim to. The conversation stays with the provider, who
owns it, and MOSAIC keeps metadata about it.

Hibernation is a sequence: checkpoint, verify, terminate, and restore later. After a restoration, background commands
and subagents that were running are gone, and the provider may charge for reading the conversation again. The user sees
that cost before the action, not after it.

A restored session is a **new run**, with a new process and a new agent ID. So hibernation is a statement about a
session. The run before it has simply exited ([ADR 0007](../adr/0007-lifecycle-axes.md)).

## When a checkpoint counts

- **The provider confirmed it.** A command that returned, or a file that exists, proves nothing. MOSAIC cannot look for
  itself, because the storage formats of all three providers are
  [internal or undocumented](03_agent-integrations.md#what-the-providers-offer) and are never parsed. That is why
  checkpointing needs a `cooperative` agent.
- **Verified first, stopped second.** A run leaves `checkpointing` for `exited` only after the verification. If it
  fails, the agent goes on as before.
- **The last good one stays** until its replacement is verified.
- **Compatibility is checked before a restore changes anything.** The provider may have been updated in between.

The full list of preconditions is in [AGENTS.md](../../AGENTS.md#checkpointing-and-hibernation).

## Where it is stored

Checkpoints and artifacts will be files next to the database, with checksums stored in it.

- **Metadata needs a full sync.** The database runs with `synchronous=NORMAL`, which can lose the last transactions on
  power loss ([ADR 0006](../adr/0006-sqlite-without-cgo.md)). For a sample that is the right trade. Here it would leave
  a stopped agent whose checkpoint nobody knows.
- **It belongs to the session, not to the run.** Retention deletes old runs, and every row that refers to them with
  `ON DELETE CASCADE` goes with them, as samples do. A checkpoint that is attached to a run in that way would disappear
  after the retention age.
- **It is never deleted automatically.** It is [critical data](07_persistence.md#data-classes).
- **It is sensitive user data.** It stays inside the private state directory, and its metadata holds no secrets.

## State of a session

| State | Meaning |
| --- | --- |
| `live` | A run is using it |
| `hibernated` | No run, and a verified checkpoint exists |
| `restoring` | A new run was started and the provider has not confirmed the session yet |
| `archived` | Kept as metadata only, by retention policy or by the user |

`restoring` leads to `live` only after the provider confirmed the session. If it does not, the session goes
back to `hibernated` and the error is shown. The checkpoint is kept in both cases.
