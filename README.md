<img src="assets/icon.svg" width="64" height="64" alt="">

# MOSAIC

See what your coding agents really use, agent by agent, on Linux and Windows.

MOSAIC finds the coding agents running on your machine, groups every process they started, and records what
each one costs in memory, CPU and disk. It runs locally as one small binary. It has no account, no network
connection and no telemetry.

```text
$ mosaic discover
ID            AGENT        STATE      PID  PROCS  MEMORY PSS     AGE  PROJECT
3f9a1c2e07bd  claude-code  running  81234      7     412 MiB  2h 14m  ~/code/api
5d02b7719ae4  └ codex      running  81990      2     198 MiB     12m  ~/code/api
```

**v0.0.1 only observes.** It never limits, suspends or ends a process. Limits, scheduling and hibernation are
planned in that order, and [ROADMAP.md](ROADMAP.md) says what has to be proven before each one ships.

## Install

Download the program for your system from the
[releases](https://github.com/bernardofernandezz/mosaic/releases), or install it with
[Go](https://go.dev/dl/) 1.26 or newer:

```sh
go install github.com/bernardofernandezz/mosaic/cmd/mosaic@latest
```

Releases are built for x86-64. On other processors, install it with Go. It compiles for ARM64, but nobody has
tested it there.

## Use

```sh
mosaic discover              # find agents now, without a daemon
mosaic doctor                # what this machine supports, and what is wrong

mosaic daemon start          # record in the background
mosaic agents list           # running agents, and processes that agents left behind
mosaic agents inspect 3f9a   # one agent in detail
mosaic monitor               # live view
mosaic daemon stop
```

Every command that prints a result accepts `--json`.

The daemon does not start by itself after a logout or a restart. You can put `mosaic daemon start` into the
profile of your shell: if the daemon runs already, the command only says so.

## What it recognises

Claude Code, OpenAI Codex and OpenCode work without configuration. Anything else is a few lines in the
configuration file:

```toml
[[agents]]
name = "aider"
programs = ["aider"]
```

## Platforms

| | Linux | WSL2 | Windows |
| --- | --- | --- | --- |
| Agents, processes, memory, CPU | yes | yes | yes |
| Proportional memory (PSS), project directory, pressure averages | yes | yes, for the virtual machine | no |
| CPU of short-lived children | yes | yes | no |
| Agents on the other side of WSL | – | no | no |

`mosaic doctor` shows the exact answer for your machine, including what the system could do and MOSAIC does not
use yet. macOS is not supported.

## Documentation

| Read | For |
| --- | --- |
| [PROJECT.md](PROJECT.md) | The problem, the scope and the vocabulary |
| [DESIGN.md](DESIGN.md) | Commands, JSON and exit codes, configuration |
| [ARCHITECTURE.md](ARCHITECTURE.md) | How it works, how numbers are obtained, known limitations |
| [LIFECYCLE.md](LIFECYCLE.md) | The states of an agent |
| [SECURITY.md](SECURITY.md) | Access, stored data, threat model |
| [ROADMAP.md](ROADMAP.md) | What comes next |
| [BENCHMARKS.md](BENCHMARKS.md) | Method and results |
| [docs/RESEARCH.md](docs/RESEARCH.md), [docs/adr](docs/adr) | Evidence and decisions |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Building, testing, contributing |

## License

[Apache License 2.0](LICENSE)
