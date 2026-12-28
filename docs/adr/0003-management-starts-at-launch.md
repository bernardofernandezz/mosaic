# 0003. Limits only for agents that MOSAIC started

Accepted, 2026-12-28. Implemented in v0.2.0.

## Context

The brief describes discovering agents and applying resource controls to them. For a process that is
already running, neither system supports that properly.

- Linux: moving a process to another cgroup leaves its memory charged to the old one. The new limit does
  not see it. The kernel discourages moving processes for this purpose, and systemd forbids writing to
  cgroups it created.
- Windows: memory allocated before a process joins a job is not examined, and a process can never leave
  a job again.

Other supervisors, t3code among them, already place each agent in its own scope.

## Decision

An agent is `managed` only if MOSAIC started it, inside a systemd scope or a job that existed before the
agent did. Agents that were already running stay `observable`. MOSAIC never moves a process between
cgroups and never assigns a running process to a job.

## Consequences

- `mosaic budget set <id>` will refuse an agent that MOSAIC did not start, and explain why.
- MOSAIC works next to other supervisors without fighting over the same cgroup.
- Users must start agents through MOSAIC to get limits. v0.2.0 has to make that as short as possible.
