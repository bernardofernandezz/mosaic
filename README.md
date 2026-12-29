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

MOSAIC finds the coding agents on your machine, groups every process they started, and records how much memory and CPU
each one uses. A task manager shows forty processes. MOSAIC shows which agent they belong to, and which of them were
left behind by an agent that exited an hour ago.

It works with Claude Code, OpenAI Codex and OpenCode, and with any other agent that you name in the configuration. It
is one small program for Linux and Windows.

```text
$ mosaic agents list
ID            AGENT        STATE       PID  PROCS  MEMORY PSS  CPU     AGE  PROJECT
3f9a1c2e07bd  claude-code  running   81234      7     412 MiB  38%  2h 14m  ~/code/api
5d02b7719ae4  └ codex      running   81990      2     198 MiB   3%     12m  ~/code/api
b81e44f0a92c  opencode     leftover  70412      1    61.0 MiB   0%   3h 5m  ~/code/web
```

**v0.0.1 only observes.** It never limits, suspends or ends a process. Limits, scheduling and hibernation are planned in
that order, and the [roadmap](docs/roadmap.md) says what has to be proven before each one ships.

## What you get

- **One line per agent.** Compilers, language servers and tool servers count for the agent that started them. An agent
  that another agent started is listed below it.
- **Leftovers.** Processes that outlive their agent stay in the list until they are gone.
- **Honest numbers.** Every value names how it was measured. What was not measured is a dash, never a zero.
- **History.** A background daemon records every agent, with limits for age and size.
- **Disk space.** See how much the transcripts and caches of each kind of agent take.
- **Scripts.** Every result is also available as `--json`, with documented keys and exit codes.
- **Privacy.** No account, no telemetry, no network connection. Command lines, environment variables and prompts are
  never stored.

## Requirements

- Linux, WSL2 or Windows on x86-64. [Platforms](docs/user/platforms.md) says what differs between them.
- No root and no Administrator rights.
- [Go](https://go.dev/dl/) 1.26 or newer, only if you build it yourself.

## Install

Download the program for your system from the [releases](https://github.com/bernardofernandezz/mosaic/releases), or
install it with Go:

```sh
go install github.com/bernardofernandezz/mosaic/cmd/mosaic@latest
```

## Use

```sh
mosaic discover              # find agents now, without a daemon
mosaic doctor                # what this machine supports, and what is wrong

mosaic daemon start          # record in the background
mosaic agents list           # running agents and leftovers
mosaic agents inspect 3f9a   # one agent in detail
mosaic monitor               # live view
mosaic daemon stop
```

[Commands](docs/user/cli.md) explains the output and what scripts can rely on.

## Configure

Everything works without a configuration file. Add one to name an agent that MOSAIC does not know, or to change how
often it measures and how long it remembers:

```toml
[[agents]]
name = "aider"
programs = ["aider"]
```

`mosaic doctor` prints where the file belongs. [Configuration](docs/user/configuration.md) lists every setting and
environment variable.

## How it works

```text
┌──────────────┐   Unix socket or   ┌──────────┐   every 5 seconds   ┌───────────────┐
│ command line │ ──── named pipe ──▶│  daemon  │ ───────────────────▶│ process table │
└──────────────┘                    └────┬─────┘                     └───────────────┘
                                         ▼
                                      SQLite
```

The program has two roles, a command line and a daemon that runs as your user. At every scan the daemon reads the
process table, finds the agents in it by their program names, and gives every other process to the agent that started
it. Memory is measured for those processes only. `mosaic discover` does the same once, without a daemon.

[Architecture](docs/internals/01_architecture.md) describes the packages,
[Workload lifecycle](docs/internals/04_workload-lifecycle.md) how a process is identified, and
[Resource observation](docs/internals/02_resource-observation.md) how each number is obtained. The
[decision records](docs/adr/README.md) say why.

## Develop

```sh
git clone https://github.com/bernardofernandezz/mosaic
cd mosaic
make build     # ./mosaic
make check     # everything that CI runs
```

`make` lists the other tasks. On Windows, use `go build ./cmd/mosaic` and `go test ./...`.
[Development](docs/operations/development.md) covers the tests, a private instance for trying a build, and recipes for
common changes.

## Contribute

Bug reports, fixes and new integrations are welcome. Start with [CONTRIBUTING.md](CONTRIBUTING.md). Coding agents, and
the people who use them here, follow [AGENTS.md](AGENTS.md). Report security problems
[privately](SECURITY.md#reporting-a-vulnerability).

## License

[Apache License 2.0](LICENSE)
