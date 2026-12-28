# Project

**MOSAIC**: Memory Orchestration and Scheduling for Autonomous Intelligent Computing.

## Problem

A developer who runs several coding agents at once loses track of what they cost. Each agent brings a
runtime, language servers, MCP servers, compilers and test runners. Some of those outlive the agent.
Transcripts and caches grow without limit. The machine starts to swap, and nothing on it can say which
agent is responsible or what is safe to stop.

A task manager does not answer that. It knows processes, not agents: it cannot say that 40 of them belong
to one session, that this session finished an hour ago, or that stopping it loses nothing.

## What MOSAIC is

Infrastructure that knows both halves:

1. **Physical**: memory, CPU, processes, storage and pressure.
2. **Logical**: which agent, which project, which session, what it is doing, and what it would take to
   bring it back.

It is not a memory cleaner, a process monitor or a dashboard. Observation is the first release because every
later decision depends on correct numbers.

## Who it is for

Developers who run several coding agents on their own machine, people who build agents, and researchers who
need reproducible resource numbers. One person, one machine, no account.

## Scope

This is an allow-list. Something that is not here needs a decision record before it needs code.

| In scope | Since |
| --- | --- |
| Finding agents and measuring what they use | v0.0.1 |
| Knowing the session and activity of an agent, from documented provider interfaces | v0.1.0 |
| Starting agents inside limits | v0.2.0 |
| Deciding when an agent may start, wait or be suspended, by rules that can be read and audited | v0.3.0 |
| Ending an agent and bringing its session back | v0.4.0 |
| Retention for data that MOSAIC created | v0.0.1 |

| Out of scope | Reason |
| --- | --- |
| Running or prompting agents, choosing models | Agents do that |
| Decisions made by a model | They cannot be predicted or audited |
| Saving and restoring the memory of arbitrary processes | Not possible reliably on either system |
| Deleting provider data | It belongs to the provider and to you |
| Freeing memory of programs that are not agents | MOSAIC does not manage your machine |
| Cloud service, accounts, telemetry | Local first |

Coordinating several machines is a long-term goal. Nothing in the code prepares for it, except that the core
never assumes that a process table is its own.

## Principles

Correct before fast. Explicit before clever. Reported before assumed. Small before general. When two of them
conflict, the earlier one wins.

## Data classes

Every file or record that MOSAIC touches belongs to one class, and clean-up must respect it.

| Class | Example | MOSAIC may |
| --- | --- | --- |
| Ephemeral and reconstructible | Resource samples | Delete by retention |
| Persistent but replaceable | Finished runs, the audit log | Delete by retention, after the retention age |
| Critical and recoverable | Checkpoints (v0.4.0), a damaged database | Never delete automatically |
| Provider-managed | Transcripts, sessions, caches of an agent | Measure only |

Data that fits no class is treated as critical.

## Vocabulary

| Term | Meaning |
| --- | --- |
| Agent | A program that works autonomously on a task, with every process it started |
| Integration | What MOSAIC knows about one kind of agent: names, level, features |
| Run | One agent process tree, from start to exit. Has an agent ID |
| Session | The provider's conversation. Can span several runs |
| Leftover | A process that is still alive after its agent exited |
| Measure | One way to count memory: resident, proportional, private, commit, swap, cgroup |
| Capability | Something the machine can do, with its exact effect |
| Pressure | Time that work was delayed because a resource was short |
