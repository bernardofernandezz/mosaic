# Commands

| Command | Purpose | Needs the daemon |
| --- | --- | --- |
| `mosaic discover` | Find agents now, once | no |
| `mosaic doctor` | Check the installation and show what this machine supports | no |
| `mosaic daemon start` | Start the background daemon | – |
| `mosaic daemon stop` | Stop it | – |
| `mosaic daemon status` | Version, scan statistics, own consumption, warnings | – |
| `mosaic daemon run` | Run it in the foreground | – |
| `mosaic agents list` | Running agents and leftovers. `--all` adds recorded runs | yes |
| `mosaic agents inspect <id>` | One agent: processes, every measure, history, events | yes |
| `mosaic agents history <id>` | Recorded samples of one agent | yes |
| `mosaic monitor` | Live table | yes |
| `mosaic events` | Audit log | yes |
| `mosaic storage status` | What MOSAIC and the agents keep on disk | partly |
| `mosaic version` | Version and build | no |

`--help` explains the flags of each command. It lists only what works. What is planned is in the
[roadmap](../roadmap.md).

An agent ID can be shortened to any unique prefix of at least 4 characters.

The daemon does not start by itself after a logout or a restart. You can put `mosaic daemon start` into the
profile of your shell. If the daemon runs already, the command only says so.

## Reading the output

```text
$ mosaic agents list
ID            AGENT        STATE       PID  PROCS  MEMORY PSS  CPU     AGE  PROJECT
3f9a1c2e07bd  claude-code  running   81234      7     412 MiB  38%  2h 14m  ~/code/api
5d02b7719ae4  └ codex      running   81990      2     198 MiB   3%     12m  ~/code/api
b81e44f0a92c  opencode     leftover  70412      1    61.0 MiB   0%   3h 5m  ~/code/web
```

- An agent that another agent started is listed below it. Its memory is not part of the line above.
- `leftover` means that the agent exited and some of its processes still run.
- The header names the memory measure, because it differs between systems. `inspect` shows all of them and says
  what each one means.
- A dash means "not measured".
- Sizes are binary: KiB, MiB, GiB. 100% CPU is one full CPU.
- The CPU column is called `CPU AT LEAST` on Windows. Windows does not tell the time of children that have ended,
  so the real number can be far higher.
- `monitor` is as old as the last scan of the daemon. When stdout is not a terminal, it prints one table and
  exits.
- `doctor` answers `ok`, `warning` or `failed` for each check. A warning names a limit or something to do, and
  MOSAIC still works.

## Scripts

These are promises. Before v1.0.0 any version may change one, but never without an entry in the
[changelog](../../CHANGELOG.md).

- Results go to stdout. Errors and hints go to stderr.
- `--json` works with every command that prints a result, and prints one JSON document.
- Keys are `snake_case`. Sizes end in `_bytes`, shares in `_percent`, durations in `_seconds` or `_ms`. Times are
  called `at` or end in `_at`, and are RFC 3339 in UTC.
- `null` means "not measured here". A list is never `null`.
- New keys can appear in any version. Ignore the ones you do not know.
- Tables are for people. Their columns can change in any version.
- No command asks a question, so nothing blocks a script.

| Exit code | Meaning |
| --- | --- |
| 0 | Done |
| 1 | Failed. `doctor` also returns 1 when a check fails |
| 2 | Wrong usage: an unknown command or flag, or an argument that cannot be valid |
| 3 | The daemon is not running |

| Command | JSON |
| --- | --- |
| `discover`, `agents list` | List of agents: `id`, `integration`, `level`, `phase`, `outcome`, `process`, `parent_id`, `executable`, `project`, `started_at`, `last_seen_at`, `exited_at`, `usage` |
| `agents inspect` | One agent, plus `processes`, `history` and `events` |
| `agents history` | List of samples: `at`, `memory`, `peak_bytes`, `cpu_seconds`, `processes` |
| `events` | List of events: `at`, `kind`, `agent_id`, `message` |
| `monitor` | `host` and `agents`, once |
| `daemon start`, `daemon status` | `version`, `pid`, `started_at`, `mode`, `state_dir`, `config_file`, `agents`, `scans`, `usage`, `warnings` |
| `daemon stop` | `was_running` |
| `storage status` | `database` (`null` if the daemon is down), `free_bytes`, `provider_data` |
| `doctor` | `build`, `checks`, `platform`, `capabilities`, `integrations` |
| `version` | `version`, `commit`, `modified`, `go`, `os`, `arch` |

A leftover is an agent with the phase `exited` and a `usage` with at least one process. Whether `cpu_percent` and
`cpu_seconds` are lower bounds is in the capability `cpu.usage` of `mosaic doctor --json`.
