# MOSAIC

MOSAIC is a local-first Agent Resource Orchestration Runtime. It
observes and manages the resource consumption of coding agents and the
workloads around them, with the goal of making concurrent agent work
more predictable, efficient, and recoverable.

MOSAIC is intended to sit alongside coding agents rather than replace
them. It should provide a dependable control plane for observing
resource pressure, understanding which workloads are responsible, and
applying explicit resource-management actions when appropriate.

The initial direction is a Go-based daemon with a modular architecture,
Linux resource telemetry and control (including cgroups v2 and PSI where
available), SQLite-backed state, filesystem-based artifacts, and local
interfaces through a CLI, TUI, and API. Initial integrations prioritize
OpenCode, Claude Code, and Codex.

## What makes MOSAIC special?

MOSAIC should make agent-heavy development environments easier to
operate without turning into a heavyweight infrastructure platform.
These are the properties we should protect as the project evolves.

### 1. Local-first and user-controlled

MOSAIC should work on the machine where the agents and workloads run.
Its core functionality must not depend on a hosted control plane, a
proprietary cloud, or an external account.

Resource actions must remain understandable and under the operator's
control. Observation is the default. Destructive or disruptive actions
must never happen silently.

### 2. Resource awareness without guesswork

MOSAIC exists to make resource pressure visible and actionable. Prefer
operating-system signals and measured behavior over guesses, opaque
heuristics, or claims that cannot be validated.

On Linux, cgroups v2 and Pressure Stall Information (PSI) are important
foundations where supported. Treat unavailable kernel features and
platform differences as explicit capability limits, not as reasons to
fake equivalent data.

### 3. Safe orchestration and recoverability

An agent workload is valuable user work. MOSAIC must not casually
interrupt it, discard its state, or assume that a process can be
restarted without consequences.

Checkpointing must precede hibernation when the relevant integration
supports it. If a safe checkpoint cannot be created or verified, MOSAIC
must not pretend that the workload is recoverable.

The default policy is observation, not automatic termination. Any future
policy that can pause, hibernate, resume, or otherwise affect workloads
must have explicit safety conditions, clear status, and a way for the
operator to understand and reverse the action where possible.

### 4. Small, composable, and inspectable

MOSAIC should remain a focused runtime, not become a general-purpose
orchestrator. Prefer a small number of well-defined components and
explicit interfaces over a framework of abstractions.

Keep platform-specific behavior at system boundaries. Keep policy
decisions testable and deterministic wherever possible. Make it easy to
understand why MOSAIC observed a condition or proposed an action.

## A note from Bernardo

I like ambitious ideas, simple systems, and software that feels obvious.
Do not preserve complexity just because it already exists. Do not
introduce machinery because it looks architecturally impressive.
Understand the real constraint, then fight for the smallest model that
makes the correct behavior unsurprising.

Channel both "measure twice, cut once" and "yagni". Fight scope creep.
Try to honor the developer's intent in both a minimal and realistic
fashion.

MOSAIC is being built to solve a concrete systems problem: coding agents
are increasingly capable of running concurrently, but the machine
hosting them is still a finite resource. The project should help
developers understand and manage that reality without requiring them to
become infrastructure operators.

Favor engineering substance over impressive demos. A feature is valuable
when it solves a real operational problem, can be explained precisely,
and behaves safely under failure. Do not add AI, machine learning,
distributed orchestration, dashboards, or complex policy engines merely
because they sound like natural extensions of the project. First
establish whether a deterministic, observable solution is sufficient.

The initial product should be useful on one developer machine. Do not
design around clusters, teams, hosted control planes, or Kubernetes
unless a demonstrated requirement changes that scope. Build the local
runtime well before expanding its boundaries.

Protect user work above all else. A process is not disposable just
because it is an agent. Never terminate, pause, hibernate, or otherwise
interfere with a workload based only on a name or an unverified
assumption. Establish ownership and state first. Prefer observe →
explain → recommend → explicitly authorize → act. If an action can
interrupt work, make its preconditions, consequences, and recovery path
clear.

The rest of this document is meant to help you navigate the codebase and
make changes effectively. Think of these instructions less as "hard
rules", more as "good defaults". The developer's preferences should be
able to override anything here. When a task or implementation choice
conflicts with these principles, surface the trade-off instead of
silently weakening them.

