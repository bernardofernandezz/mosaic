# Product design

How MOSAIC behaves towards the person or the script that uses it. The internals are in
[ARCHITECTURE.md](ARCHITECTURE.md).

## Principles

1. **Say what was measured.** A number without its measure is not information. `412 MiB PSS`, not `412 MB`.
2. **Say what did not happen.** An operation that the system refused is an error, never a warning after a
   success message.
3. **The next step is in the message.** Every error names what to run or what to change.
4. **Dense, quiet, monochrome.** Tables, alignment and order carry the hierarchy. No colour, no emoji, no
   boxes, no banners, no spinner.
5. **The same everywhere.** A command has the same name, flags and JSON keys on Linux and Windows. What is
   not available is `null` or `unsupported`, not absent.

## Commands in v0.0.1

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

`budget`, `policy` and `benchmark` from the original brief are not listed by `--help`, because they do not
exist yet. A command appears when it works. See [ROADMAP.md](ROADMAP.md).

An agent ID can be shortened to any unique prefix of at least 4 characters.

## Contract for scripts

These are promises. Changing one before v1.0.0 needs a MINOR version and an entry in the changelog.

- **Streams.** Results go to stdout. Errors and hints go to stderr.
- **`--json`** exists on every command that prints a result, and prints one JSON document. Keys are
  `snake_case`, sizes end in `_bytes`, times end in `_at` and are RFC 3339 in UTC, durations end in
  `_seconds` or `_ms`. `null` means "not measured here".
- New keys can appear in any version. Scripts must ignore keys they do not know.
- **Tables are for people.** Their columns can change in any version.
- Nothing asks a question, so nothing blocks in a script.

| Exit code | Meaning |
| --- | --- |
| 0 | Done |
| 1 | Failed. `doctor` also returns 1 when a check fails |
| 2 | Wrong usage: unknown command, flag or argument |
| 3 | The daemon is not running |

## Output

Tables have an upper-case header, two spaces between columns, and numbers aligned to the right. A dash means
"not measured". The header names the memory measure, because it differs between systems.

```text
$ mosaic agents list
ID            AGENT        PID    PROCS  MEMORY PSS   CPU  STARTED  PROJECT
3f9a1c2e07bd  claude-code  81234      7     412 MiB   38%  2h 14m   ~/code/api
b81e44f0a92c  codex        90412      2     198 MiB    0%  12m      ~/code/web

$ mosaic agents inspect 9999
mosaic: no agent matches "9999"
See every recorded agent with: mosaic agents list --all
```

- Sizes are binary: KiB, MiB, GiB, with three significant digits.
- Paths under the home directory start with `~`.
- Text that comes from processes is cleaned of control characters before it is printed.
- `monitor` uses the alternate screen, so the scrollback stays intact. When stdout is not a terminal, it
  prints one table and exits.

## Error messages

The first line says what failed, in the words of the user's task. A second line says what to do. Internal
details follow only where they help to fix the problem.

| Instead of | MOSAIC prints |
| --- | --- |
| `dial unix …: connect: no such file or directory` | `the daemon is not running` and `Start it with: mosaic daemon start` |
| `toml: undecoded keys ["sampling.intervall"]` | `config.toml: unknown key "sampling.intervall"` |
| `access denied` | What was tried, on which path, and which permission is missing |

## Configuration

The file is optional and MOSAIC never writes it. `mosaic doctor` prints its location. Unknown keys and values
out of range are errors, so a typing mistake cannot be ignored silently.

```toml
# These are the defaults.
log_level = "info"          # debug, info, warn, error

[sampling]
interval = "5s"             # time between scans, 1s to 5m
record_every = "30s"        # time between stored samples, at least one interval, at most 1h

[storage]
retention_days = 7          # 1 to 3650
max_size_mib = 256          # 16 to 65536

# Agents that MOSAIC does not know. Repeat the block for each one.
[[agents]]
name = "aider"              # lower case letters, digits and dashes
programs = ["aider"]        # program or script names, without a path and without .exe
data_dirs = ["~/.aider"]    # optional, measured by "storage status", never modified
```

| Environment variable | Effect |
| --- | --- |
| `MOSAIC_HOME` | One directory for state and configuration. Useful for tests and for a second instance |

A changed configuration takes effect when the daemon is restarted.
