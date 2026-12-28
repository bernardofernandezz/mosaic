# 0002. HTTP and JSON over a Unix socket or a named pipe

Accepted, 2026-12-28.

## Context

The CLI needs a request-and-answer channel to the daemon. TypeScript plugins will need the same one. It
must be reachable only by the user who owns the daemon.

- A TCP port on localhost is open to every user of the machine and to web pages in a browser. It needs a
  token, and the token needs storage.
- Windows supports `AF_UNIX`, but Node on Windows can only connect to named pipes.
- gRPC adds a code generator and a large dependency for about ten requests.

## Decision

`net/http` with JSON, over a Unix socket on Linux and a named pipe on Windows. Permissions come from the
operating system:

- Linux: the socket lives in the state directory, which must have mode `0700` and belong to the user.
- Windows: the pipe's access list names the current user only, remote clients are rejected, and the
  client checks that the pipe belongs to the same user before it sends anything.

The path of the socket and the name of the pipe derive from the state directory. A terminal, a cron job
and an SSH session of the same user therefore reach the same daemon, which would not hold for
`$XDG_RUNTIME_DIR`.

## Consequences

- No port, no token, no certificate.
- `curl --unix-socket` works for debugging on Linux.
- Remote access is impossible by design. A distributed MOSAIC will need its own authenticated channel.
