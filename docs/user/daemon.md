# The daemon

The daemon is MOSAIC in the background. It looks at your agents every few seconds and records what they use, so you can
ask later. It never changes an agent.

## Start and stop

```sh
mosaic daemon start
mosaic daemon status    # version, scans, what it uses itself, warnings
mosaic daemon stop      # agents are not affected
```

The daemon does not start by itself after a logout or a restart. You can put `mosaic daemon start` into the
profile of your shell. If the daemon runs already, the command only says so.

On some systems the daemon ends together with the session or the program that started it. `start` then says so.

## What it records

- **Samples**: memory, CPU time and number of processes of each agent, at regular intervals, with the highest memory in
  between. See them with [`mosaic agents history`](agents.md#one-agent).
- **Events**: agents that started and exited, and what MOSAIC did itself. See them with `mosaic events`.

`mosaic storage status` shows how much there is. The [configuration](configuration.md) sets how often the daemon looks,
how long it keeps history, and how much space that may take. [Security](../../SECURITY.md#what-is-stored) lists what is
stored and what never is. [Files](configuration.md#files) says where it is, and how to forget all of it.

## What it costs

The line `uses` of `mosaic daemon status` shows what the daemon needs on your machine. The
[benchmarks](../../benchmarks/README.md#results) have measured numbers for Linux and Windows, and say how to repeat them.
