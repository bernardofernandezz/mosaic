package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/api"
	"github.com/bernardofernandezz/mosaic/internal/config"
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

func (a *app) discover() *cobra.Command {
	return &cobra.Command{
		Use:   "discover",
		Short: "Find running agents now. Needs no daemon",
		Args:  exactly(),
		RunE: func(*cobra.Command, []string) error {
			agents, err := scanOnce()
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(agents)
			}
			if len(agents) == 0 {
				_, err := fmt.Fprintln(a.out, "no agents are running")
				return err
			}
			return agentTable(agents, time.Now(), false).print(a.out)
		},
	}
}

func scanOnce() ([]agent.Agent, error) {
	paths, err := config.Locate()
	if err != nil {
		return nil, err
	}
	settings, err := config.Load(paths.File)
	if err != nil {
		return nil, err
	}
	reader, err := platform.NewReader()
	if err != nil {
		return nil, err
	}
	registry := agent.NewRegistry(settings.Integrations, reader, os.Getpid())
	processes, err := reader.Processes(registry.Interesting)
	if err != nil {
		return nil, err
	}
	registry.Update(time.Now().UTC(), processes)
	return registry.Agents(), nil
}

func (a *app) agentsList() *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List running agents, and processes that agents left behind",
		Args:  exactly(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			agents, err := ask(cmd.Context(), func(c *api.Client, ctx context.Context) ([]agent.Agent, error) {
				return c.Agents(ctx, all)
			})
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(agents)
			}
			if len(agents) == 0 {
				_, err := fmt.Fprintln(a.out, "no agents are running")
				return err
			}
			return agentTable(agents, time.Now(), true).print(a.out)
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "also list recorded runs that ended")
	return cmd
}

func (a *app) agentsInspect() *cobra.Command {
	return &cobra.Command{
		Use:   "inspect <id>",
		Short: "Show everything about one agent",
		Args:  exactly("agent ID"),
		RunE: func(cmd *cobra.Command, args []string) error {
			detail, err := ask(cmd.Context(), func(c *api.Client, ctx context.Context) (api.AgentDetail, error) {
				return c.Agent(ctx, strings.ToLower(args[0]))
			})
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(detail)
			}
			return printDetail(a.out, detail, time.Now())
		},
	}
}

func printDetail(out io.Writer, d api.AgentDetail, now time.Time) error {
	started := fmt.Sprintf("%s, %s ago", moment(d.StartedAt), span(now.Sub(d.StartedAt)))
	list := [][2]string{
		{"agent", clean(d.Integration) + " " + d.ID},
		{"state", state(d.Agent)},
		{"level", string(d.Level) + ", found and measured, never modified"},
		{"process", fmt.Sprintf("%d %s", d.Process.PID, optionalPath(d.Executable))},
		{"project", optionalPath(d.Project)},
		{"started", started},
	}
	if d.ParentID != nil {
		list = append(list, [2]string{"started by", *d.ParentID})
	}
	if d.ExitedAt != nil {
		outcome := *cmp.Or(d.Outcome, new(agent.OutcomeUnknown))
		list = append(list, [2]string{"exited", fmt.Sprintf("between %s and %s, outcome %s", moment(d.LastSeenAt), moment(*d.ExitedAt), outcome)})
	}
	if err := pairs(out, list); err != nil {
		return err
	}
	if d.Usage != nil {
		if err := printUsage(out, *d.Usage); err != nil {
			return err
		}
	}
	if h := d.History; h != nil {
		fmt.Fprintf(out, "\nHISTORY\n%s from %s to %s\n%s memory: %s on average, %s at the peak\n",
			plural(h.Samples, "sample", "samples"), moment(h.FirstAt), moment(h.LastAt), h.Measure, size(h.AverageBytes), size(h.PeakBytes))
	}
	if len(d.Processes) > 0 {
		fmt.Fprintln(out, "\nPROCESSES")
		if err := processTable(d.Processes, now).print(out); err != nil {
			return err
		}
	}
	if len(d.Events) > 0 {
		fmt.Fprintln(out, "\nEVENTS")
		for _, e := range d.Events {
			if _, err := fmt.Fprintf(out, "%s  %s\n", moment(e.At), clean(e.Message)); err != nil {
				return err
			}
		}
	}
	return nil
}

