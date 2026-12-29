# Performance

MOSAIC is made for machines that are short of resources, so it must not become one of their problems. What it costs is
in the [benchmarks](../../benchmarks/README.md#results). There is no fixed budget. A change is compared with the version
before it, on the same machine and on the same day.

## Where a read belongs

MOSAIC costs what a scan costs, and a scan costs the number of processes times what is read for each one. So the first
question about a new value is how often it has to be read:

| What it is for | Read it in | How often |
| --- | --- | --- |
| Deciding who belongs to whom | `Reader.Processes` | Every process, every scan |
| Measuring an agent | `Reader.Memory` | Processes of agents, every scan |
| Something that stays the same during a run | `Reader.Describe` | Once per run |
| Something that can take seconds, such as the size of a directory | The command that shows it | When a person asks |

- **Measured**: for a process of 250 MiB, `/proc/PID/smaps_rollup` (PSS) takes about 700 µs, and `/proc/PID/stat`
  takes 7 µs. PSS is read for agent processes only.
- On Windows the command line and the type of a program are slow to read. They are read for names that could be an
  agent, and once per process. That is what the argument of `Processes` is for, and why Linux ignores it.

## Everything that grows has a limit

The log, the changes that wait for the database, the history, one answer of the API and, on Linux, the part of a command
line that is read: each has a limit next to its code. An agent that exited leaves the memory of the daemon together with
its last process. The daemon is meant to run for weeks, so a new buffer, cache or list needs a limit too, and a decision
about what is lost when it is full.

## Measuring

- `mosaic daemon status` shows what the daemon uses itself, and how long a scan takes on this machine.
- `go test -run '^$' -bench . ./internal/platform` measures one process list and one memory reading.
- The [Stress Lab](../../benchmarks/README.md#mosaic-stress-lab) measures everything together, and only its numbers are
  [published](../../benchmarks/README.md#rules-for-a-published-number). Every question to the daemon adds to its cost,
  so the lab asks once, at the end.
- With its default settings the lab needs more than 1 GiB of memory. Check what is free first, and use `-agents` to make
  it smaller.
