# Security

[SECURITY.md](../../SECURITY.md) is the promise: what MOSAIC reads and stores, which rights it uses, and which threats
it answers. This page is for the people who keep that promise. It names the places where a small change would break it.

## The boundary is the user account

Whoever can open the state directory on Linux, or the pipe on Windows, is the user and may ask for everything. The API
has no token and no rights of its own ([ADR 0002](../adr/0002-local-ipc.md)).

- **Agents are inside the boundary.** They run as the same user and can call every endpoint, `POST /v1/shutdown`
  included. That is acceptable while the daemon only observes. It is not enough for an endpoint that
  [changes an agent](06_policy-and-safety.md#before-mosaic-may-change-an-agent).
- **Linux: the directory protects the socket.** A directory that is open to others is refused and not corrected,
  because `MOSAIC_HOME` can point to any directory, and its permissions may be intended.
- **Windows: anybody can create a pipe with any name.** So the client checks who owns the pipe before it sends
  anything. The daemon names the owner explicitly. An elevated process would otherwise create a pipe that belongs to the
  group of administrators, and every client would refuse it.
- **Nothing listens on the network and nothing connects to it.** Remote access needs its own authenticated channel and
  a new decision record, not another address for this one.

## Command lines hold secrets

Prompts and keys are often passed as arguments. They are read to recognise an agent and must not travel any further.

- **They leave `internal/platform` only in `Process.Args`,** and the matcher in `internal/agent` is its only reader.
  Never log or print a whole `Process`, because its arguments come along.
- **A name can be a command line too**, because some programs write all their arguments
  [into `argv[0]`](04_workload-lifecycle.md#discovery). Only `programName` in
  [process_linux.go](../../internal/platform/process_linux.go) turns it into a name.
- **systemd writes them to its journal.** It describes a unit that has no description with the command, and logs that
  when the unit starts (**measured**, `systemd-run --scope`). So every unit that MOSAIC starts for an agent needs a
  `--description` without arguments.
- **On Windows the daemon keeps them in memory.** Reading them at every scan would be slow, so those of a possible agent
  or an interpreter stay there for as long as the process lives. They are not stored, logged or returned, but a memory
  dump of the daemon would contain them.

## Text from processes is untrusted

- A name or a path can contain terminal commands and line breaks. Text output goes through `sanitize`, and a new column
  needs it as well. `--json` is for programs: it escapes line breaks and the escape character, and little else.
- No path is built from such text without a check. The cgroup of a process is text too: outside of our namespace it
  begins with `/..`.
- systemd replaces variables in a command that it starts, and a path can contain a dollar sign. `launchService` escapes
  it.

## Rights

- **Windows: `PROCESS_QUERY_LIMITED_INFORMATION` and nothing more.** `GetProcessMemoryInfo` and `GetProcessTimes` need
  only that. Opening many processes with `PROCESS_VM_READ` alarms anti-cheat software. A fact that would need more is
  reported as missing.
- **Files are private from the first moment.** SQLite and systemd would create theirs with permissions for others, so
  MOSAIC creates the database and the log before they can.

## Sources

- Windows:
  [named pipe security](https://learn.microsoft.com/windows/win32/ipc/named-pipe-security-and-access-rights)
