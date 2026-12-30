# Benchmarks

MOSAIC v0.0.1 observes. It does not reduce the consumption of any agent, and no text in this repository may
claim that it does. What can be measured today is the baseline that later versions have to beat, and the cost
of observing it. The [results](#results) are at the end.

## MOSAIC Stress Lab

[stresslab](stresslab) starts synthetic agents: real processes that allocate memory, start children, use CPU in
bursts and wait, following a fixed schedule. Real agents are not used, because their consumption depends on a
model's answers and cannot be repeated.

```sh
go run ./benchmarks/stresslab                                 # both modes, 8 agents, 3 runs of 60 s each
go run ./benchmarks/stresslab -agents 16 -duration 2m -runs 5
```

Each agent holds 96 MiB and has a helper that holds 32 MiB for as long as the agent lives, like a tool server.
Every 5 seconds it starts a child that fills 48 MiB, hashes 1000 MiB and ends, like a compiler. The modes take
turns, so that whatever else happens on the machine affects them equally.

| Mode | What runs | Since |
| --- | --- | --- |
| `baseline` | Agents without any control | v0.0.1 |
| `observed` | The same agents with the MOSAIC daemon watching them | v0.0.1 |
| `limited` | System limits without decisions | v0.0.3 |
| `managed` | MOSAIC limits and lifecycle | v0.0.3 |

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
| OOM events | `memory.events` of the managed groups | v0.0.3 |
| Resume latency | From the resume command to the confirmation of the provider | v0.0.5 |
| Long-term accumulation | An eight-hour run, processes and memory left at the end | v0.0.4 |

## Rules for a published number

1. It comes with the machine, the operating system, the commit, the command and the number of runs.
2. It is the median of at least three runs, with the lowest and the highest.
3. It is compared only with runs from the same machine on the same day. The same program needed 18 ms for one
   scan on Windows on one day, and 56 ms on the next.
4. A mode that performs worse is published too.
5. Numbers from WSL2 are labelled WSL2. They are not Linux numbers.

## Results

### v0.0.1

One machine, 2026-12-29: Intel Core i7-12700T with 20 logical CPUs, Windows 10.0.26300, and WSL2 on the same
machine with 15.5 GiB. Go 1.26.12. The programs are built from commit `19dd421`, and the command on both sides is
`stresslab -agents 8 -duration 30s -runs 3`.

**No effect on the agents could be measured.** With and without the daemon, the ranges of their memory and CPU
time overlap on both systems.

| What the daemon costs | WSL2 | Windows |
| --- | ---: | ---: |
| Memory, median | 17.9 MiB PSS | 6.9 MiB private |
| CPU, median | 0.62% of one CPU | 1.4% of one CPU |
| One scan, median | 29 ms | 51 ms |

A scan looks at every process of the machine, and measures the memory of those that belong to agents. That was 37 of
about 100 on WSL2 and 16 of about 325 on Windows.

**On Windows most CPU time of short-lived children is missed.** In this workload the children live for less
than a second, and scans are 5 seconds apart. MOSAIC saw 99% of the CPU time on WSL2 and 15% on
Windows, which does not add the time of a finished child to its parent. The command line calls the Windows
number a lower bound. A job would count everything, and that needs a managed start (v0.0.3).

These runs are short, so they say nothing about long-term accumulation. Real agents were also running on the
WSL2 side. The daemon measured them too, so its cost there includes them. Memory cannot be compared between the
systems, because PSS and private working set are different measures.

#### WSL2

| Mode `baseline` | Median | Lowest | Highest |
| --- | ---: | ---: | ---: |
| Agents that finished (%) | 100 | 100 | 100 |
| Memory of the agents, average (MiB) | 1080 | 1074 | 1082 |
| Memory of the agents, peak (MiB) | 1176 | 1126 | 1177 |
| Agents per GiB | 7.583 | 7.574 | 7.627 |
| CPU time of the agents (s) | 24.41 | 20.18 | 27.46 |
| Pressure, CPU some (%) | 0 | 0 | 0.319 |
| Pressure, memory some (%) | 0 | 0 | 0 |

| Mode `observed` | Median | Lowest | Highest |
| --- | ---: | ---: | ---: |
| Agents that finished (%) | 100 | 100 | 100 |
| Memory of the agents, average (MiB) | 1079 | 1075 | 1083 |
| Memory of the agents, peak (MiB) | 1176 | 1126 | 1176 |
| Agents per GiB | 7.589 | 7.565 | 7.623 |
| CPU time of the agents (s) | 24.34 | 21.7 | 24.97 |
| Pressure, CPU some (%) | 0 | 0 | 0.004828 |
| Pressure, memory some (%) | 0 | 0 | 0 |
| CPU time that MOSAIC attributed (%) | 98.71 | 98.62 | 98.91 |
| Daemon, memory (MiB) | 17.86 | 17.36 | 18.08 |
| Daemon, CPU (% of one CPU) | 0.6174 | 0.5404 | 0.7333 |
| Daemon, one scan (ms) | 29.11 | 27.97 | 33.93 |
| Daemon, processes measured | 37 | 37 | 37 |
| Daemon, database (KiB) | 76.45 | 76.45 | 76.45 |

#### Windows

| Mode `baseline` | Median | Lowest | Highest |
| --- | ---: | ---: | ---: |
| Agents that finished (%) | 100 | 100 | 100 |
| Memory of the agents, average (MiB) | 1144 | 1140 | 1147 |
| Memory of the agents, peak (MiB) | 1178 | 1177 | 1228 |
| Agents per GiB | 7.159 | 7.143 | 7.184 |
| CPU time of the agents (s) | 21.17 | 20.98 | 25.16 |

| Mode `observed` | Median | Lowest | Highest |
| --- | ---: | ---: | ---: |
| Agents that finished (%) | 100 | 100 | 100 |
| Memory of the agents, average (MiB) | 1145 | 1138 | 1147 |
| Memory of the agents, peak (MiB) | 1177 | 1177 | 1230 |
| Agents per GiB | 7.153 | 7.142 | 7.197 |
| CPU time of the agents (s) | 21 | 20.56 | 23.72 |
| CPU time that MOSAIC attributed (%) | 15.35 | 14.36 | 15.48 |
| Daemon, memory (MiB) | 6.938 | 6.906 | 7.121 |
| Daemon, CPU (% of one CPU) | 1.365 | 1.241 | 1.606 |
| Daemon, one scan (ms) | 51.37 | 44.35 | 81.75 |
| Daemon, processes measured | 16 | 16 | 16 |
| Daemon, database (KiB) | 60.36 | 60.36 | 60.36 |
