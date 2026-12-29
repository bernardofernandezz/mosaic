package cli

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/api"
)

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
			samples, err := fromDaemon(cmd.Context(), func(c *api.Client, ctx context.Context) ([]agent.Sample, error) {
				return c.Samples(ctx, strings.ToLower(args[0]), time.Now().Add(-since))
			})
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(samples)
			}
			if len(samples) == 0 {
				_, err := fmt.Fprintf(a.out, "nothing was recorded in the last %s\n", formatDuration(since))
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
		cpu := notMeasured
		if elapsed := s.At.Sub(before.At).Seconds(); elapsed > 0 {
			cpu = formatPercent(100 * max(0, s.CPUSeconds-before.CPUSeconds) / elapsed)
		}
		before = s
		t.add(formatTime(s.At), formatOptional(bytes, formatSize), formatOptional(s.PeakBytes, formatSize), cpu, strconv.Itoa(s.Processes))
	}
	return t
}
