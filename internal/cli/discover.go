package cli

import (
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

func (a *app) discover() *cobra.Command {
	return &cobra.Command{
		Use:   "discover",
		Short: "Find running agents now. Needs no daemon",
		Args:  exactly(),
		RunE: func(*cobra.Command, []string) error {
			_, settings, err := loadSettings()
			if err != nil {
				return err
			}
			agents, err := scanOnce(settings.Integrations)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(agents)
			}
			return agentTable(agents, time.Now(), false).print(a.out)
		},
	}
}

// scanOnce does in this process what the daemon does at every scan.
func scanOnce(integrations []agent.Integration) ([]agent.Agent, error) {
	reader, err := platform.NewReader()
	if err != nil {
		return nil, err
	}
	registry := agent.NewRegistry(integrations, reader, os.Getpid())
	processes, err := reader.Processes(registry.Candidate)
	if err != nil {
		return nil, err
	}
	registry.Update(time.Now().UTC(), processes)
	return registry.Agents(), nil
}
