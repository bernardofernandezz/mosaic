package cli

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/api"
)

func (a *app) agentsInspect() *cobra.Command {
	return &cobra.Command{
		Use:   "inspect <id>",
		Short: "Show everything about one agent",
		Args:  exactly("agent ID"),
		RunE: func(cmd *cobra.Command, args []string) error {
			detail, err := fromDaemon(cmd.Context(), func(c *api.Client, ctx context.Context) (api.AgentDetail, error) {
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
	started := fmt.Sprintf("%s, %s ago", formatTime(d.StartedAt), formatDuration(now.Sub(d.StartedAt)))
	list := [][2]string{
		{"agent", sanitize(d.Integration) + " " + d.ID},
		{"state", stateOf(d.Agent)},
		{"level", string(d.Level) + ", found and measured, never modified"},
		{"process", fmt.Sprintf("%d %s", d.Process.PID, formatOptional(d.Executable, formatPath))},
		{"project", formatOptional(d.Project, formatPath)},
		{"started", started},
	}
	if d.ParentID != nil {
		list = append(list, [2]string{"started by", *d.ParentID})
	}
	if d.ExitedAt != nil {
		outcome := *cmp.Or(d.Outcome, new(agent.OutcomeUnknown))
		list = append(list, [2]string{"exited", fmt.Sprintf("between %s and %s, outcome %s", formatTime(d.LastSeenAt), formatTime(*d.ExitedAt), outcome)})
	}
	if err := printFields(out, list); err != nil {
		return err
	}
	if d.Usage != nil {
		if err := printUsage(out, *d.Usage); err != nil {
			return err
		}
	}
	if h := d.History; h != nil {
		fmt.Fprintf(out, "\nHISTORY\n%s from %s to %s\n%s memory: %s on average, %s at the peak\n",
			plural(h.Samples, "sample", "samples"), formatTime(h.FirstAt), formatTime(h.LastAt), h.Measure, formatSize(h.AverageBytes), formatSize(h.PeakBytes))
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
			if _, err := fmt.Fprintf(out, "%s  %s\n", formatTime(e.At), sanitize(e.Message)); err != nil {
				return err
			}
		}
	}
	return nil
}

func printUsage(out io.Writer, u agent.Usage) error {
	m := u.Memory
	t := &table{header: []string{"MEMORY", ">SIZE", "MEANING"}}
	t.add("proportional", formatOptional(m.Proportional, formatSize), "shared pages divided between the processes that use them")
	t.add("private", formatOptional(m.Private, formatSize), "pages that only one process uses")
	t.add("resident", formatOptional(m.Resident, formatSize), "shared pages counted once per process, so the sum is too high")
	t.add("commit", formatOptional(m.Commit, formatSize), "what a Windows job limit counts")
	t.add("swap", formatOptional(m.Swap, formatSize), "moved out of memory")
	t.add("cgroup", formatOptional(m.Cgroup, formatSize), "charged to the agent's own cgroup, file cache included")
	fmt.Fprintln(out)
	if err := t.print(out); err != nil {
		return err
	}
	if u.Unmeasured > 0 {
		fmt.Fprintf(out, "%s could not be read, so these numbers are too low\n", plural(u.Unmeasured, "process", "processes"))
	}
	fmt.Fprintln(out, "\nCPU")
	err := printFields(out, [][2]string{
		{"now", formatOptional(u.CPUPercent, formatPercent) + " of one CPU"},
		{"total", formatCPUTime(u.CPUSeconds)},
	})
	if err != nil {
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
	measure := "resident"
	byPID := map[int]agent.Member{}
	for _, m := range members {
		byPID[m.PID] = m
		if !m.Zombie {
			measure, _ = m.Memory.Primary()
		}
	}
	t := &table{header: []string{">PID", "NAME", ">" + measureTitle(measure), ">CPU TIME", ">AGE"}}
	id := func(m agent.Member) int { return m.PID }
	parent := func(m agent.Member) int {
		if p, ok := byPID[m.Parent]; ok && p.Start <= m.Start {
			return p.PID
		}
		return 0 // not an agent process, or the PID belongs to a later process now
	}
	tree(members, id, parent, func(m agent.Member, depth int) {
		name := sanitize(m.Name)
		if m.Zombie {
			name += " (zombie)"
		}
		_, bytes := m.Memory.Primary()
		t.add(strconv.Itoa(m.PID), indent(name, depth), formatOptional(bytes, formatSize),
			formatCPUTime(m.CPUSeconds), formatDuration(now.Sub(m.StartedAt)))
	})
	return t
}
