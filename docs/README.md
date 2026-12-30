# Documentation

## Using MOSAIC

New to MOSAIC? The **[user guide](user/README.md)** explains how it works and what to expect, and lists every page.

- [Install](user/install.md) · [Agents](user/agents.md) · [The daemon](user/daemon.md) · [Troubleshooting](user/troubleshooting.md)
- [Commands](user/cli.md) · [Scripts](user/scripts.md) · [Configuration](user/configuration.md) · [Platforms](user/platforms.md)

## Working on MOSAIC

Start with the [development runbook](operations/00_development.md) and [CONTRIBUTING.md](../CONTRIBUTING.md). The
[decision records](adr/README.md) say why MOSAIC is built this way. The [roadmap](roadmap.md) has scope, versions with
their exit criteria, and risks.

### Runbooks

- [00 Development](operations/00_development.md): set up, run, test, and recipes for common changes
- [01 Website](operations/01_website.md): run it, where its text comes from, how it is published
- [02 Release](operations/02_release.md): from the changelog to the published programs

### Internals, in reading order

Decisions, constraints and traps that the code alone does not show. [AGENTS.md](../AGENTS.md#documentation) says what
belongs here and what does not.

- [00 Glossary](internals/00_glossary.md): the words of this project
- [01 Architecture](internals/01_architecture.md): packages, one scan, the daemon process
- [02 Resource observation](internals/02_resource-observation.md): what each number means, and capabilities
- [03 Agent integrations](internals/03_agent-integrations.md): rules for integrations, and what the providers offer
- [04 Workload lifecycle](internals/04_workload-lifecycle.md): process identity, discovery, ownership, states
- [05 Checkpointing](internals/05_checkpointing.md): when a checkpoint counts, and where it is stored. Planned
- [06 Policy and safety](internals/06_policy-and-safety.md): what has to be true before MOSAIC changes an agent. Planned
- [07 Persistence](internals/07_persistence.md): tables, data classes, migrations, retention
- [08 API, command line and live view](internals/08_api-cli-tui.md): endpoints, contracts, style of the output
- [09 Security](internals/09_security.md): where a small change would break the promises of SECURITY.md
- [10 Testing](internals/10_testing.md): layers, stand-ins, traps, failure cases
- [11 Performance](internals/11_performance.md): where a read belongs, and how to measure
