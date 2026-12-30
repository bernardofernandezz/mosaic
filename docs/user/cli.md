# Commands

Every command, what it is for, and whether it needs the [daemon](daemon.md).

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

- How to read what they print: [Agents](agents.md)
- `--json`, its keys, and exit codes: [Scripts](scripts.md)
- When a command fails: [Troubleshooting](troubleshooting.md)
