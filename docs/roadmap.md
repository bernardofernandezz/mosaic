# Roadmap

MOSAIC learns to watch first, then to limit, then to decide, and only then to end anything. Each step needs the one
before it: a limit needs a process that is known for certain, a decision needs a limit, and nothing may be ended before
its session is known to be safe.

Order matters more than dates, so there are no dates. A version is released when its exit criteria are met and measured,
not when its features compile. [Every release takes the next number](operations/release.md). A release with only fixes
does too, and then the planned versions below move up by one.

Every version says what you can do with it, what it delivers, what has to be proven before its release, and what nobody
knows yet. An open question is answered before the code that depends on it is written. A box is ticked when the item is
on `main` with its tests and documents. The website draws the same plan [as a
map](https://bernardofernandezz.github.io/mosaic/roadmap).

## At a glance

| Version | State | New commands | New settings | Capabilities that MOSAIC starts to use |
| --- | --- | --- | --- | --- |
| [v0.0.1](#v001-observe) | Released 2026-12-29 | `discover`, `doctor`, `daemon`, `agents`, `monitor`, `events`, `storage` | Interval, retention, your own agents | Everything that measures |
| [v0.0.2](#v002-know-the-session) | Next | `hook` | None | None |
| [v0.0.3](#v003-start-inside-limits) | Planned | `run`, `budget` | Limits for new agents | `limit.memory.soft`, `limit.memory.hard`, `limit.cpu`, `limit.processes` |
| [v0.0.4](#v004-decide) | Planned | `policy`, and one to freeze and thaw | Thresholds, and a switch for acting | `freeze`, `reclaim` |
| [v0.0.5](#v005-hibernate-and-restore) | Planned | To hibernate, restore and end leftovers | None | `terminate.group` |
| [v1.0.0](#v100-stable) | Planned | None | None | None |

## Scope

This is an allow-list. Something that is not here needs a [decision record](adr/README.md) before it needs code.

| In scope | Since | What it may do to an agent |
| --- | --- | --- |
| Finding agents and measuring what they use | v0.0.1 | Nothing |
| Retention for data that MOSAIC created | v0.0.1 | Nothing |
| Knowing the session and activity of an agent, from documented provider interfaces | v0.0.2 | Nothing. The agent runs a hook, if you installed it |
| Starting agents inside limits | v0.0.3 | At a limit that you set: slow it down, end one of its processes, or refuse it memory |
| Deciding when an agent may start, wait or be suspended, by rules that can be read and audited | v0.0.4 | Let it wait before it starts, or freeze it while it is idle, if you switched that on |
| Ending an agent and bringing its session back | v0.0.5 | End it, after its session was confirmed and you agreed |
| Ending what an agent left behind, if MOSAIC started that agent | v0.0.5 | End these processes, on your command |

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

You see what every agent uses and what it left behind, on Linux, WSL2 and Windows. Nothing is ever changed.

### Find every process

- [x] **Three agents, and your own.** Claude Code, Codex and OpenCode without any setup, others from the configuration.
- [x] **One agent, all its processes.** The identity of a run survives PID reuse. Nested agents, orphans and leftovers
  belong to the right one.
- [x] **What the machine can do.** Platform and capabilities are asked for, never assumed.

### Measure what it uses

- [x] **Memory and CPU.** Per agent, each measure under its own name.
- [x] **The machine.** Its memory, its CPU, and pressure where the system reports it.

### Remember it

- [x] **A daemon.** In the background, with a private local API.
- [x] **History.** In SQLite, with limits for age and size.
- [x] **An audit log.** What MOSAIC noticed, and what it did itself.

### Show it to people and scripts

- [x] **Commands for people and scripts.** Every result also as JSON, with documented exit codes.
- [x] **Live view and diagnostics.** `mosaic monitor` and `mosaic doctor`.

### Exit criteria

- [x] It works on WSL2 and on Windows.
- [x] It works on Linux outside WSL2, tested by CI on Ubuntu. A release waits for the same tests.
- [x] The [Stress Lab](../benchmarks/README.md) measures the baseline, and what the daemon itself costs.

## v0.0.2: know the session

You see which session an agent works on, and whether it works, waits for you or is done. The provider reports it, and
MOSAIC never guesses. No agent is changed.

### Hear it from the provider

- [ ] **`mosaic hook`.** A command hook for Claude Code and Codex. It takes the session ID, what happened, and whether
  background work goes on. Everything else is dropped before anything leaves the hook, because these events also carry
  prompts and answers.
- [ ] **A plugin for OpenCode.** In TypeScript, with strict types and validation of every event.
- [ ] **An endpoint for your own agents.** The same report over the local API, documented, so that any agent can send
  it.
- [ ] **Installed by the provider's own command.** MOSAIC prints that command and never edits a file of a provider. The
  provider removes it in the same way.

### Connect it to the process

- [ ] **Proof instead of a claim.** The system tells the daemon which process sent a report. The rules of
  [ownership](internals/04_workload-lifecycle.md#ownership) lead from there to the agent. What a report says about its
  own process does not count.
- [ ] **Sessions in the database.** One run can have several sessions, because `/clear` starts a new one, and one server
  can run the sessions of many windows. This is the first change of the schema, so upgrading is tested here for the
  first time.

### Show who waits for you

- [ ] **Running or idle.** In `agents list`, `agents inspect`, `monitor` and the JSON, with the time since the last
  change. An agent whose turn ended is not idle while a background command still runs.
- [ ] **Waiting for you.** An agent that needs a permission or an answer says so in the list.
- [ ] **Unknown stays unknown.** Without a report there is no claim. A report that was sent while the daemon was down is
  lost, and nothing is made up for it.
- [ ] **Connected or not.** `mosaic doctor` says for each kind of agent whether it reports, and when it last did.

### Easier to start

- [x] **Install scripts.** For Linux, WSL2 and Windows. They check the checksum and need no root.
- [x] **ARM64.** Programs for Linux and Windows. CI runs all tests natively on both.
- [x] **Tests with the real agents.** Claude Code, Codex and OpenCode, on WSL2 and Windows.

### Exit criteria

- [ ] The link between session and process is proven on both systems, not inferred.
- [ ] A provider that sends garbage cannot disturb the daemon.
- [ ] Uninstalling an integration leaves the provider as it was.
- [ ] No prompt, answer or command from a report reaches the database, the log or the API. A test searches for them.
- [ ] What a hook costs the agent is measured and published. It never blocks a turn, not even while the daemon is down.
- [ ] A database of v0.0.1 is upgraded without losing anything.

### Open questions

- **Is the parent of a hook process always the agent?** It does not have to be, if the system names the sender. That has
  to be tried with each agent on both systems, also with a server that many windows share.
- **Hooks or `claude agents --json`?** A hook reports at once, and you have to install it. The command needs no
  installation, names the process, and also knows the sessions that are open already. But [each question starts a
  program](internals/03_agent-integrations.md#sessions-and-activity), and MOSAIC starts none of a provider today. The
  hook leads until a decision record says otherwise.
- **Is an agent that waits for a permission idle?** Its turn is not over, and ending it there would lose the turn. A
  reason next to the phase may be enough.
- **Which OpenCode?** A plugin for version 1 does not run in version 2, and both are in use.

## v0.0.3: start inside limits

An agent that you start with `mosaic run` cannot take the machine down. Agents that you start in another way [stay as
they are](adr/0003-management-starts-at-launch.md).

### Start with one command

- [ ] **`mosaic run -- claude`.** In a systemd scope on Linux, in a job on Windows. The terminal stays attached and the
  exit code comes back, so for the first time a run ends as `completed` or `failed`.
- [ ] **Nothing more to type.** A documented alias for each shell starts `claude` inside its limits.
- [ ] **All of its work stays inside.** Agents can hand work to [a process that all windows
  share](internals/03_agent-integrations.md#work-outside-of-the-window). A limit on the window would then limit nothing.
  `mosaic run` starts the agent without that process, or says that it cannot. An agent that starts another one cannot
  leave its own limits in this way.
- [ ] **Nothing depends on the daemon.** The limits belong to the scope or the job. The daemon can stop, crash or be
  updated while the agent works.

### Limit memory, CPU and processes

- [ ] **`mosaic budget set`.** Soft and hard memory limits, CPU, and the number of processes, for an agent that runs.
- [ ] **Limits from the start.** As flags of `mosaic run`, or as defaults in the configuration. Without them the agent
  is only grouped and measured.
- [ ] **Refused, not replaced.** A limit that the machine cannot provide is refused with the reason. So is every limit
  for an agent that MOSAIC did not start.
- [ ] **One compiler dies, not the agent.** At the hard limit Linux ends one process of the group. systemd then ends all
  the others, [unless it is told not to](internals/06_policy-and-safety.md#linux-cgroups).

### See the limit coming

- [ ] **How close it is.** `agents list` and `agents inspect` show the use next to the limit, in the measure that the
  limit counts.
- [ ] **What happened there.** An event says which limit was reached, when and how often. The system does not say which
  process it hit.
- [ ] **Exact CPU on Windows.** A job also counts the processes that have ended. For these agents the lower bound
  becomes a real number.

### Stay in charge

- [ ] **Your consent, not the agent's.** An agent runs as you and can send every request that you can send. A request
  from inside an agent is refused, so no agent raises its own limit.
- [ ] **Listed and recorded.** What can change an agent is in [SECURITY.md](../SECURITY.md) before it is released, and
  every use of it is in the audit log.

### Exit criteria

- [ ] A runaway agent cannot take the machine down, shown by a reproducible workload on both systems.
- [ ] A crash of the daemon never ends an agent.
- [ ] The behaviour at the limit is documented per system.
- [ ] Claude Code, Codex and OpenCode behave the same with and without `mosaic run`: terminal, keys, exit code.
- [ ] A test proves that a limit cannot reach a process outside of its agent.
- [ ] The Stress Lab has the modes `limited` and `managed`. Their results are published, also if they are worse.

### Open questions

- **What do agents do on Windows when an allocation fails?** A crash is likely. The real agents are measured before a
  hard limit is offered there. A job can also only report that a limit was crossed, which may be the better start.
- **How is consent proven?** The system names the sender of a request, as it does for a hook. That stops an agent that
  helps itself. It does not stop a program that hides, and nothing can as long as it runs as you.
- **How does all work stay inside?** Codex and OpenCode have a flag for it. MOSAIC can add it, or ask you to. Claude
  Code has none for its background sessions, and where they end up has to be measured.
- **Who holds the job on Windows?** Only a program that has it open can change it. No agent may depend on the daemon, so
  `mosaic run` is the candidate.

## v0.0.4: decide

When memory is short, MOSAIC says what it would do and why. It does it only if you switched that on.

### Rules that you can read

- [ ] **A policy engine.** A pure function from measurements to decisions, with hysteresis. Every rule can be tested
  without an operating system.
- [ ] **Numbers, not a language.** The configuration has thresholds and one switch: off, dry run or act.
- [ ] **Unknown decides nothing.** A value that was not measured never leads to an action. Neither does an agent whose
  activity is unknown.

### Wait, freeze, reclaim

- [ ] **Admission.** `mosaic run` waits while memory is short. It says what it waits for, and a flag starts the agent
  anyway. The agent has no work to lose yet, so this comes first.
- [ ] **Freeze and thaw.** An idle managed agent stops running and goes on later. On Linux.
- [ ] **Reclaim.** Memory that an idle agent does not touch is moved out, where a measurement shows that it helps. On
  Linux.
- [ ] **Windows waits, and no more.** It documents no way to freeze a group, and moving memory out needs [a right that
  MOSAIC does not ask for](internals/06_policy-and-safety.md#windows-jobs).

### Explain every decision

- [ ] **`mosaic policy status`.** The current decision, the values behind it, and what would change it.
- [ ] **Dry run first.** A rule begins by writing down what it would have done. Acting needs an explicit setting.
- [ ] **Every decision on record.** In the audit log, with its reason and its values.

### Keep a way back

- [ ] **Thaw without conditions.** By a command, at any time, also without a daemon. A daemon that starts and finds a
  frozen agent decides again.
- [ ] **Off means off.** Without the switch nobody waits and nothing stays frozen.

### Exit criteria

- [ ] The same input always gives the same decision.
- [ ] Every decision is in the audit log with its reason.
- [ ] No oscillation in an eight-hour run.
- [ ] No agent stays frozen because the daemon is gone.
- [ ] What freeze and reclaim give back is measured and published. If it is not worth it, they are left out.

### Open questions

- **Does freeze plus reclaim return useful memory without breaking network connections?** Freezing alone returns
  nothing, and without swap only file cache can be reclaimed. Each agent has to be frozen for a minute and for an hour.
- **Is a look every five seconds enough?** Memory can fill up faster. Linux can wake a program when pressure rises, and
  Windows has a signal for low memory.
- **How much memory will a new agent need?** The history knows the peaks of earlier runs. A fixed reserve comes first,
  because it can be explained in one sentence.
- **Does the daemon have to start by itself?** Rules work only while it runs, and after a restart of the machine it does
  not.

## v0.0.5: hibernate and restore

You get the memory of an idle agent back, and continue its session later. Nothing is ended before its session is known
to be safe.

### Save a checkpoint

- [ ] **What it holds.** Metadata with atomic writes and checksums: the session, the version of the provider, the
  project, and what the provider confirmed. The conversation stays with the provider.
- [ ] **Confirmed by the provider.** A file that exists [proves
  nothing](internals/05_checkpointing.md#when-a-checkpoint-counts). If a provider cannot confirm a session, its agent is
  not hibernated.

### End an idle agent

- [ ] **Hibernate an idle agent.** After you saw the price: time, tokens, and the background work that is lost.
- [ ] **The provider's way first.** Claude Code can stop a background session, and a Codex server can unload one. A
  signal is the second choice, and only to a verified process.
- [ ] **End leftovers.** A command for what an agent left behind. Only if MOSAIC started that agent, because then the
  scope or the job proves to whom a process belongs.

### Continue the session

- [ ] **A new run, the same session.** The new run has a new ID. Whether the version of the provider still fits is
  checked before anything changes.
- [ ] **In the same terminal.** `mosaic run` stays there while the agent is gone, still knows how it was started, and
  starts it again. Agents without a terminal come first.
- [ ] **After a restart of the machine.** MOSAIC shows which sessions wait. You start the agent yourself, because a
  command line is never stored.

### Survive a crash

- [ ] **Every step on record before it happens.** With a full sync, so the next start knows what was done and what was
  not.
- [ ] **A failure ends nothing.** If the checkpoint cannot be verified, the agent goes on as before.

### Exit criteria

- [ ] No session is lost when the daemon, the agent or the machine crashes at any point of the sequence.
- [ ] Resume latency is measured.
- [ ] An agent that works, or whose activity is unknown, cannot be hibernated.
- [ ] The price that was shown is compared with the price that was paid.

### Open questions

- **Who owns the terminal of an interactive agent after a restore?** `mosaic run` is the candidate, because it never
  left.
- **Where does the price come from?** Claude Code reports the tokens and the estimated cost of a resume only while it
  resumes. No provider reports them before.
- **What counts as a confirmation?** Codex and OpenCode can be asked for a stored session. For an interactive session of
  Claude Code no documented answer was found yet.
- **What does the provider do by itself?** Claude Code can stop a background session that nobody looked at for an hour.
  MOSAIC must not work against that.

## v1.0.0: stable

No new feature. v1.0.0 is the promise that what exists stays: your scripts, your configuration and your data work with
every 1.x.

### What you can do

- [ ] **See every agent.** What it uses, what it works on, whether it waits for you, and what it left behind. On every
  system.
- [ ] **Limit an agent.** Linux slows it down at the soft limit and ends one of its processes at the hard one. Windows
  has only the hard one, and there an allocation fails.
- [ ] **Let new agents wait.** While memory is short, on every system.
- [ ] **Freeze an idle agent.** On Linux, if v0.0.4 shows that it helps.
- [ ] **End an idle agent and continue its session.** On every system, for each provider that can confirm a session.

### What stays the same

- [ ] **Commands.** Names, flags, exit codes and the keys of `--json`.
- [ ] **The local API.** Documented for everybody, not only for the command line.
- [ ] **The configuration.** Every key keeps its name and its meaning.
- [ ] **Your data.** A database of any earlier version is upgraded in one step.
- [ ] **No surprise.** What will go is announced in a MINOR version, and goes in the next MAJOR one.

### What is proven

- [ ] **Every exit criterion on this page.** Each one is a test in CI, or a measurement that somebody can repeat.
- [ ] **A long run.** The daemon works for a week on both systems. Its memory and its database stay within their limits.
- [ ] **Machines that lack something.** No cgroup v2, no pressure information, no systemd, a locked database. Today [no
  test](internals/10_testing.md#platforms) takes one of them away.
- [ ] **A security review.** Of everything that can change a process.
- [ ] **Published measurements.** Every mode of the Stress Lab, on Windows, on WSL2 and on Linux outside of it.

### What is supported

- [ ] **Systems.** The oldest Linux kernel, systemd and Windows that were tested.
- [ ] **Agents.** The versions of Claude Code, Codex and OpenCode that were tested, and what happens with a newer one.
- [ ] **Fixes.** Which versions get them, and for how long. Until then it is [only the
  latest](../SECURITY.md#reporting-a-vulnerability).

### Exit criteria

- [ ] The version before it changed no command, no key and no setting. So v1.0.0 is a release that was already in use.
- [ ] It was used every day for four weeks, on Linux and on Windows, with rules that act.
- [ ] No known bug can end an agent or lose a session.

### Open questions

- **Who uses the local API besides the command line?** The integrations of v0.0.2 are the first. It is promised only
  after they showed what it lacks.

## Later, not planned

Each of these needs a user who asks for it and a decision record.

- Dashboard
- Public SDK
- Service installation on Windows
- macOS
- Several machines

## Risks

| Risk | Consequence | Mitigation |
| --- | --- | --- |
| A provider renames its executable | Its agents are no longer found | Integrations are data. `[[agents]]` fixes it without a release |
| Reading PSS is slow for very large processes | The daemon costs too much | Agent processes only, scan time is reported, the interval is configurable |
| Microsoft changes the undocumented command-line query | Script-based agents are missed on Windows | Matching falls back to the program name |
| Provider hooks change | v0.0.2 signals break | Declared features per integration, tolerant decoding |
| A provider puts more private data into its events | It could reach MOSAIC | `mosaic hook` has a fixed list of fields and drops the rest |
| A provider moves work into a shared process | v0.0.3 limits the window and not the work | `mosaic run` starts the agent without it, or refuses. Tried again with new versions |
| Windows commit limits crash agents instead of slowing them | v0.0.3 limits are dangerous | Measured in the Stress Lab before the feature is released |
| A provider ends or unloads sessions by itself | v0.0.4 and v0.0.5 work against it | The provider's way comes first, and the state is observed, not assumed |
