# Documentation

## Using MOSAIC

- [Install and first run](../README.md#install): the program, the first commands, and what they do to your agents
- [Commands](user/cli.md): what each one does, how to read the output, and what scripts can rely on
- [Configuration](user/configuration.md): settings, your own agents, environment variables, files
- [Platforms](user/platforms.md): what works on Linux, WSL2 and Windows, and known limitations
- [Security](../SECURITY.md): access, stored data, threat model
- [Benchmarks](../benchmarks/README.md): what observing costs, and how it is measured

## Working on MOSAIC

- [Development](operations/development.md): set up, run, test, and recipes for common changes
- [Release](operations/release.md): from the changelog to the published programs
- [Decision records](adr/README.md): why it is built this way
- [Roadmap](roadmap.md): scope, what each version brings and has to prove, open questions, risks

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
- [12 Operations](internals/12_operations.md): private instances, diagnosis, recovery
