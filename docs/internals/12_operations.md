# Operations

How to run MOSAIC while you work on it, how to find out what is wrong, and how to get it going again. The steps are in
the runbooks: [Development](../operations/development.md) for setup, tests and recipes, and
[Release](../operations/release.md) for publishing.

## A private instance

`MOSAIC_HOME` separates the state, the configuration, the locks, the socket or pipe, and the name of the systemd unit.
So a build can run next to the daemon that you use every day. [Try a build](../operations/development.md#try-a-build)
has the commands. Both daemons look at the same machine and find the same agents. Take the short directory of
`mktemp -d`, because on Linux the path of a socket is limited to 107 bytes.

## Finding out what is wrong

1. `mosaic doctor` checks everything from the machine to the daemon, and works without a daemon.
2. `mosaic daemon status` lists current problems as warnings. A warning disappears when its cause is gone. The one
   about a damaged database stays until the next start.
3. `daemon.log` in the state directory has one JSON object per line. A problem is logged when it begins and when it is
   solved, not at every scan. When the Go runtime crashes, its output is in the same file, as plain text.
4. `mosaic events` shows what happened to agents and to MOSAIC itself, also before the last restart.
5. On Linux with systemd the daemon is a transient unit of your user. `systemctl --user list-units 'mosaic*'` finds it.
   With `MOSAIC_HOME` its name ends in a hash of the directory. After it ended, systemd forgets it, so look into the
   log.

## When something fails

| Failure | Behaviour |
| --- | --- |
| A process disappears while being read | Normal. It is skipped |
| A process cannot be measured | Counted in `unmeasured_processes` |
| A scan fails | Logged, counted in `daemon status`, retried at the next interval |
| The disk is full or a write fails | Observation continues, the error is visible in `daemon status`. [Persistence](07_persistence.md#when-a-write-fails) says what is lost |
| The daemon was down while an agent exited | The run is closed on the next start. The exit is known to lie between `last_seen_at` and `exited_at` |
| Invalid configuration | The daemon does not start. The message names the key |
| The clock is set back | Recording goes on. The CPU rate of that scan is unknown, the total stays right |
| The state directory is deleted while the daemon runs | The daemon ends, because nobody could reach it any more |

## Recovery

- **After a crash there is nothing to clean up.** The system releases the lock, and the next daemon replaces the socket.
- **Never delete `daemon.lock` to make a start work.** The lock belongs to the file, not to its name. On Linux a second
  daemon then starts with a new file, takes over the socket and opens the same database, and the first one goes on where
  nobody can reach it.
- **The daemon does not stop.** `daemon stop` gives up after 15 seconds and names the PID. Every command gives up
  after 10 seconds if the daemon does not answer at all, for example because it is frozen. The PID is then in the last
  `answering clients` entry of `daemon.log`, and on Linux `systemctl --user stop <unit>` ends exactly the right
  process. Never end it by name: a second instance, or the agent you work with, can match too.
- **The version changed.** The old daemon keeps running after an upgrade. `doctor` says so. Stop it and start it again.
- **The database was damaged.** It is next to the new one as `mosaic.db.damaged-<time>`. MOSAIC never deletes it, so
  delete it yourself when you do not need it.
- **The database is from a newer version.** Install that version, or move the state directory away.
