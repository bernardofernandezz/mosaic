package cli

import (
	"cmp"
	"context"

	"github.com/spf13/cobra"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/api"
)

func (a *app) events() *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "events",
		Short: "Show what MOSAIC noticed and did, newest first",
		Args:  exactly(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			events, err := fromDaemon(cmd.Context(), func(c *api.Client, ctx context.Context) ([]agent.Event, error) {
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
				t.add(formatTime(e.At), *cmp.Or(e.AgentID, new(notMeasured)), sanitize(e.Message))
			}
			return t.print(a.out)
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 50, "how many to show, at most 1000")
	return cmd
}