These notes express product and engineering intent. They are not a
reason to add process for its own sake: keep the system understandable,
the behavior predictable, and the user's work safe.

## Terminology

-   **you** = the agent reading this file.
-   **we / us / maintainers** = the people building and maintaining
    MOSAIC.
-   **user / operator** = the person running MOSAIC and controlling
    workloads.
-   **agent** = an external coding agent or agent runtime that MOSAIC
    observes or integrates with.
-   **workload** = a process or group of processes that MOSAIC tracks as
    one operational unit.
-   **resource** = a measurable or enforceable system capacity such as
    CPU, memory, swap, I/O, or process capacity.
-   **pressure** = evidence that resource contention is affecting, or is
    likely to affect, system responsiveness.
-   **checkpoint** = a verified representation of workload state that an
    integration can use to recover or resume work.
-   **hibernation** = a controlled transition that reduces or suspends a
    workload while preserving a verified recovery path.
-   **adapter** = a boundary component that translates between MOSAIC's
    internal model and an operating-system facility or external agent.
-   **policy** = a deterministic decision rule that interprets
    observations and determines whether an action may be proposed or
    performed.
-   **daemon** = the long-running local MOSAIC process responsible for
    collecting observations, maintaining state, and coordinating
    supported actions.

Keep shared vocabulary consistent. Add or change terms only when they
represent durable concepts used across components.

## Hard rules

The rest of this file is good defaults. These rules are not: an
exception needs the developer's explicit approval in the current
conversation.

-   **Observation only is the default.** An operation that changes a
    process needs the user's consent, an audit event, an entry in
    [SECURITY.md](SECURITY.md), and a test that proves it cannot reach a
    process outside its target.
-   **Private data stays where it is.** Never store, log, or return a
    command line, an environment variable, a prompt, or the content of a
    provider file. Never log the content of any file.
-   **Provider data is only measured.** Never modify or delete it, and
    never parse transcripts or session files. Unknown data counts as
    critical.
-   **Signals go to a known identity.** Never select a process by name
    or pattern, as `pkill`, `killall`, and `taskkill /IM` do. A test
    signals only processes it started and writes only to `t.TempDir()`.
-   **Linux limits go through systemd.** Never write to a cgroup that
    systemd created.
-   **Windows rights stay minimal.** Open processes with
    `PROCESS_QUERY_LIMITED_INFORMATION` only, because `PROCESS_VM_READ`
    on many processes triggers anti-cheat software. Assign a process to
    a job only if MOSAIC created it, because that cannot be undone.
-   **Reports are honest.** Call something done, supported, or tested
    only when it is. Claim that MOSAIC improves performance only with a
    published measurement.
-   **Approval comes first.** A destructive operation on the system, a
    push, a tag, and a release each need the developer's explicit
    approval.
-   **Commits carry no co-author trailer for AI tools.**

## The ways to hurt yourself

1.  **Killing processes by pattern.** Never use `pkill -f`,
    `pgrep | kill`, or a PID found by matching a process name, command
    line, path, or worktree string to terminate a workload. Your own
    agent process may match the same pattern, and the machine may host
    unrelated development processes. Only signal a process when its
    identity and ownership have been established through a safe,
    explicit mechanism. Prefer a PID captured at spawn time or a
    verified process/cgroup identity. Re-check identity immediately
    before a destructive action.
2.  **Acting on workloads without verified ownership.** Never pause,
    hibernate, resume, signal, or otherwise modify a process merely
    because its name resembles a known agent. Establish the
    workload-to-process relationship using the integration's recorded
    identity and operating-system evidence. If ownership is ambiguous,
    remain in observation mode and report the ambiguity.
3.  **Damaging live state.** Treat MOSAIC's active database, state
    directory, checkpoints, and workload files as user data. Never
    delete, reset, migrate destructively, or open the live database in
    an unsafe mode to make a test pass. Use isolated test data and
    explicit temporary directories. Back up or use a verified migration
    strategy before changing persistent formats.
4.  **Claiming recovery without proof.** A checkpoint is not valid
    merely because a command returned success or a file exists. Verify
    the checkpoint using the owning adapter's contract. Never hibernate
    a workload on the assumption that it can be resumed later. If
    checkpoint creation or verification fails, stop before the
    disruptive step.
