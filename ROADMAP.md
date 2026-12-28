# Roadmap

Order matters more than dates, so there are no dates. A version is released when its exit criteria are met
and measured, not when its features compile.

## v0.0.1: observe

Reliable observation and diagnostics on Linux and Windows. Nothing is ever modified.

- [x] Research, architecture, documentation, `CLAUDE.md`
- [x] Platform and capability detection on Linux, WSL2 and Windows
- [x] Discovery of Claude Code, Codex, OpenCode and agents from the configuration
- [x] Run identity that survives PID reuse, nested agents, orphans and leftovers
- [x] Memory, CPU, host and pressure measurement
- [x] Daemon with private local API, SQLite history, retention, audit log
- [x] Command line with JSON output, live monitor, diagnostics
- [x] Stress Lab: baseline, and the cost of the daemon itself
- [x] Validation on WSL2 and on Windows
- [ ] Validation on Linux outside WSL2. The first run of CI does it, and a release waits for the same tests

## v0.1.0: know the session

The provider says which session a run belongs to and whether it is working or waiting.

- `mosaic hook` as a command hook for Claude Code and Codex
- A TypeScript plugin for OpenCode, with strict types and validation of every event
- A documented local endpoint, so custom agents can report the same
- Phases `running` and `idle`, with background work taken into account

**Exit criteria.** The link between session and process is proven on both systems, not inferred. A provider
that sends garbage cannot disturb the daemon. Uninstalling an integration leaves the provider as it was.

**Open question.** Is the parent of a hook process always the agent? If not, a session needs another link.

## v0.2.0: start inside limits

- `mosaic run -- claude`: a systemd scope on Linux, a job on Windows, the terminal stays attached
- `mosaic budget set`: soft and hard memory limits, CPU, number of processes
- Limits that a machine cannot provide are refused with the reason
- Stress Lab modes B (system limits) and C (MOSAIC)

**Exit criteria.** A runaway agent cannot take the machine down, shown by a reproducible workload on both
systems. A crash of the daemon never ends an agent. Behaviour at the limit is documented per system.

**Open question.** What do agents do on Windows when an allocation fails?

## v0.3.0: decide

- A policy engine: a pure function from measurements to decisions, with hysteresis
- Admission: a new agent waits while memory is short
- Freeze and reclaim for idle managed agents, where that is measurably useful
- `mosaic policy status` explains the current decision and the values behind it
- Dry run first. Acting needs an explicit setting

**Exit criteria.** The same input always gives the same decision. Every decision is in the audit log with its
reason. No oscillation in an eight-hour run.

**Open question.** Does freeze plus reclaim return useful memory without breaking network connections?

## v0.4.0: hibernate and restore

- Checkpoint metadata with atomic writes and checksums
- Stop an idle cooperative agent after its session is confirmed on disk, and resume it later
- Recovery cost shown before the action: time, tokens, lost background work

**Exit criteria.** No session is lost when the daemon, the agent or the machine crashes at any point of the
sequence. Resume latency is measured.

**Open question.** Who owns the terminal of an interactive agent after a restore? Headless agents come first.

## Later, not planned

Dashboard. Public SDK. Service installation on Windows. macOS. Several machines. Each one needs a user who
asks for it and a decision record.

## v1.0.0

The local API, the JSON output and the configuration are stable and versioned.
