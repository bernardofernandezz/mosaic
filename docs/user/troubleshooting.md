# Troubleshooting

Find out what is wrong, and get MOSAIC going again. Nothing on this page affects your agents.

## Find out what is wrong

1. `mosaic doctor` checks everything from the machine to the daemon, and works without a daemon. It answers `ok`,
   `warning` or `failed` for each check. A warning names a limit or something to do, and MOSAIC still works.
2. `mosaic daemon status` lists current problems as warnings. A warning disappears when its cause is gone. The one
   about a damaged database stays until the next start.
3. `daemon.log` in the [state directory](configuration.md#files) has one JSON object per line. A problem is logged when
   it begins and when it is solved, not at every scan. When the Go runtime crashes, its output is in the same file, as
   plain text.
4. `mosaic events` shows what happened to agents and to MOSAIC itself, also before the last restart.
5. On Linux with systemd the daemon is a transient unit of your user. `systemctl --user list-units 'mosaic*'` finds it.
   With `MOSAIC_HOME` its name ends in a hash of the directory. After it ended, systemd forgets it, so look into the
   log.

If this does not help, [open an issue](https://github.com/bernardofernandezz/mosaic/issues/new/choose) with the output of
`mosaic doctor`. A wrong number is a bug too.

## An agent is missing

- The last table of `mosaic doctor` lists the programs that MOSAIC looks for. Any other agent has to be
  [in the configuration](configuration.md#your-own-agents).
- Some agents cannot be seen, such as those on the other side of WSL. The
  [known limitations](platforms.md#known-limitations) list them.

## The daemon does not start

`mosaic daemon start` prints the reason.

- **The configuration is invalid.** The message names the key.
- **On Linux, the state directory is open to other users.** The message has the `chmod` command that closes it.
- **The database is from a newer version.** Install that version, or move the state directory away.

After a crash there is nothing to clean up. The system releases the lock, and the next daemon replaces the socket.

**Never delete `daemon.lock` to make a start work.** The lock belongs to the file, not to its name. On Linux a second
daemon then starts with a new file, takes over the socket and opens the same database, and the first one goes on where
nobody can reach it.

## The daemon does not stop

`daemon stop` gives up after 15 seconds and names the PID. Every command gives up after 10 seconds if the daemon does not
answer at all, for example because it is frozen. The PID is then in the last `answering clients` entry of `daemon.log`,
and on Linux `systemctl --user stop <unit>` ends exactly the right process.

Never end it by name: a second instance, or the agent you work with, can match too.

## The old version still runs after an update

The daemon keeps running when the program is replaced. `doctor` says so. Stop it and start it again.

## The database was damaged

MOSAIC started a new one. The damaged one is next to it as `mosaic.db.damaged-<time>`. MOSAIC never deletes it, so delete
it yourself when you do not need it.

## When something fails

What MOSAIC does by itself:

| Failure | Behaviour |
| --- | --- |
| A process disappears while being read | Normal. It is skipped |
| A process cannot be measured | Counted in `unmeasured_processes`, and `inspect` says that the numbers are too low |
| A scan fails | Logged, counted in `daemon status`, retried at the next interval |
| The disk is full or a write fails | Observation continues, the error is visible in `daemon status`. [Persistence](../internals/07_persistence.md#when-a-write-fails) says what is lost |
| The daemon was down while an agent exited | The run is closed on the next start. The exit is known to lie between `last_seen_at` and `exited_at` |
| The clock is set back | Recording goes on. The CPU rate of that scan is unknown, the total stays right |
| The state directory is deleted while the daemon runs | The daemon ends, because nobody could reach it any more |