func printUsage(out io.Writer, u agent.Usage) error {
	m := u.Memory
	t := &table{header: []string{"MEMORY", ">SIZE", "MEANING"}}
	t.add("proportional", optionalSize(m.Proportional), "shared pages divided between the processes that use them")
	t.add("private", optionalSize(m.Private), "pages that only one process uses")
	t.add("resident", optionalSize(m.Resident), "shared pages counted once per process, so the sum is too high")
	t.add("commit", optionalSize(m.Commit), "what a Windows job limit counts")
	t.add("swap", optionalSize(m.Swap), "moved out of memory")
	t.add("cgroup", optionalSize(m.Cgroup), "charged to the agent's own cgroup, file cache included")
	fmt.Fprintln(out)
	if err := t.print(out); err != nil {
		return err
	}
	if u.Unmeasured > 0 {
		fmt.Fprintf(out, "%s could not be read, so these numbers are too low\n", plural(u.Unmeasured, "process", "processes"))
	}
	fmt.Fprintln(out, "\nCPU")
	total := time.Duration(u.CPUSeconds * float64(time.Second)).Round(100 * time.Millisecond)
	if err := pairs(out, [][2]string{{"now", percent(u.CPUPercent) + " of one CPU"}, {"total", total.String()}}); err != nil {
		return err
	}
	if cpuIsPartial() {
		fmt.Fprintln(out, "children that ended between two scans are missing, so these numbers can be far too low")
	}
	if u.Zombies > 0 {
		fmt.Fprintf(out, "\n%s ended and was never collected by its parent\n", plural(u.Zombies, "process", "processes"))
	}
	return nil
}

// processTable shows who started whom.
func processTable(members []agent.Member, now time.Time) *table {
	present := map[int]bool{}
	measure := "resident"
	for _, m := range members {
		present[m.PID] = true
		if !m.Zombie {
			measure, _ = m.Memory.Primary()
		}
	}
	t := &table{header: []string{">PID", "NAME", ">" + measureTitle(measure), ">CPU TIME", ">AGE"}}
	shown := map[int]bool{}
	var add func(parent, depth int)
	add = func(parent, depth int) {
		for _, m := range members {
			above := 0
			if present[m.Parent] && m.Parent != m.PID {
				above = m.Parent
			}
			if above != parent || shown[m.PID] {
				continue
			}
			shown[m.PID] = true
			name := clean(m.Name)
			if m.Zombie {
				name += " (zombie)"
			}
			if depth > 0 {
				name = strings.Repeat("  ", depth-1) + "└ " + name
			}
			_, bytes := m.Memory.Primary()
			cpu := time.Duration(m.CPUSeconds * float64(time.Second)).Round(100 * time.Millisecond)
			t.add(fmt.Sprint(m.PID), name, optionalSize(bytes), cpu.String(), span(now.Sub(m.StartedAt)))
			add(m.PID, depth+1)
		}
	}
	add(0, 0)
	return t
}

func (a *app) agentsHistory() *cobra.Command {
	var since time.Duration
	cmd := &cobra.Command{
		Use:   "history <id>",
		Short: "Show recorded measurements of one agent",
		Args:  exactly("agent ID"),
		RunE: func(cmd *cobra.Command, args []string) error {
			if since <= 0 {
				return usageError{errors.New("--since must be a positive duration such as 90m or 24h")}
			}
			samples, err := ask(cmd.Context(), func(c *api.Client, ctx context.Context) ([]agent.Sample, error) {
				return c.Samples(ctx, strings.ToLower(args[0]), time.Now().Add(-since))
			})
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(samples)
			}
			if len(samples) == 0 {
				_, err := fmt.Fprintf(a.out, "nothing was recorded in the last %s\n", span(since))
				return err
			}
			return historyTable(samples).print(a.out)
		},
	}
	cmd.Flags().DurationVar(&since, "since", time.Hour, "how far to look back")
	return cmd
}

