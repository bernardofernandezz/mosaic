# Decision records

One file for each decision that is hard to reverse: the context, the decision, and what follows from it. A record is
replaced by a new one, not rewritten.

| Record | Decision |
| --- | --- |
| [0001](0001-single-binary.md) | One binary for the CLI and the daemon |
| [0002](0002-local-ipc.md) | HTTP and JSON over a Unix socket or a named pipe |
| [0003](0003-management-starts-at-launch.md) | Limits only for agents that MOSAIC started |
| [0004](0004-capabilities-carry-semantics.md) | Capabilities say what an operation does, not only that it exists |
| [0005](0005-memory-has-no-single-number.md) | Memory measures stay separate |
| [0006](0006-sqlite-without-cgo.md) | SQLite through a pure Go driver |
| [0007](0007-lifecycle-axes.md) | Lifecycle as separate axes, runs separate from sessions |
| [0008](0008-native-os-interfaces.md) | Direct operating system calls instead of a wrapper library |
| [0009](0009-discovery-by-program-name.md) | Discovery by program name |

A new record copies the headings of an existing one and takes the next number.
