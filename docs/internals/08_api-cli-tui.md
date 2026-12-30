# API, command line and live view

Three ways to ask the same daemon. The rules of MOSAIC are in `internal/agent` and `internal/daemon`. `internal/cli`
asks, formats and prints. The live view is `mosaic monitor`. It draws the table of agents again and again, and is not a
program of its own.

What each command does is in [Commands](../user/cli.md). What scripts can rely on is in [Scripts](../user/scripts.md).

## Local API

HTTP/1.1 with JSON over a Unix socket or a named pipe. There is no TCP listener. The API is **unstable** before
v1.0.0. Scripts should use `--json` on the command line.

| Request | Answer |
| --- | --- |
| `GET /v1/status` | Version, scan statistics, the daemon's own consumption, warnings |
| `GET /v1/capabilities` | Platform, capabilities, integrations |
| `GET /v1/host` | Host memory, CPU, pressure |
| `GET /v1/agents` | Running agents and leftovers. `?all=true` adds recorded runs |
| `GET /v1/agents/{id}` | One agent with processes, recorded history and events. A unique prefix is enough |
| `GET /v1/agents/{id}/samples` | Recorded samples |
| `GET /v1/events` | Audit log, newest first |
| `GET /v1/storage` | Size and row counts of the database |
| `POST /v1/shutdown` | Stops the daemon |

Errors are `{"error": "sentence that says what to do"}` with a matching status code. Who may connect is described in
[Security](../../SECURITY.md#threat-model).

## Contracts that are easy to break

- **A JSON tag is public.** The API and `--json` print the types of `internal/agent`, `internal/platform` and
  `internal/api` as they are. Renaming a tag there breaks scripts, although nothing in `internal/cli` changed.
- **The status of an error decides the exit code.** The command line turns 400 into exit code 2, wrong usage, and any
  other error of the daemon into 1. Use 400 only for something that the user typed.
- **A list must not be `null`.** Scripts were promised that they can always loop over one, and Go writes a nil slice as
  `null`. Start every list from an empty one.
- **The daemon can be older than the command line.** It keeps running after an upgrade, so a new command has to
  expect a daemon that does not know its endpoint. The answer is then 404, the same as for an unknown agent, and today
  the command line gives every 404 a hint about agents.
- **`discover` and `doctor` never need the daemon.** They are what a person runs when it does not work.

## Command line style

How MOSAIC speaks to the person or the script that uses it.

1. **Say what was measured.** A number without its measure is not information: `412 MiB PSS`, not `412 MB`.
2. **Say what did not happen.** An operation that the system refused is an error, never a warning after a success
   message.
3. **The next step is in the message.** Every error names what to run or what to change.
4. **Dense, quiet, monochrome.** Tables, alignment and order carry the hierarchy. No colour, no emoji, no boxes, no
   banners, no spinner.
5. **The same everywhere.** A command has the same name, flags and JSON keys on Linux and Windows. What is not
   available is `null` or `unsupported`, not absent.

### Text

- A table has an upper-case header, two spaces between columns, and numbers aligned to the right.
- Sizes have three significant digits. A value that was not measured is a dash.
- Paths under the home directory start with `~`.
- Text that comes from a process is cleaned of control characters before it is printed.
- `monitor` uses the alternate screen, so the scrollback stays intact.

### Errors

The first line says what failed, in the words of the user's task. A second line says what to do. Internal details
follow only where they help to fix the problem.

| Instead of | MOSAIC prints |
| --- | --- |
| `dial unix …: connect: no such file or directory` | `the daemon is not running` and `Start it with: mosaic daemon start` |
| `toml: undecoded keys ["sampling.intervall"]` | `config.toml: unknown key "sampling.intervall"` |
| `access denied` | What was tried, on which path, and which permission is missing |