func historyTable(samples []agent.Sample) *table {
	measure, _ := samples[len(samples)-1].Memory.Primary()
	t := &table{header: []string{"TIME", ">" + measureTitle(measure), ">PEAK", ">" + cpuTitle(), ">PROCS"}}
	before := samples[0]
	for _, s := range samples {
		_, bytes := s.Memory.Primary()
		cpu := none
		if elapsed := s.At.Sub(before.At).Seconds(); elapsed > 0 {
			cpu = percent(new(100 * max(0, s.CPUSeconds-before.CPUSeconds) / elapsed))
		}
		before = s
		t.add(moment(s.At), optionalSize(bytes), optionalSize(s.PeakBytes), cpu, fmt.Sprint(s.Processes))
	}
	return t
}

func (a *app) events() *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "events",
		Short: "Show what MOSAIC noticed and did, newest first",
		Args:  exactly(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			events, err := ask(cmd.Context(), func(c *api.Client, ctx context.Context) ([]agent.Event, error) {
				return c.Events(ctx, limit)
			})
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(events)
			}
			t := &table{header: []string{"TIME", "AGENT", "EVENT"}}
			for _, e := range events {
				t.add(moment(e.At), *cmp.Or(e.AgentID, new(none)), clean(e.Message))
			}
			return t.print(a.out)
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 50, "how many to show, at most 1000")
	return cmd
}

// monitorView is what one frame shows, and what "monitor --json" prints.
type monitorView struct {
	Host   platform.Host `json:"host"`
	Agents []agent.Agent `json:"agents"`
}

func (a *app) monitor() *cobra.Command {
	return &cobra.Command{
		Use:   "monitor",
		Short: "Watch the agents live, until Ctrl+C",
		Args:  exactly(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			look := func() (monitorView, error) {
				return ask(cmd.Context(), func(c *api.Client, ctx context.Context) (v monitorView, err error) {
					if v.Host, err = c.Host(ctx); err == nil {
						v.Agents, err = c.Agents(ctx, false)
					}
					return v, err
				})
			}
			view, err := look()
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(view)
			}
			screen, ok := a.out.(*os.File)
			if !ok || !openScreen(screen) {
				return printFrame(a.out, view, time.Now(), 0, 0)
			}
			defer closeScreen(screen)
			for {
				columns, rows := screenSize(screen)
				var frame strings.Builder
				if err := printFrame(&frame, view, time.Now(), columns, rows); err != nil {
					return err
				}
				if err := drawScreen(screen, frame.String()); err != nil {
					return err
				}
				select {
				case <-cmd.Context().Done():
					return nil
				case <-time.After(2 * time.Second):
				}
				if view, err = look(); errors.Is(err, context.Canceled) {
					return nil
				} else if err != nil {
					return err
				}
			}
		},
	}
}

// printFrame prints one picture of the machine. Zero means that the size does not matter.
func printFrame(out io.Writer, view monitorView, now time.Time, columns, rows int) error {
	measured := now
	running := 0
	for _, a := range view.Agents {
		if a.Usage != nil {
			measured = a.Usage.MeasuredAt
		}
		if a.Phase == agent.PhaseRunning {
			running++
		}
	}
	lines := []string{
		fmt.Sprintf("%s, measured %s ago", plural(running, "agent", "agents"), span(now.Sub(measured))),
		hostLine(view.Host),
		"",
	}
	for _, line := range lines {
		if _, err := fmt.Fprintln(out, cut(line, columns)); err != nil {
			return err
		}
	}
	if len(view.Agents) == 0 {
		_, err := fmt.Fprintln(out, "no agents are running")
		return err
	}
	t := agentTable(view.Agents, now, true)
	t.width = columns
	// The heading of the table needs a line, and the last line has to stay empty.
	if space := rows - len(lines) - 2; rows > 0 && len(t.rows) > space {
		space = max(0, space-1) // this one says how many are hidden
		defer fmt.Fprintf(out, "and %d more\n", len(t.rows)-space)
		t.rows = t.rows[:space]
	}
	return t.print(out)
}
