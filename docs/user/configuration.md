# Configuration

MOSAIC works without a configuration file and never writes one. `mosaic doctor` prints where it looks for it.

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
programs = ["aider"]        # names of programs or scripts, without path and extension
data_dirs = ["~/.aider"]    # optional, measured by "storage status", never modified
```

An unknown key or a value out of range is an error that names the key, so a typing mistake cannot go unnoticed.
A change takes effect when the daemon is restarted.

## Your own agents

Claude Code, OpenAI Codex and OpenCode are found without configuration. For any other agent, add an `[[agents]]`
block. MOSAIC compares `programs` with the name of a process. For a script that runs in Node, Bun, Deno or Python,
that is the name of the script. `mosaic discover` shows at once whether it works.

## Environment variables

| Variable | Effect |
| --- | --- |
| `MOSAIC_HOME` | One directory for state and configuration. Use it for tests and for a second instance. Keep it short, because Linux limits the path of a socket to 107 bytes |
| `XDG_STATE_HOME`, `XDG_CONFIG_HOME` | Linux only. They move the two directories below |
| `CLAUDE_CONFIG_DIR`, `CODEX_HOME`, `XDG_DATA_HOME` | Where Claude Code, Codex and OpenCode keep their data, if you moved it. `mosaic storage status` measures it |

## Files

| | Linux | Windows |
| --- | --- | --- |
| State | `$XDG_STATE_HOME/mosaic`, by default `~/.local/state/mosaic` | `%LOCALAPPDATA%\mosaic` |
| Configuration | `$XDG_CONFIG_HOME/mosaic/config.toml`, by default `~/.config/mosaic/config.toml` | `%APPDATA%\mosaic\config.toml` |

The state directory holds the database `mosaic.db`, the log `daemon.log`, two lock files and, on Linux, the socket
`daemon.sock`. MOSAIC creates it so that only you can read it. [Security](../../SECURITY.md#what-is-stored) lists what
is recorded.

To forget everything that MOSAIC recorded, run `mosaic daemon stop` and delete the state directory.
