package cli

import (
	"cmp"
	"context"
	"strconv"
	"time"

	"github.com/spf13/cobra"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/api"
)

func (a *app) agentsList() *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List running agents, and processes that agents left behind",
		Args:  exactly(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			agents, err := fromDaemon(cmd.Context(), func(c *api.Client, ctx context.Context) ([]agent.Agent, error) {
				return c.Agents(ctx, all)
			})
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(agents)
			}
			return agentTable(agents, time.Now(), true).print(a.out)
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "also list recorded runs that ended")
	return cmd
}

// agentTable lists agents, each one followed by the agents it started. A live table shows CPU too.
func agentTable(agents []agent.Agent, now time.Time, live bool) *table {
	t := &table{
		header: []string{"ID", "AGENT", "STATE", ">PID", ">PROCS", ">" + measureTitle(primaryMeasure(agents))},
		empty:  "no agents are running",
	}
	if live {
		t.header = append(t.header, ">"+cpuTitle())
	}
	t.header = append(t.header, ">AGE", "PROJECT")

	id := func(a agent.Agent) string { return a.ID }
	parent := func(a agent.Agent) string { return *cmp.Or(a.ParentID, new(string)) }
	tree(agents, id, parent, func(a agent.Agent, depth int) {
		processes, memory, cpu := notMeasured, notMeasured, notMeasured
		if u := a.Usage; u != nil {
			_, bytes := u.Memory.Primary()
			processes = strconv.Itoa(u.Processes)
			memory = formatOptional(bytes, formatSize)
			cpu = formatOptional(u.CPUPercent, formatPercent)
		}
		row := []string{a.ID, indent(sanitize(a.Integration), depth), stateOf(a), strconv.Itoa(a.Process.PID), processes, memory}
		if live {
			row = append(row, cpu)
		}
		t.add(append(row, formatDuration(now.Sub(a.StartedAt)), formatOptional(a.Project, formatPath))...)
	})
	return t
}

// primaryMeasure returns the measure that a list shows. It depends on the system, so one agent speaks
// for all of them.
func primaryMeasure(agents []agent.Agent) string {
	for _, a := range agents {
		if a.Usage != nil {
			measure, _ := a.Usage.Memory.Primary()
			return measure
		}
	}
	return "resident"
}

// stateOf is the phase in the words of a user. A run that exited and still has processes is what most
// people look for.
func stateOf(a agent.Agent) string {
	if a.Phase == agent.PhaseExited && a.Usage != nil && a.Usage.Processes > 0 {
		return "leftover"
	}
	return string(a.Phase)
}
