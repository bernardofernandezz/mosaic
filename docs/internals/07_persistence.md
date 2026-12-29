# Persistence

Everything MOSAIC writes lives in one [private directory](../user/configuration.md#files). What it knows about agents
is in one SQLite database there, and only the daemon opens it. The command line asks the daemon. The choice of SQLite
and of the driver is in [ADR 0006](../adr/0006-sqlite-without-cgo.md).

## Tables

| Table | Content | Removed |
| --- | --- | --- |
| `agents` | One row per run: identity, integration, phase, project directory, times | Retention age after exit |
| `samples` | Memory, CPU and process count per agent, every 30 s | Retention age, or oldest first when the size limit is reached |
| `events` | Audit log: agents, daemon start and stop, clean-up, recovery | Retention age |

- SQLite in WAL mode. A write is all or nothing, and a crashed daemon loses at most one sample.
- A damaged database is **moved aside, never deleted**, and the move is reported by `daemon status`.
- A database from a newer MOSAIC is refused. MOSAIC does not guess at an unknown schema.

Checkpoints and artifacts will be [files next to the database](05_checkpointing.md#where-it-is-stored) (v0.4.0). Data
that belongs to providers is measured by `storage status` and never modified.

## Data classes

Every file or record that MOSAIC touches belongs to one class, and clean-up must respect it.

| Class | Example | MOSAIC may |
| --- | --- | --- |
| Ephemeral and reconstructible | Resource samples | Delete by retention |
| Persistent but replaceable | Finished runs, the audit log | Delete by retention, after the retention age |
| Critical and recoverable | Checkpoints (v0.4.0), a damaged database | Never delete automatically |
| Provider-managed | Transcripts, sessions, caches of an agent | Measure only |

Data that fits no class is treated as critical.

## Changing the schema

- A migration is added at the end and never edited after a release. It runs in one transaction with its version number,
  so a crash leaves either the old or the new schema. There is no way down.
- **Opening must not change a database that is then refused.** Otherwise trying an old version once would change the
  data of the newer one. This is why `auto_vacuum` is set for an empty file only. A migration cannot add it later: an
  existing database needs a `VACUUM` for that, and SQLite refuses it inside a transaction.
- There is one migration so far, so an upgrade has never happened. The second one needs a test that begins with a
  database of the first version.

## One connection

Readers and the writer share a single connection. Code that starts a query while it still holds the rows of another one
waits for itself. So `query` in [read.go](../../internal/storage/read.go) collects all rows before it returns, and no
open result leaves the package.

For the same reason nothing slow happens inside a transaction. While one is open, every request that needs the database
waits.

## When a write fails

Observation matters more than history, so a full disk does not stop the daemon. Runs and events wait in memory and are
written later. Their number is limited, and the oldest are lost first. Samples do not wait. The next one carries the
peak since the last sample that was stored. `daemon status` shows the error until a write succeeds.

## Retention

- Age applies to everything. Size applies to samples only, so a database that is full of something else stays above
  its limit.
- A run that has not exited always stays.
- The limit counts content. The size in `storage status` is that of the files, with free pages and the write-ahead log,
  so it can be higher than the limit.
- A damaged database that was moved aside counts for neither. It stays until the user deletes it.
