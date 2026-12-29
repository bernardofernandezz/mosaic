# Command line style

How MOSAIC speaks to the person or the script that uses it. What each command does is in
[Commands](../user/cli.md).

1. **Say what was measured.** A number without its measure is not information: `412 MiB PSS`, not `412 MB`.
2. **Say what did not happen.** An operation that the system refused is an error, never a warning after a success
   message.
3. **The next step is in the message.** Every error names what to run or what to change.
4. **Dense, quiet, monochrome.** Tables, alignment and order carry the hierarchy. No colour, no emoji, no boxes, no
   banners, no spinner.
5. **The same everywhere.** A command has the same name, flags and JSON keys on Linux and Windows. What is not
   available is `null` or `unsupported`, not absent.

## Text

- A table has an upper-case header, two spaces between columns, and numbers aligned to the right.
- Sizes have three significant digits. A value that was not measured is a dash.
- Paths under the home directory start with `~`.
- Text that comes from a process is cleaned of control characters before it is printed.
- `monitor` uses the alternate screen, so the scrollback stays intact.

## Errors

The first line says what failed, in the words of the user's task. A second line says what to do. Internal details
follow only where they help to fix the problem.

| Instead of | MOSAIC prints |
| --- | --- |
| `dial unix …: connect: no such file or directory` | `the daemon is not running` and `Start it with: mosaic daemon start` |
| `toml: undecoded keys ["sampling.intervall"]` | `config.toml: unknown key "sampling.intervall"` |
| `access denied` | What was tried, on which path, and which permission is missing |
