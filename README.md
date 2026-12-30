<p align="center">
  <img src="assets/icon.svg" width="80" height="80" alt="MOSAIC logo">
</p>

<h1 align="center">MOSAIC</h1>

<p align="center">See what your coding agents really use.</p>

<p align="center">
  <a href="#install"><strong>Install</strong></a> ·
  <a href="docs/README.md">Docs</a> ·
  <a href="docs/roadmap.md">Roadmap</a> ·
  <a href="CHANGELOG.md">Changelog</a> ·
  <a href="CONTRIBUTING.md">Contributing</a>
</p>

<p align="center">
  <img src="assets/hero.svg" width="100%" alt="The output of mosaic agents list: Claude Code with 7 processes and 412 MiB, a Codex agent that it started listed below it, and one process that OpenCode left behind">
</p>

MOSAIC finds the coding agents on your machine and shows how much memory and CPU each one uses. A task manager shows
forty processes. MOSAIC shows which agent they belong to, and which of them an agent left behind an hour ago.

It works with Claude Code, OpenAI Codex and OpenCode, and with any other agent that you
[name in the configuration](docs/user/configuration.md). It is one small program for Linux and Windows.

## What you get

- **One line per agent.** Compilers, language servers and tool servers count for the agent that started them. An agent
  that another agent started is listed below it.
- **Leftovers.** Processes that outlive their agent stay in the list until they are gone.
- **Honest numbers.** Every value names how it was measured. What was not measured is a dash, never a zero.
- **History.** A background daemon records every agent, with limits for age and size.
- **Disk space.** See how much the transcripts and caches of each kind of agent take.
- **Made for scripts.** Every result is also available as `--json`, with documented keys and exit codes.
- **Private.** No account, no telemetry, no network connection. Command lines, environment variables and prompts are
  never stored.
- **Open.** The source code is licensed under Apache 2.0.

## Install

MOSAIC runs on Linux, WSL2 and Windows, on x86-64 and ARM64. It needs no root and no Administrator rights.

### Script

On Linux and WSL2:

```sh
curl -fsSL https://raw.githubusercontent.com/bernardofernandezz/mosaic/main/scripts/install.sh | sh
```

On Windows, in PowerShell:

```powershell
irm https://raw.githubusercontent.com/bernardofernandezz/mosaic/main/scripts/install.ps1 | iex
```

The script downloads the latest release, checks its checksum and installs it for your user only: into `~/.local/bin`, or
into `%LOCALAPPDATA%\Programs\mosaic`, which it adds to your `PATH`. Run it again to update. To read it first, open
[install.sh](scripts/install.sh) or [install.ps1](scripts/install.ps1). The top of each one says how to choose a version
or another directory.

### By hand

Download the file for your system from the [releases](https://github.com/bernardofernandezz/mosaic/releases):

| Platform | File |
| --- | --- |
| Linux, WSL2 | `mosaic-<version>-linux-amd64` |
| Linux on ARM64 | `mosaic-<version>-linux-arm64` |
| Windows | `mosaic-<version>-windows-amd64.exe` |
| Windows on ARM64 | `mosaic-<version>-windows-arm64.exe` |

v0.0.1 has no files for ARM64. They come with the next release.

Rename it to `mosaic`, or `mosaic.exe` on Windows, and put it into a directory of your `PATH`. On Linux, also make it
executable with `chmod +x mosaic`.

### With Go

This needs [Go](https://go.dev/dl/) 1.26 or newer:

```sh
go install github.com/bernardofernandezz/mosaic/cmd/mosaic@latest
```

### First run

Start an agent as you always do. Then look at it:

```sh
mosaic discover              # find agents now, without a daemon
mosaic doctor                # what this machine supports, and what is wrong
```

To record in the background, start the daemon:

```sh
mosaic daemon start
mosaic agents list           # running agents and leftovers
mosaic agents inspect 3f9a   # one agent in detail
mosaic monitor               # live view
mosaic daemon stop           # agents are not affected
```

Everything works without a configuration file.

## "Wait, will it kill my agents?"

No. v0.0.1 only observes. It never limits, suspends or ends a process of an agent.

We built MOSAIC because it is easy to start five agents at once, and hard to see what they do to the machine. Limits,
scheduling and hibernation are planned, in that order. The [roadmap](docs/roadmap.md) says what has to be proven before
each one ships. An agent is your work, so nothing will ever touch it without your consent.

## Documentation

- [Commands, and what scripts can rely on](docs/user/cli.md)
- [Configuration, and how to add your own agent](docs/user/configuration.md)
- [Platforms, and known limitations](docs/user/platforms.md)
- [Security and privacy](SECURITY.md)
- [What observing costs](benchmarks/README.md)

[All docs](docs/README.md) has the full list.

## Contributing

Bug reports, fixes and new integrations are welcome. Larger features need an issue first.

- Read [CONTRIBUTING.md](CONTRIBUTING.md) before you open a pull request. Coding agents follow [AGENTS.md](AGENTS.md).
- Build from source with the [development runbook](docs/operations/development.md). The
  [architecture overview](docs/internals/01_architecture.md) explains how it works.
- Report security problems [privately](SECURITY.md#reporting-a-vulnerability).

## License

[Apache License 2.0](LICENSE)
