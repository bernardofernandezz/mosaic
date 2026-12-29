# Security

## Reporting a vulnerability

Use **Report a vulnerability** in the Security tab of the GitHub repository. Please do not open a public
issue. MOSAIC is before v1.0.0, so only the latest release gets fixes.

## What v0.0.1 can and cannot do

v0.0.1 observes. There is no code in it that signals, suspends, limits, moves or ends an agent's process,
and none that writes to a cgroup or a job. The only processes it starts are its own daemon and, on Linux,
`systemd-run` to launch that daemon. The only process it stops is its own daemon.

## Privileges

MOSAIC runs as your user. It does not need root or Administrator, and it has no setuid file, driver or
system service. **No operation in v0.0.1 is privileged.** Started as root it would observe root's
processes, so `doctor` warns about it.

| Resource | Access |
| --- | --- |
| `/proc`, `/sys/fs/cgroup` | Read |
| The systemd manager of your user | Ask it to start the daemon |
| Windows processes | `PROCESS_QUERY_LIMITED_INFORMATION`, and `TOKEN_QUERY` to learn whose process it is. Never `PROCESS_VM_READ`, `PROCESS_TERMINATE` or `SeDebugPrivilege` |
| Windows: the executable of a program that could be an agent | Read its header, to tell console programs from desktop apps |
| The state directory | Read and write |
| The configuration file | Read |
| Provider data directories | Read names and sizes, only when you run `storage status` |

The install scripts are not part of the program. They download it and its checksum from GitHub over HTTPS and write one
file: `~/.local/bin/mosaic`, or `%LOCALAPPDATA%\Programs\mosaic\mosaic.exe`. On Windows they also add that directory to
the `PATH` of your user. They stop no process. The checksum finds a damaged download. It comes from the same place as the
program, so it does not protect against a release that somebody else replaced. For that, check the
[attestation](https://docs.github.com/en/actions/how-tos/secure-your-work/use-artifact-attestations/use-artifact-attestations):
`gh attestation verify <file> --repo bernardofernandezz/mosaic`.

Later versions will add operations that change processes. Each one will be listed here, will be off by
default and will need your consent.

## Threat model

Protected: your processes, the list of your projects, and the history of your work.

| Threat | Answer |
| --- | --- |
| Another user of the machine connects to the daemon | Linux: the socket is inside a `0700` directory that you own, and MOSAIC refuses to start if the directory is open to others. Windows: the pipe's access list contains only you |
| Another program answers in place of the daemon | Linux: only you can create the socket. Windows: the client checks who owns the pipe before sending anything |
| A machine on the network or a web page connects | There is no network listener. The pipe rejects remote clients |
| A PID is reused and data goes to the wrong agent | Identity includes the start time, and it is checked again after every measurement |
| A process has a hostile name or directory | Names are data. They are never executed or used in a path, and control characters are removed before printing, so a file name cannot send commands to your terminal |
| A hostile agent ID in a request | IDs are hexadecimal, checked before use, and passed to SQLite as parameters |
| A damaged database or configuration | The database is moved aside, not deleted. An invalid configuration stops the start |
| The log or the database fills the disk | Both have a size limit |

Not protected against:

- A program that already runs as you. It can read the same files and connect to the same socket.
- Root or Administrator.
- A process that pretends to be an agent by its name. Discovery is not authentication, and nothing in MOSAIC
  may treat it as such.

## What is stored

In the state directory: integration name, executable path, project directory, PID and start time, resource
measurements, and events such as "agent exited". An event can name a process that the agent left behind.

Only you can read it. On Linux MOSAIC refuses a directory that is open to others. On Windows it sets the
permissions when it creates the directory. If you point `MOSAIC_HOME` to one that exists, its permissions
stay as they are and are not checked.

**Never stored, logged or returned by the API:** command lines, environment variables, prompts, model output,
credentials, and the contents of provider files. Command lines are read to recognise an agent and then
dropped, because prompts and keys are often passed as arguments. The name of a process is taken in a way that
cannot include its arguments.

Nothing leaves the machine. MOSAIC has no telemetry, no update check and no network client.

## Integrity and recovery

- SQLite transactions make each write all or nothing.
- The database is checked at every start. If it is damaged, it is renamed to `mosaic.db.damaged-<time>`, a new
  one is created, and `daemon status` reports it.
- One daemon per state directory, held by a file lock that the system releases if the daemon crashes.

## Audit log

`mosaic events` shows what MOSAIC noticed and what it did: agents that started and exited, daemon starts and
stops, data removed by retention, and database recovery. Retention also applies to the log itself.