5.  **Unbounded resource experiments.** Cap ad hoc scripts, stress
    tests, replay jobs, and benchmarks. They run on the same finite
    machine MOSAIC is intended to protect. Bound runtime, input size,
    concurrency, and memory use. After an out-of-memory kill or
    unexpected resource spike, reduce the test before retrying.
6.  **Confusing observation with enforcement.** Metrics and pressure
    signals are not proof that a particular workload caused a
    system-wide condition. Do not automatically attribute host pressure
    to a workload without evidence. Do not turn a diagnostic signal into
    an enforcement action without a separate, explicit policy decision.
7.  **Assuming platform capabilities.** Do not assume cgroups v2, PSI,
    systemd, or a particular Linux distribution is present. Detect
    capabilities, report limitations, and keep unsupported operations
    unavailable rather than silently substituting misleading behavior.

## Development safety

-   Never terminate processes that you did not start or positively
    identify as belonging to the isolated test workload.
-   Do not run tests against the operator's live MOSAIC state directory.
    Use temporary databases and fixtures.
-   Do not run migrations against a live database during development.
    Test migrations against disposable copies and verify upgrade
    behavior.
-   Do not change host resource controls as part of a test unless the
    test is explicitly isolated, reversible, and authorized.
-   Do not run stress tests on the host without explicit bounds for
    duration, memory, CPU, and concurrency.
-   Keep development servers and test processes attached to the session
    that started them when possible. Record spawned PIDs and clean up
    only those exact processes.
-   Never assume a process is safe to interrupt because it was launched
    by an agent. It may be performing user-requested work.

## Verify the environment before changing it

Before interacting with processes, cgroups, system services, databases,
or filesystem state:

1.  Identify the target and establish that it belongs to the test or
    development environment.
2.  Determine whether the target is live user state or disposable test
    state.
3.  Check which operating-system capabilities are actually available.
4.  Prefer read-only inspection before mutation.
5.  Make the smallest reversible change that can validate the task.
6.  Verify the result and restore any temporary state created by the
    test.

If any of these checks cannot be completed, stop and ask before
performing a potentially disruptive operation.

## Architecture principles

-   **Local-first core.** The core runtime must remain useful without a
    remote service.
-   **Explicit boundaries.** Keep OS-specific operations and
    external-agent integrations behind adapters.
-   **Observation before action.** Collect and expose evidence
    separately from policy and enforcement.
-   **Deterministic policy.** Prefer transparent rules with explainable
    inputs and outputs over opaque behavior.
-   **Recoverability is a contract.** A workload may be hibernated only
    when the relevant checkpoint and resume contracts are satisfied.
-   **SQLite for durable local state.** Keep persistence simple and
    transactional. Do not introduce a second database without a
    demonstrated requirement.
-   **Filesystem for artifacts.** Use the filesystem for checkpoint and
    other potentially large artifacts; store metadata and references in
    SQLite.
-   **Go for the runtime.** Keep the daemon and core orchestration in Go
    unless a measured technical constraint justifies another language at
    a boundary.
-   **Interfaces should be earned.** Do not create abstractions for
    hypothetical future backends. Introduce interfaces where there are
    real implementations, meaningful test seams, or stable boundaries.
-   **No hidden autonomy.** Any workload-affecting behavior must be
    explicit, inspectable, and governed by a documented policy.
-   **Contracts change through a decision record.** Contracts are
    package boundaries, capability semantics, `--json` keys, exit codes,
    and the database schema. Propose a record in
    [docs/adr](docs/adr/README.md) before the code, also when a task
    contradicts an existing one.

## Resource observation and control

-   Prefer kernel-provided measurements over inferred estimates when the
    kernel exposes the relevant signal.
-   Treat cgroups v2 and PSI as capabilities to detect, not universal
    assumptions.
-   Preserve the distinction between host-level metrics and
    workload-level metrics.
-   Record units, sampling intervals, source, and availability for
    measurements. Never present unavailable data as zero.
-   Avoid high-frequency polling without evidence that the added
    resolution is necessary. Measure the overhead of collectors.
-   Resource enforcement must be separate from resource observation. A
    collector must not unexpectedly mutate system state.
-   Keep thresholds and policy decisions explainable. A recommendation
    should identify the evidence that triggered it.
-   Do not promise that a workload can be paused or resumed unless the
    underlying process model and integration support it.

## Agent integrations

-   Treat each coding agent as an external system with its own
    lifecycle, process model, state format, and failure modes.
