# Roadmap

Order matters more than dates, so there are no dates. A version is released when its exit criteria are met and
measured, not when its features compile.

[Every release takes the next number](operations/02_release.md). A release with only fixes does too, and then the planned
versions below move up by one.

## Scope

This is an allow-list. Something that is not here needs a [decision record](adr/README.md) before it needs code.

| In scope | Since |
| --- | --- |
| Finding agents and measuring what they use | v0.0.1 |
| Retention for data that MOSAIC created | v0.0.1 |
| Knowing the session and activity of an agent, from documented provider interfaces | v0.0.2 |
| Starting agents inside limits | v0.0.3 |
| Deciding when an agent may start, wait or be suspended, by rules that can be read and audited | v0.0.4 |
| Ending an agent and bringing its session back | v0.0.5 |

| Out of scope | Reason |
| --- | --- |
| Running or prompting agents, choosing models | Agents do that |
| Decisions made by a model | They cannot be predicted or audited |
| Saving and restoring the memory of arbitrary processes | Not possible reliably on either system |
| Deleting provider data | It belongs to the provider and to you |
| Freeing memory of programs that are not agents | MOSAIC does not manage your machine |
| Cloud service, accounts, telemetry | Local first |

Coordinating several machines is a long-term goal. Nothing in the code prepares for it, except that the core never
assumes that a process table is its own.

## v0.0.1: observe

Reliable observation and diagnostics on Linux and Windows. Nothing is ever modified.

- [x] Platform and capability detection on Linux, WSL2 and Windows
- [x] Discovery of Claude Code, Codex, OpenCode and agents from the configuration
- [x] Run identity that survives PID reuse, nested agents, orphans and leftovers
- [x] Memory, CPU, host and pressure measurement
- [x] Daemon with private local API, SQLite history, retention, audit log
- [x] Command line with JSON output, live monitor, diagnostics
- [x] Stress Lab: baseline, and the cost of the daemon itself
- [x] Validation on WSL2 and on Windows
- [x] Validation on Linux outside WSL2, by CI on Ubuntu. A release waits for the same tests

## v0.0.2: know the session

The provider says which session a run belongs to and whether it is working or waiting.

- `mosaic hook` as a command hook for Claude Code and Codex
- A TypeScript plugin for OpenCode, with strict types and validation of every event
- A documented local endpoint, so custom agents can report the same
- Phases `running` and `idle`, with background work taken into account

**Exit criteria.** The link between session and process is proven on both systems, not inferred. A provider that sends
garbage cannot disturb the daemon. Uninstalling an integration leaves the provider as it was.

**Open question.** Is the parent of a hook process always the agent? If not, a session needs another link.

## v0.0.3: start inside limits

- `mosaic run -- claude`: a systemd scope on Linux, a job on Windows, the terminal stays attached
- `mosaic budget set`: soft and hard memory limits, CPU, number of processes
- Limits that a machine cannot provide are refused with the reason
- Stress Lab with the modes `limited` and `managed`

**Exit criteria.** A runaway agent cannot take the machine down, shown by a reproducible workload on both systems. A
crash of the daemon never ends an agent. Behaviour at the limit is documented per system.

**Open question.** What do agents do on Windows when an allocation fails? A crash is likely.

## v0.0.4: decide

- A policy engine: a pure function from measurements to decisions, with hysteresis
- Admission: a new agent waits while memory is short
- Freeze and reclaim for idle managed agents, where that is measurably useful
- `mosaic policy status` explains the current decision and the values behind it
- Dry run first. Acting needs an explicit setting

**Exit criteria.** The same input always gives the same decision. Every decision is in the audit log with its reason. No
oscillation in an eight-hour run.

**Open question.** Does freeze plus reclaim return useful memory without breaking network connections?

## v0.0.5: hibernate and restore

- Checkpoint metadata with atomic writes and checksums
- Stop an idle cooperative agent after its session is confirmed on disk, and resume it later
- Recovery cost shown before the action: time, tokens, lost background work

**Exit criteria.** No session is lost when the daemon, the agent or the machine crashes at any point of the sequence.
Resume latency is measured.

**Open question.** Who owns the terminal of an interactive agent after a restore? Headless agents come first.

## v1.0.0: stable

The local API, the JSON output and the configuration are stable and versioned.

## Later, not planned

Dashboard. Public SDK. Service installation on Windows. macOS. Several machines. Each one needs a user who asks for it
and a decision record.

## Risks

| Risk | Consequence | Mitigation |
| --- | --- | --- |
| A provider renames its executable | Its agents are no longer found | Integrations are data. `[[agents]]` fixes it without a release |
| Reading PSS is slow for very large processes | The daemon costs too much | Agent processes only, scan time is reported, the interval is configurable |
| Microsoft changes the undocumented command-line query | Script-based agents are missed on Windows | Matching falls back to the program name |
| Windows commit limits crash agents instead of slowing them | v0.0.3 limits are dangerous | Measured in the Stress Lab before the feature is released |
| Provider hooks change | v0.0.2 signals break | Declared features per integration, tolerant decoding |
