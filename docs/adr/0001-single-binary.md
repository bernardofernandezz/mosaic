# 0001. One binary for the CLI and the daemon

Accepted, 2026-12-28.

## Context

The common design is a program for the user, `mosaic`, and another one for the daemon, `mosaicd`. Two
binaries can be installed at different versions, and `go install …/cmd/mosaic@latest` installs only one
of them, which would leave a CLI that cannot start its own daemon. The argument for two binaries is a
lighter CLI. Measured, linking SQLite moves start-up from 1.00 ms to 1.45 ms.

## Decision

One binary, `mosaic`. The daemon is `mosaic daemon run`, and `mosaic daemon start` starts it in the
background.

## Consequences

- The CLI and the daemon it starts always have the same version. `doctor` still compares them, because a
  daemon keeps running after an upgrade.
- The process list shows `mosaic daemon run`.
- If the daemon ever needs privileges the CLI must not have, this has to be split. Nothing planned does.
