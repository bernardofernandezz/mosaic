# Benchmarks

MOSAIC v0.0.1 observes. It does not reduce the consumption of any agent, and no text in this repository may
claim that it does. What can be measured today is the baseline that later versions have to beat, and the cost
of observing it.

## MOSAIC Stress Lab

The suite lives in [benchmarks/stresslab](benchmarks/stresslab). It starts synthetic agents: real processes
that allocate memory, start children, use CPU in bursts and wait, following a fixed schedule. Real agents are
not used, because their consumption depends on a model's answers and cannot be repeated.

```sh
go run ./benchmarks/stresslab -mode baseline -agents 8 -duration 60s
go run ./benchmarks/stresslab -mode observed -agents 8 -duration 60s
```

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
| CPU of the agents | Processor time from start to end | v0.0.1 |
| Memory pressure | PSI `some` and `full`, Linux only | v0.0.1 |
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

None yet. The first results are published with v0.0.1.
