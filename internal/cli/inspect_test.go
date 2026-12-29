package cli

import (
	"testing"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// Windows never updates the parent PID. After the parent ends, its PID can belong to a process that
// started later, even to a child.
func TestProcessTableIgnoresReusedParents(t *testing.T) {
	rows := processTable([]agent.Member{
		{Identity: platform.Identity{PID: 10, Start: 1}, Parent: 20, Name: "claude"},
		{Identity: platform.Identity{PID: 20, Start: 2}, Parent: 10, Name: "node"},
	}, time.Now()).rows
	if len(rows) != 2 || rows[0][1] != "claude" || rows[1][1] != "└ node" {
		t.Errorf("rows = %q, want claude and node below it", rows)
	}
}
