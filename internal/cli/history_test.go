package cli

import (
	"testing"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
)

// The CPU of a period is the difference between two samples. The first one has nothing before it.
func TestHistoryTable(t *testing.T) {
	at := time.Now()
	rows := historyTable([]agent.Sample{
		{At: at, CPUSeconds: 1}, {At: at.Add(10 * time.Second), CPUSeconds: 6}, {At: at.Add(20 * time.Second), CPUSeconds: 6},
	}).rows
	for i, want := range []string{notMeasured, "50%", "0%"} {
		if got := rows[i][3]; got != want {
			t.Errorf("row %d: CPU %q, want %q", i, got, want)
		}
	}
}
