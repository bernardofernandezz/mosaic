# Glossary

Code, output and documents use these words, and only with these meanings. How the things behind them behave is in the
documents that the tables link to.

## Agents and their work

| Term | Meaning |
| --- | --- |
| Agent | A program that works autonomously on a task, with every process it started |
| Integration | What MOSAIC knows about [one kind of agent](03_agent-integrations.md): names, level, features |
| Provider | Who makes the agent, and owns its data |
| Run | One agent process tree, [from start to exit](04_workload-lifecycle.md#runs-and-sessions). Has an agent ID |
| Session | The provider's conversation. Can span several runs |
| Level | How closely MOSAIC may work with a run: `observable`, `managed` or `cooperative` |
| Phase | Where a run stands, such as `running` or `exited` |
| Nested agent | An agent below another agent. It is a run of its own |
| Leftover | A process that is still alive after its agent exited |

## Measuring

| Term | Meaning |
| --- | --- |
| Measure | One way to count memory: resident, proportional, private, commit, swap, cgroup |
| Capability | Something the machine can do, with its exact effect |
| Pressure | Time that work was delayed because a resource was short |
| Scan | One look at the process table |
| Sample | What one agent used at one moment, as stored in the database |

## Stopping and resuming

These words are easy to confuse. v0.0.1 does none of this. The [roadmap](../roadmap.md) says which version does.

| Word | What happens | Memory |
| --- | --- | --- |
| Pause | The agent is asked to take no new turn. Its processes keep running | Unchanged |
| Freeze | The system stops scheduling the processes. Network peers may give up in the meantime | **Unchanged** |
| Reclaim | The kernel drops file cache and moves cold pages to swap | Less in RAM, more in swap |
| Checkpoint | What is needed to continue later is saved and verified | Unchanged |
| Termination | The processes end | Returned |
| Session persistence | The provider keeps the conversation on disk. This is not MOSAIC's data | Unchanged |
| Session restoration | A **new** process loads a persisted session | Used again |
| Hibernation | A sequence: [checkpoint, verify, terminate, and restore later](05_checkpointing.md) | Returned until the restoration |

## The words of AGENTS.md

[AGENTS.md](../../AGENTS.md#terminology) describes MOSAIC in general words. Code and output use narrower ones.

| In AGENTS.md | In code and output |
| --- | --- |
| Workload | A run. MOSAIC tracks no other kind |
| Adapter | `internal/platform` for the operating system, an integration for an agent. No type is called adapter |
| Hibernation | Always ends the process. Stopping it without ending it is *freeze* |
| Policy | Nothing yet. See [policy and safety](06_policy-and-safety.md) |
