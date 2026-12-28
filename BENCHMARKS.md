# Benchmarks

MOSAIC v0.0.1 observes. It does not reduce the consumption of any agent, and no text in this repository may
claim that it does. What can be measured today is the baseline that later versions have to beat, and the cost
of observing it.

## MOSAIC Stress Lab

The suite lives in [benchmarks/stresslab](benchmarks/stresslab). It starts synthetic agents: real processes
that allocate memory, start children, use CPU in bursts and wait, following a fixed schedule. Real agents are
not used, because their consumption depends on a model's answers and cannot be repeated.

```sh
go run ./benchmarks/stresslab                                 # both modes, 8 agents, 3 runs of 60 s each
go run ./benchmarks/stresslab -agents 16 -duration 2m -runs 5
```

Each agent holds 96 MiB and has a helper that holds 32 MiB for as long as the agent lives, like a tool server.
Every 5 seconds it starts a child that fills 48 MiB, hashes 1000 MiB and ends, like a compiler. The modes take
turns, so that whatever else happens on the machine affects them equally.

| Mode | What runs | Status |
| --- | --- | --- |
| `baseline` | Agents without any control (mode A of the brief) | v0.0.1 |
| `observed` | The same agents with the MOSAIC daemon watching them | v0.0.1 |
| `limited` | System limits without decisions (mode B) | v0.2.0 |
| `managed` | MOSAIC limits and lifecycle (mode C) | v0.2.0 |

Asking for a mode that does not exist is an error. It never falls back to another one.

## Metrics

| Metric | How it is measured | Since |
| --- | --- | --- |
| Peak and average memory of the agents | Sum of the additive measure (PSS on Linux, private working set on Windows) at each sample | v0.0.1 |
| CPU of the agents | Processor time from start to end, children included, as the system counts it | v0.0.1 |
| CPU that MOSAIC attributed | What the daemon assigned to the agents, divided by the real value above | v0.0.1 |
| Pressure | PSI `some` for CPU and memory, Linux only | v0.0.1 |
| Agents per GiB | Agents divided by their average memory | v0.0.1 |
| Task completion rate | Agents that finished their schedule, divided by agents started | v0.0.1 |
| Daemon overhead | Memory and CPU of the daemon, and the time one scan takes | v0.0.1 |
| Storage overhead | Size of the database after the run | v0.0.1 |
| OOM events | `memory.events` of the managed groups | v0.2.0 |
| Resume latency | From the resume command to the confirmation of the provider | v0.4.0 |
| Long-term accumulation | An eight-hour run, processes and memory left at the end | v0.3.0 |

## Rules for a published number

1. It comes with the machine, the operating system, the commit, the command and the number of runs.
2. It is the median of at least three runs, with the lowest and the highest.
3. It is compared only with runs from the same machine on the same day.
4. A mode that performs worse is published too.
5. Numbers from WSL2 are labelled WSL2. They are not Linux numbers.

## Results

### v0.0.1

One machine, 2026-12-28: Intel Core i7-12700T with 20 logical CPUs, Windows 10.0.26300, and WSL2 on the same
machine with 15.5 GiB. Go 1.26.12.

**Observing did not change what the agents used.** With and without the daemon, the ranges of their memory and
CPU time overlap on both systems.

| What the daemon costs | WSL2 | Windows |
| --- | ---: | ---: |
| Memory, median | 17.6 MiB PSS | 6.9 MiB private |
| CPU, median | 0.39% of one CPU | 0.68% of one CPU |
| One scan, median | 21 ms for 40 processes | 18 ms for 16 processes |

**On Windows most CPU time of short-lived children is missed.** In this workload the children live for less
than a second, and scans are 5 seconds apart. MOSAIC saw 98% of the CPU time on WSL2 and 15% on
Windows, which does not add the time of a finished child to its parent. The command line calls the Windows
number a lower bound. A job would count everything, and that needs a managed start (v0.2.0).

These runs are short, so they say nothing about long-term accumulation. Real agents were also running on the
WSL2 side. The daemon measured them too, so its cost there includes them. Memory cannot be compared between the
systems, because PSS and private working set are different measures.

#### WSL2, commit `6da6bd2`

`stresslab -agents 8 -duration 30s -runs 5`

| Mode `baseline` | Median | Lowest | Highest |
| --- | ---: | ---: | ---: |
| Agents that finished (%) | 100 | 100 | 100 |
| Memory of the agents, average (MiB) | 1070 | 1068 | 1074 |
| Memory of the agents, peak (MiB) | 1126 | 1126 | 1126 |
| Agents per GiB | 7.655 | 7.629 | 7.668 |
| CPU time of the agents (s) | 19.1 | 18.7 | 20.72 |
| Pressure, CPU some (%) | 0 | 0 | 0.05862 |
| Pressure, memory some (%) | 0 | 0 | 0 |

| Mode `observed` | Median | Lowest | Highest |
| --- | ---: | ---: | ---: |
| Agents that finished (%) | 100 | 100 | 100 |
| Memory of the agents, average (MiB) | 1067 | 1067 | 1074 |
| Memory of the agents, peak (MiB) | 1126 | 1125 | 1126 |
| Agents per GiB | 7.677 | 7.628 | 7.681 |
| CPU time of the agents (s) | 18.33 | 17.8 | 20 |
| Pressure, CPU some (%) | 0 | 0 | 0 |
| Pressure, memory some (%) | 0 | 0 | 0 |
| CPU time that MOSAIC attributed (%) | 98.46 | 95.84 | 98.67 |
| Daemon, memory (MiB) | 17.59 | 17.5 | 18.33 |
| Daemon, CPU (% of one CPU) | 0.3864 | 0.3475 | 0.4249 |
| Daemon, one scan (ms) | 20.68 | 17.8 | 21.74 |
| Daemon, processes measured | 40 | 38 | 50 |
| Daemon, database (KiB) | 76.45 | 76.45 | 76.45 |

#### Windows, commit `07a03dd`

`stresslab -agents 8 -duration 30s -runs 3`

| Mode `baseline` | Median | Lowest | Highest |
| --- | ---: | ---: | ---: |
| Agents that finished (%) | 100 | 100 | 100 |
| Memory of the agents, average (MiB) | 1128 | 1125 | 1129 |
| Memory of the agents, peak (MiB) | 1177 | 1177 | 1178 |
| Agents per GiB | 7.259 | 7.255 | 7.282 |
| CPU time of the agents (s) | 19.89 | 18.25 | 20.7 |

| Mode `observed` | Median | Lowest | Highest |
| --- | ---: | ---: | ---: |
| Agents that finished (%) | 100 | 100 | 100 |
| Memory of the agents, average (MiB) | 1126 | 1124 | 1129 |
| Memory of the agents, peak (MiB) | 1177 | 1177 | 1177 |
| Agents per GiB | 7.274 | 7.253 | 7.29 |
| CPU time of the agents (s) | 20.14 | 18.17 | 20.45 |
| CPU time that MOSAIC attributed (%) | 15.13 | 15.05 | 16.85 |
| Daemon, memory (MiB) | 6.859 | 6.691 | 6.887 |
| Daemon, CPU (% of one CPU) | 0.684 | 0.6223 | 0.7463 |
| Daemon, one scan (ms) | 17.99 | 16.31 | 18.52 |
| Daemon, processes measured | 16 | 16 | 16 |
| Daemon, database (KiB) | 60.36 | 60.36 | 60.36 |
