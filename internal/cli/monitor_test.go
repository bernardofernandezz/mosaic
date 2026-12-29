package cli

import (
	"strings"
	"testing"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

func TestFrameFitsTheScreen(t *testing.T) {
	now := time.Now()
	view := monitorView{Host: platform.Host{CPUs: 1, MemoryTotal: 1 << 30, MemoryAvailable: 1 << 29}}
	for range 30 {
		view.Agents = append(view.Agents, agent.Agent{
			ID: "0123456789ab", Integration: "claude-code", Phase: agent.PhaseRunning, StartedAt: now,
			Project: new("/a/long/path/that/does/not/fit/into/the/width/of/this/screen"),
			Usage:   &agent.Usage{MeasuredAt: now, Processes: 1},
		})
	}
	for _, rows := range []int{3, 6, 24, 40} {
		var out strings.Builder
		if err := printFrame(&out, view, now, 80, rows); err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
		if len(lines) > max(rows-1, 5) { // a full last line would scroll the screen
			t.Errorf("%d lines on a screen with %d rows", len(lines), rows)
		}
		for _, line := range lines {
			if n := len([]rune(line)); n > 80 {
				t.Errorf("a line has %d columns: %s", n, line)
			}
		}
	}
}
