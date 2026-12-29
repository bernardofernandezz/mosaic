package cli

import (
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
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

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
			view, err := readMonitor(cmd.Context())
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(view)
			}
			if screen, ok := a.out.(*os.File); ok && openScreen(screen) {
				defer closeScreen(screen)
				return watch(cmd.Context(), screen, view)
			}
			return printFrame(a.out, view, time.Now(), 0, 0)
		},
	}
}

func readMonitor(ctx context.Context) (monitorView, error) {
	return fromDaemon(ctx, func(c *api.Client, ctx context.Context) (v monitorView, err error) {
		if v.Host, err = c.Host(ctx); err == nil {
			v.Agents, err = c.Agents(ctx, false)
		}
		return v, err
	})
}

// watch draws a frame every two seconds until the context ends.
func watch(ctx context.Context, screen *os.File, view monitorView) error {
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
		case <-ctx.Done():
			return nil
		case <-time.After(2 * time.Second):
		}
		var err error
		if view, err = readMonitor(ctx); errors.Is(err, context.Canceled) {
			return nil
		} else if err != nil {
			return err
		}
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
		fmt.Sprintf("%s, measured %s ago", plural(running, "agent", "agents"), formatDuration(now.Sub(measured))),
		hostLine(view.Host),
		"",
	}
	for _, line := range lines {
		if _, err := fmt.Fprintln(out, truncate(line, columns)); err != nil {
			return err
		}
	}
	t := agentTable(view.Agents, now, true)
	t.width = columns
	// The heading of the table needs a line, and the last line has to stay empty.
	if space := max(0, rows-len(lines)-2); rows > 0 && len(t.rows) > space {
		space = max(0, space-1) // this one says how many are hidden
		defer fmt.Fprintf(out, "and %d more\n", len(t.rows)-space)
		t.rows = t.rows[:space]
	}
	return t.print(out)
}

// hostLine describes the machine in one line.
func hostLine(h platform.Host) string {
	parts := []string{
		"cpu " + formatOptional(h.CPUPercent, formatPercent),
		fmt.Sprintf("memory %s of %s", formatSize(h.MemoryTotal-h.MemoryAvailable), formatSize(h.MemoryTotal)),
	}
	if h.SwapTotal != nil && h.SwapUsed != nil {
		parts = append(parts, fmt.Sprintf("swap %s of %s", formatSize(*h.SwapUsed), formatSize(*h.SwapTotal)))
	}
	if h.CommitLimit != nil && h.CommitUsed != nil {
		parts = append(parts, fmt.Sprintf("commit %s of %s", formatSize(*h.CommitUsed), formatSize(*h.CommitLimit)))
	}
	if p := h.Pressure; p != nil {
		parts = append(parts, fmt.Sprintf("pressure cpu %.0f%% memory %.0f%% io %.0f%%", p.CPUSome, p.MemorySome, p.IOSome))
	}
	if h.MemoryLow != nil && *h.MemoryLow {
		parts = append(parts, "MEMORY IS LOW")
	}
	return strings.Join(parts, "   ")
}
