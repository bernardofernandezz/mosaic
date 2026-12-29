# Glossary

Code, output and documents use these words, and only with these meanings.

| Term | Meaning |
| --- | --- |
| Agent | A program that works autonomously on a task, with every process it started |
| Integration | What MOSAIC knows about one kind of agent: names, level, features |
| Provider | Who makes the agent, and owns its data |
| Run | One agent process tree, from start to exit. Has an agent ID |
| Session | The provider's conversation. Can span several runs |
| Leftover | A process that is still alive after its agent exited |
| Measure | One way to count memory: resident, proportional, private, commit, swap, cgroup |
| Capability | Something the machine can do, with its exact effect |
| Pressure | Time that work was delayed because a resource was short |
| Scan | One look at the process table |
| Sample | What one agent used at one moment, as stored in the database |

[Lifecycle](lifecycle.md#words-that-are-easy-to-confuse) explains the words for stopping and resuming: pause, freeze,
reclaim, checkpoint, termination, restoration.

## Data classes

Every file or record that MOSAIC touches belongs to one class, and clean-up must respect it.

| Class | Example | MOSAIC may |
| --- | --- | --- |
| Ephemeral and reconstructible | Resource samples | Delete by retention |
| Persistent but replaceable | Finished runs, the audit log | Delete by retention, after the retention age |
| Critical and recoverable | Checkpoints (v0.4.0), a damaged database | Never delete automatically |
| Provider-managed | Transcripts, sessions, caches of an agent | Measure only |

Data that fits no class is treated as critical.
