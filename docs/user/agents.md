# Agents

See which coding agents run, what each one uses, and what it left behind. These commands ask the [daemon](daemon.md).
Without it, `mosaic discover` prints a list too, but it cannot know CPU, history and leftovers.

## The list

```text
$ mosaic agents list
ID            AGENT        STATE       PID  PROCS  MEMORY PSS  CPU     AGE  PROJECT
3f9a1c2e07bd  claude-code  running   81234      7     412 MiB  38%  2h 14m  ~/code/api
5d02b7719ae4  └ codex      running   81990      2     198 MiB   3%     12m  ~/code/api
b81e44f0a92c  opencode     leftover  70412      1    61.0 MiB   0%   3h 5m  ~/code/web
```

- An agent that another agent started is listed below it. Its memory is not part of the line above.
- The header names the memory measure, because it differs between systems. `inspect` shows all of them and says
  what each one means.
- A dash means "not measured".
- Sizes are binary: KiB, MiB, GiB. 100% CPU is one full CPU.
- The CPU column is called `CPU AT LEAST` on Windows. Windows does not tell the time of children that have ended,
  so the real number can be far higher.

`mosaic agents list --all` adds recorded runs that ended. If an agent is missing, see
[Troubleshooting](troubleshooting.md#an-agent-is-missing).

## Leftovers

`leftover` means that the agent exited and some of its processes still run. They stay in the list until they are gone,
and `inspect` shows their names and PIDs. MOSAIC does not end them. Whether one is still needed is your decision.

MOSAIC knows whose processes they are only if the daemon ran before the agent exited.

## One agent

```sh
mosaic agents inspect 3f9a               # processes, every measure, history, events
mosaic agents history 3f9a --since 24h   # recorded samples
```

An agent ID can be shortened to any unique prefix of at least 4 characters. It stands for one run of the agent. If you
continue the conversation later, that is a new run with a new ID.

## Live view

`mosaic monitor` draws the list again and again, below a line with the CPU and memory of the whole machine. Ctrl+C ends
it. The numbers are as old as the last scan of the daemon. When stdout is not a terminal, it prints one table and exits.

## Disk space

`mosaic storage status` shows how much the transcripts and caches of each kind of agent take. MOSAIC only measures them.
It never changes or deletes a file of an agent.
