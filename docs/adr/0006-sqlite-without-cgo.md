# 0006. SQLite through a pure Go driver

Accepted, 2026-12-28.

## Context

MOSAIC stores runs, samples and events. It needs atomic writes, recovery after a crash, and queries by
time. Both systems must build from one machine without a C toolchain.

| | `modernc.org/sqlite` | `ncruces/go-sqlite3` | `mattn/go-sqlite3` |
| --- | --- | --- | --- |
| cgo | no | no | yes |
| Memory after 20k inserts | 11.6 MB | 13.2 MB | not measured |
| Binary | 6.6 MB | 7.7 MB | not measured |
| Linked modules | 8 | 4 | 1 |

## Decision

`modernc.org/sqlite`, one database file, WAL mode, `synchronous=NORMAL`, `STRICT` tables. Schema version in
`user_version`.

## Consequences

- `GOOS=windows go build` works anywhere. Tests need no compiler.
- `synchronous=NORMAL` can lose the last transactions on power loss, but not damage the file. For samples
  that is the right trade. Checkpoint metadata (v0.0.5) must use a full sync.
- Only `internal/storage` may import the driver, so replacing it stays a local change.
- Eight linked modules have to be watched. `govulncheck` runs in CI.
