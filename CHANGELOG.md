# Changelog

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org). Before v1.0.0 a MINOR version may change the local API, the
JSON output and the configuration. Such a change is always listed here.

## [Unreleased]

## [0.0.1] - 2026-12-28

The first version. It observes agents and changes nothing.

### Added

- `mosaic discover` finds running Claude Code, Codex and OpenCode agents, and others that the configuration
  names. It groups every process with the agent that started it, and shows nested agents below their parent.
- A background daemon that records memory, CPU and processes of each agent, on Linux, WSL2 and Windows.
  `mosaic daemon start`, `stop`, `status` and `run`.
- `mosaic agents list`, `inspect` and `history`, `mosaic monitor` for a live view, and `mosaic events` for the
  audit log.
- Processes that keep running after their agent exited are listed as leftovers of that agent.
- `mosaic doctor` checks the installation and says what this machine supports, with the exact effect of each
  capability.
- `mosaic storage status` shows what MOSAIC and the agents keep on disk.
- `--json` for every command, and exit codes for scripts.
- History in SQLite with limits for age and size. A damaged database is kept and replaced.
- A stress lab with synthetic agents that measures what observing costs.
- Research report, architecture, decision records and project documentation.

### Known limitations

- Codex and OpenCode were tested with stand-in programs of the same name, not with the real ones. On Windows
  that is also true for Claude Code.
- Linux was tested under WSL2 only.
- On Windows the CPU time of an agent is a lower bound. Children that end between two scans are missed, which
  can be most of it.
- The complete list is in
  [ARCHITECTURE.md](https://github.com/bernardofernandezz/mosaic/blob/v0.0.1/ARCHITECTURE.md#13-known-limitations).

[Unreleased]: https://github.com/bernardofernandezz/mosaic/compare/v0.0.1...HEAD
[0.0.1]: https://github.com/bernardofernandezz/mosaic/releases/tag/v0.0.1
