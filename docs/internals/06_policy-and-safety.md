# Policy and safety

**v0.0.1 has no policy and changes no agent.** This page says what has to be true before that changes, and what the
systems really do when it does. Limits arrive with v0.0.3 and decisions with v0.0.4 ([roadmap](../roadmap.md)).

## Three kinds of operation

| Kind | What it may do | In v0.0.1 |
| --- | --- | --- |
| Observational | Read, and record what was read | Everything that has to do with agents |
| Advisory | Explain the evidence and propose an action | Nothing |
| Mutating | Change a process, after the user agreed | Only starting and stopping MOSAIC's own daemon |

The three stay separate in the code. `discover` and `doctor` use the same readers as the daemon, so a reader that also
acts would turn a question into an action.

## Before MOSAIC may change an agent

Every such operation needs consent, an audit event, an entry in SECURITY.md, and a test that proves it cannot reach a
process outside its target ([AGENTS.md](../../AGENTS.md#hard-rules)). The design adds:

- **Limits and freezing need a managed run.** The cgroup or the job has to exist before the agent does
  ([ADR 0003](../adr/0003-management-starts-at-launch.md)), so an agent that was discovered can never be limited or
  frozen. Hibernation needs a [cooperative](04_workload-lifecycle.md#level-of-a-run) one.
- **A name is not proof.** Anything can call itself `claude` ([ADR 0009](../adr/0009-discovery-by-program-name.md)). The
  target is an [identity](04_workload-lifecycle.md#process-identity), checked again immediately before the action.
- **There is always a way back.** Thawing has no condition, for example. Whatever can fail must fail before the
  disruptive step.
- **A crash of the daemon never ends an agent.** So nothing that holds an agent may depend on the life of the daemon.

**Open: how is consent proven?** An agent runs as the same user, so it can call
[every endpoint of the daemon](09_security.md#the-boundary-is-the-user-account). A request alone does not show that a
person agreed. This needs an answer before the first endpoint that changes an agent. The candidate: the system names the
process at the other end of the connection (`SO_PEERCRED`, `GetNamedPipeClientProcessId`), and a request from inside an
agent is refused. That stops an agent that helps itself. It is no protection against a program that hides.

## How a policy decides

A policy is a pure function from measurements to decisions, with hysteresis. The same input gives the same decision,
every decision is in the audit log with its reason, and acting needs an explicit setting after a dry run. A model never
decides.

The measurements do not say everything that a rule would like to know:

- **Nobody knows from outside whether an agent is idle.** The provider reports it, and even then an idle signal is
  [information, not permission](03_agent-integrations.md#rules-for-every-integration).
- **Pressure names no agent.** It belongs to [the machine](02_resource-observation.md#the-machine).
- **CPU on Windows is a lower bound.** "Below 5%" is never evidence there that an agent is quiet.
- **`null` is unknown, not zero.** A rule that compares it with a limit has nothing to compare.

## What acting really does

The same word has different effects on the two systems ([ADR 0004](../adr/0004-capabilities-carry-semantics.md)). A
limit that a machine cannot provide is refused with the reason, never replaced by a similar one.

### Linux: cgroups

- `memory.high` throttles and reclaims. It never invokes the OOM killer, and the kernel documents it for use where
  "an external process monitors the limited cgroup". Without swap it can stall every process of the group and never
  reach a kill.
- `memory.max` invokes the OOM killer inside the cgroup. `memory.events` counts the kills and does not name the victim.
- **Moving a process to another cgroup does not move its memory.** Pages stay charged to the cgroup that first
  touched them, and the kernel discourages migration as a way to apply limits.
- `cgroup.freeze` stops execution. It releases no memory.
- `memory.reclaim` asks for reclaim, and may return `EAGAIN` or reclaim too much. MOSAIC may write to it only in a group
  that it created itself, below a scope with `Delegate=yes`. So this has to be decided when the scope is created.
- **One killed process can end the whole agent.** After an OOM kill systemd stops the rest of the scope, unless
  `OOMPolicy=continue` is set or the scope is delegated. `stop` is the default (**measured**, systemd 259).
- **A scope does not know how its agent ended.** systemd keeps no exit code for it. Who started the agent has to wait
  for it.
- Freezing goes through systemd too: `systemctl --user freeze` and `thaw`.

Who may write to which cgroup is in [resource observation](02_resource-observation.md#cgroups).

### Windows: jobs

- Assigning a process to a job **cannot be undone**. Its children join automatically unless breakaway is allowed.
  Processes created through WMI do not join.
- `JOB_OBJECT_LIMIT_JOB_MEMORY` limits **committed** memory. At the limit an allocation *fails*. The system neither
  throttles nor kills the process. Nothing corresponds to `memory.high`.
- Memory that was allocated before the assignment is not examined. `PROC_THREAD_ATTRIBUTE_JOB_LIST` creates a process
  inside its job, so there is no moment before.
- **A job can only be changed by a program that has it open,** and only one with a name can be opened again.
- A job also counts the processor time of processes that have ended.
- A job can report that a limit was crossed, without enforcing it: `JobHighMemoryLimit`.
- `KILL_ON_JOB_CLOSE` ends every process when the last handle closes. A daemon that held such a job and crashed would
  take its agents with it.
- No documented function suspends a whole job, so MOSAIC reports freezing as unsupported.
- `EmptyWorkingSet` moves memory out and needs `PROCESS_SET_QUOTA`. The [hard rules](../../AGENTS.md#hard-rules) allow
  `PROCESS_QUERY_LIMITED_INFORMATION` only.

## Sources

- Kernel: [cgroup v2](https://docs.kernel.org/admin-guide/cgroup-v2.html)
- systemd: [scopes](https://www.freedesktop.org/software/systemd/man/latest/systemd.scope.html),
  [delegation](https://systemd.io/CGROUP_DELEGATION/)
- Windows: [Job objects](https://learn.microsoft.com/windows/win32/procthread/job-objects),
  [nested jobs](https://learn.microsoft.com/windows/win32/procthread/nested-jobs),
  [job notifications](https://learn.microsoft.com/windows/win32/api/winnt/ns-winnt-jobobject_notification_limit_information_2),
  [EmptyWorkingSet](https://learn.microsoft.com/windows/win32/api/psapi/nf-psapi-emptyworkingset)
- The source code of [T3 Code](https://github.com/pingdotgg/t3code), which runs every agent in a systemd scope: soft
  limits without swap, machine pressure, and anti-cheat software
