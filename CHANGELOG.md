# Changelog

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org). Before v1.0.0 every release takes the next number (v0.0.1, v0.0.2),
and any of them may change the local API, the JSON output and the configuration. Such a change is always
listed here.

## [Unreleased]

### Added

- Programs for ARM64, on Linux and Windows. CI runs all tests on both.
- Install scripts for Linux, WSL2 and Windows. They check the checksum, need no root and no Administrator, and also
  update a program that is there.

### Changed

- Versions before v1.0.0 count up by one: v0.0.2 follows v0.0.1. A change that breaks scripts no longer waits for
  a MINOR version, so read this file before you update.
- The real Codex, OpenCode and Claude Code were tested on WSL2 and Windows. What is still untested is in
  [Platforms](docs/user/platforms.md#known-limitations).

### Fixed

- `mosaic storage status` finds the data of OpenCode when `XDG_DATA_HOME` moves it.

## [0.0.1] - 2026-12-29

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

### Known limitations

- Codex and OpenCode were tested with stand-in programs of the same name, not with the real ones. On Windows
  that is also true for Claude Code.
- Linux outside WSL2 was tested by CI on Ubuntu only, with stand-in agents.
- On Windows the CPU time of an agent is a lower bound. Children that end between two scans are missed, which
  can be most of it.
- The complete list is in
  [Platforms](https://github.com/bernardofernandezz/mosaic/blob/v0.0.1/docs/user/platforms.md#known-limitations).

[Unreleased]: https://github.com/bernardofernandezz/mosaic/compare/v0.0.1...HEAD
[0.0.1]: https://github.com/bernardofernandezz/mosaic/releases/tag/v0.0.1
