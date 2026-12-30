# User guide

MOSAIC shows which coding agents run on your machine, which processes belong to them, and how much memory and CPU they
use. This guide explains how it works and what to expect, and lists every page.

## How MOSAIC works

A system knows processes, not agents. MOSAIC looks at the processes of your user, finds the agents among them, and counts
every process that an agent started as part of that agent. There are two ways to look:

- **Once.** `mosaic discover` looks, prints the agents and ends.
- **All the time.** The [daemon](daemon.md) looks every few seconds in the background and records what it sees. Only the
  daemon can tell you what an agent used an hour ago, and what it left behind when it exited.

### Core concepts

- **Agent.** One running coding agent with every process that it started, such as compilers and tool servers.
- **Nested agent.** An agent that another agent started. It counts for itself.
- **Leftover.** A process that still runs after its agent exited.
- **Measure.** There is no single "memory used". MOSAIC names the measure with each number, and shows a dash for what it
  could not measure.

## What to expect

- **It only observes.** This version never limits, suspends or ends a process of an agent.
  [Security](../../SECURITY.md) says exactly what it can do and what it stores.
- **It sees what runs as you, on this system.** Other users, containers and the other side of WSL stay invisible. The
  [known limitations](platforms.md#known-limitations) have the whole list.
- **History begins with the daemon.** What happened before is unknown, and the daemon does
  [not start by itself](daemon.md#start-and-stop).
- **Linux and Windows do not measure the same.** [Platforms](platforms.md) shows the difference.
- **It needs no configuration.** You can still [change the defaults](configuration.md).

## Quickstart

1. [Install MOSAIC](install.md).
2. Start an agent as you always do, and run `mosaic discover`. It lists the agent.
3. Run `mosaic daemon start` to record in the background. From now on `mosaic agents list` shows
   [running agents and leftovers](agents.md), and `mosaic monitor` is the live view.
4. If something looks wrong, run `mosaic doctor`. [Troubleshooting](troubleshooting.md) has the next steps.

## Documentation index

### Setup

- [Install](install.md): with a script, by hand or with Go, and how to update and remove it
- [Configuration](configuration.md): settings, your own agents, environment variables, files
- [Platforms](platforms.md): what works on Linux, WSL2 and Windows, and known limitations

### Everyday use

- [Agents](agents.md): the list, leftovers, one agent in detail, the live view, disk space
- [The daemon](daemon.md): start and stop it, what it records, what it costs
- [Troubleshooting](troubleshooting.md): find out what is wrong, and get MOSAIC going again

### Reference

- [Commands](cli.md): what each one does, and which ones need the daemon
- [Scripts](scripts.md): what a script can rely on, exit codes, JSON keys
- [Security](../../SECURITY.md): access, stored data, threat model
- [Benchmarks](../../benchmarks/README.md): what observing costs, and how it is measured
