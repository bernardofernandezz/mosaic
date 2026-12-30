# Scripts

Every command that prints a result can print it as JSON, and its exit code says how it went.

This lists what agents left behind:

```sh
mosaic agents list --json | jq -c '.[] | select(.phase == "exited") | {integration, project}'
```

## What you can rely on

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

## Exit codes

| Exit code | Meaning |
| --- | --- |
| 0 | Done |
| 1 | Failed. `doctor` also returns 1 when a check fails |
| 2 | Wrong usage: an unknown command or flag, or an argument that cannot be valid |
| 3 | The daemon is not running |

## JSON keys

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