-   Keep provider- or agent-specific behavior inside its adapter. Do not
    leak provider-specific assumptions into the core workload model.
-   Detect capabilities rather than assuming every agent supports
    checkpointing, hibernation, resume, or structured lifecycle events.
-   A missing integration capability must be represented explicitly. Do
    not emulate it with an unsafe process signal and label it as
    equivalent.
-   Prefer documented interfaces and stable process metadata over
    parsing human-oriented terminal output.
-   Do not store credentials or provider secrets in logs, telemetry, or
    ordinary workload metadata.
-   Integration failures should degrade gracefully to observation where
    possible.

## Checkpointing and hibernation

-   Checkpointing and hibernation are separate operations. A successful
    checkpoint does not itself mean that a workload has been hibernated.
-   Verify that a checkpoint is complete, associated with the correct
    workload, and usable according to the adapter's contract.
-   Preserve enough metadata to identify the workload, checkpoint
    format/version, creation result, and recovery compatibility.
-   Never overwrite the only known-good checkpoint before a replacement
    is verified.
-   A hibernation operation must have explicit preconditions, a clear
    state transition, and a recorded outcome.
-   If the hibernation step fails after checkpoint creation, preserve
    the checkpoint and report the actual state. Do not claim that the
    workload is hibernated.
-   Resume must validate checkpoint compatibility before changing the
    workload.
-   If safe recovery cannot be established, do not perform the
    disruptive operation.

## Persistence and migrations

-   SQLite is the source of truth for structured local runtime state.
-   Filesystem artifacts should be referenced by stable metadata rather
    than embedded wholesale in database rows.
-   Keep transactions short. Do not hold database transactions open
    while waiting on external agents or long-running operating-system
    operations.
-   Treat schema migrations as compatibility boundaries. Test both fresh
    database creation and upgrades from supported prior versions.
-   Make migration failure visible and preserve the original data. Avoid
    destructive automatic repair.
-   Do not silently discard unknown or newer state.
-   Tests must use isolated database paths and must not depend on a
    developer's real MOSAIC installation.

## Security and privacy

-   Assume local agent sessions may contain source code, credentials,
    prompts, customer data, and proprietary work.
-   Collect only the information required for resource management and
    operational debugging.
-   Keep secrets out of logs, crash reports, metrics, and checkpoint
    metadata.
-   Validate paths and process identities at trust boundaries. Avoid
    shell interpolation when invoking external commands.
-   Prefer least privilege. Do not require elevated privileges for
    features that can work without them.
-   Clearly distinguish read-only capabilities from operations that
    require additional permissions.
-   Do not expose the local API beyond its intended trust boundary by
    default. Any remote access capability requires explicit design,
    authentication, and threat-model review.
-   Treat checkpoint files as sensitive user data and apply appropriate
    filesystem permissions.

## Performance

-   MOSAIC is intended to help manage constrained machines; it must not
    become a significant source of resource pressure itself.
-   Measure CPU, memory, I/O, process count, and sampling overhead for
    collectors and background workers.
-   Avoid unbounded goroutines, queues, retained history, and in-memory
    caches.
-   Bound buffers and define behavior under backpressure.
-   Avoid excessive database writes caused by high-frequency samples.
    Consider aggregation and retention only when requirements justify
    them.
-   Do not add a dashboard or high-volume event stream when a concise
    CLI/TUI/API response solves the operational problem.
-   Benchmark representative workloads before making performance claims.

## CLI, TUI, and API

-   The CLI should be scriptable, predictable, and safe to use in
    automation.
-   The TUI should make state and risk legible without hiding important
    details behind decoration.
-   The local API should expose stable domain operations and contracts,
    not internal implementation details.
-   Keep business rules in the runtime rather than duplicating them in
    each interface.
-   User-facing operations should communicate whether they are
    observational, advisory, or mutating.
-   Errors should explain what failed, what MOSAIC knows about the
    current state, and whether retrying is safe.
-   Avoid adding multiple ways to perform the same operation unless they
    serve a clear workflow.
-   User-visible text follows the
    [command line style](docs/internals/08_api-cli-tui.md#command-line-style).

## Testing

-   Test domain policy independently from operating-system side effects.
-   Use fakes for agent adapters and controlled fixtures for process and
    resource observations.
-   Keep tests deterministic. Avoid timing-dependent sleeps where
    synchronization or explicit test hooks can be used.
-   Integration tests that touch cgroups, signals, or system services
    must run in an isolated environment and skip clearly when
    prerequisites are unavailable.
-   Test failure paths: permission denied, missing kernel features,
    process exit, stale PID, partial checkpoint, corrupt state, database
    lock, and interrupted operation.
-   A test must never mutate the developer's live workloads or MOSAIC
    state.
-   Add tests for durable behavioral contracts, not for every private
    helper or implementation detail.
-   Run focused tests first, then the relevant package-level checks. Run
    broader suites when requested or when the change warrants them.

## Definition of done

A change is done when all of this is true, as far as it applies:

1.  A test fails without the change.
2.  It works on Linux and on Windows, which are equal here. Where a
    system cannot do it, it reports `unsupported` with a reason.
3.  `make -j check` passed after your last edit. It is what CI runs.
4.  `make test-windows` passed as well if shared or Windows code
    changed. It runs natively on the host, from WSL2. Windows code that
    only compiled is not tested.
5.  You tried one failure path by hand, such as a stopped daemon, a
    missing permission, or a process that is gone. Give a daemon that
    you start its own state directory: `MOSAIC_HOME=$(mktemp -d)`.
6.  The documents match the behavior.
7.  You wrote down what you could not verify.

## Documentation

Internal documentation should preserve durable architectural reasoning,
cross-component constraints, safety invariants, and implementation traps
that are difficult to infer from source code.

-   Do not document every function, field, constant, or control-flow
    path. Code, types, and tests already describe those details.
-   Before adding a paragraph, ask what a maintainer or agent would
    misunderstand without it.
-   Put local implementation explanations in nearby code comments only
    when the reason cannot be made clear by the code itself.
-   When a documented decision changes, update or remove the old
    explanation instead of appending contradictory history.
-   Keep user documentation focused on accomplishing tasks with the
    shipped product. Keep maintainer runbooks focused on setup,
    operation, recovery, and debugging.
-   Link to the relevant source or test when it is more authoritative
    than duplicating implementation details.
-   Behavior and its documents change in the same commit:
    -   an internal mechanism: its document in the
        [map](#documentation-map)
    -   a command, setting, or capability: [`docs/user`](docs/user)
    -   what MOSAIC reads, writes, stores, or may do:
        [SECURITY.md](SECURITY.md)
    -   anything a user notices: [CHANGELOG.md](CHANGELOG.md), and
        [README.md](README.md) if it is about first use
    -   a finished or new plan item: [docs/roadmap.md](docs/roadmap.md)
-   Each fact has one home. Link to it instead of repeating it. A new
    document goes into the folder of its reader: `docs/user` for tasks,
    `docs/operations` for runbooks, `docs/internals` for decisions and
    traps. A test fails until its index lists it. That is
    [docs/user/README.md](docs/user/README.md) for a user page and
    [docs/README.md](docs/README.md) for the others.
-   Write in plain, short sentences. Numbers come from a run that
    somebody can repeat.

## Plans and work artifacts

-   Do not commit temporary implementation plans, research notes,
    scratch files, or generated agent traces unless the maintainer
    explicitly asks for them.
-   Keep temporary work outside the repository or in an explicitly
    designated planning area.
-   Record durable architectural decisions in the appropriate design
    document or ADR when the repository uses them.
-   Do not create documentation solely to narrate a completed change.

## Pull requests and commits

-   Do not create a pull request unless the developer explicitly asks.
-   Use concise, descriptive commit messages. Follow the repository's
    existing convention; if none exists, use Conventional Commits.
-   A change description should explain the problem, the chosen
    solution, and how it was verified.
-   Include evidence for user-visible behavior when it materially helps
    review.
-   Do not claim tests passed unless they were actually run and their
    results were inspected.
-   Keep changes scoped to the requested problem. Do not bundle
    unrelated cleanup.
-   Work on a branch. Commits here are Conventional Commits with the
    package as scope: `feat(agent): attribute orphans to their agent`.

## Documentation map

Internal documents live in `docs/internals`, organized around durable
domains rather than mirroring every source directory. Read the matching
document before changing code in that area.

| Document | Purpose |
| --- | --- |
| [`00_glossary.md`](docs/internals/00_glossary.md) | Shared terminology and domain model |
| [`01_architecture.md`](docs/internals/01_architecture.md) | Runtime boundaries, data flow, and core invariants |
| [`02_resource-observation.md`](docs/internals/02_resource-observation.md) | Host/workload metrics, cgroups v2, PSI, sampling, and capability detection |
| [`03_agent-integrations.md`](docs/internals/03_agent-integrations.md) | Adapter contracts and supported agent lifecycle capabilities |
| [`04_workload-lifecycle.md`](docs/internals/04_workload-lifecycle.md) | Discovery, identity, state transitions, and ownership |
| [`05_checkpointing.md`](docs/internals/05_checkpointing.md) | Checkpoint validity, storage, compatibility, and recovery guarantees |
| [`06_policy-and-safety.md`](docs/internals/06_policy-and-safety.md) | Advisory versus mutating policy, authorization, and safe action rules |
| [`07_persistence.md`](docs/internals/07_persistence.md) | SQLite, filesystem artifacts, migrations, and retention |
| [`08_api-cli-tui.md`](docs/internals/08_api-cli-tui.md) | Interface boundaries and shared runtime behavior |
| [`09_security.md`](docs/internals/09_security.md) | Threat boundaries, permissions, secrets, and local API exposure |
| [`10_testing.md`](docs/internals/10_testing.md) | Test strategy, fixtures, platform-dependent integration tests, and failure cases |
| [`11_performance.md`](docs/internals/11_performance.md) | Resource budgets, collector overhead, bounded work, and benchmarks |

Runbooks for setup, the website, and a release are in
[`docs/operations`](docs/operations). To diagnose or recover a daemon,
read [Troubleshooting](docs/user/troubleshooting.md).

A document can describe a subsystem that does not exist yet. It then says
so at the top and names the version that brings it. Add a document only
when it has a distinct, durable purpose and enough implementation or
design decisions to make it useful.

## Where code lives

Use the repository's actual layout as the source of truth. Do not assume
directories or packages exist based on this conceptual map. As the
implementation takes shape, document the real ownership boundaries here.

[Architecture](docs/internals/01_architecture.md#packages) says what
each package owns and may import, and the linter enforces the imports. A
file has one topic and is named after it. Every command has its own
file. What differs between systems is in `_linux.go` and `_windows.go`
files with the same function names. What the tests of a package share is
in `harness_test.go`. To add an integration, a command, a capability, or
a migration, follow the
[recipes](docs/operations/00_development.md#recipes).

A likely separation of responsibilities is:

-   **Daemon/runtime:** lifecycle, orchestration, scheduling, state
    coordination, and application services.
-   **Resource adapters:** operating-system discovery, cgroups v2, PSI,
    and resource-control operations.
-   **Agent adapters:** process discovery and integration-specific
    lifecycle capabilities for OpenCode, Claude Code, Codex, and future
    agents.
-   **Persistence:** SQLite repositories, migrations, and filesystem
    artifact management.
-   **Interfaces:** CLI, TUI, and local API, all using the same domain
    operations.
-   **Tests and fixtures:** deterministic domain tests and isolated
    platform integration tests.

## Engineering taste

-   Correct before fast, explicit before clever, reported before
    assumed, small before general. When two of them conflict, the
    earlier one wins.
-   Complexity belongs at the boundaries. Keep the core domain model
    small and the policy logic easy to reason about.
-   Prefer explicit state transitions over loosely related booleans.
-   Prefer typed errors and clear failure states over swallowed errors
    or generic success/failure responses.
-   Prefer inferred types where clear; avoid weakening type safety to
    move faster.
-   Default to no comments. Add comments for invariants, external
    quirks, or constraints that the code cannot communicate on its own.
-   A deliberate shortcut has a comment that starts with `ponytail:` and
    names its limit and the way out.
-   Ship only what works: no stubs, placeholder commands, empty
    packages, or unused options.
-   Avoid premature interfaces, plugin systems, configuration
    frameworks, and generic registries.
-   Avoid introducing a message broker, distributed database,
    Kubernetes, machine learning, or a hosted control plane without a
    demonstrated requirement.
-   Keep logs useful, structured, and free of secrets. Do not turn
    routine sampling into noisy logs.
-   Make operational behavior inspectable. A user should be able to
    understand why a workload is classified a certain way and why an
    action is or is not available.
-   Prefer boring, maintained dependencies and keep the dependency graph
    small.
-   If a rule here conflicts with the task or an established repository
    decision, explain the conflict and ask for maintainer direction
    rather than silently ignoring it.
