package daemon

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
)

// Events must survive a time in which the database cannot be written, for example on a full disk.
func TestHistoryWaitsForTheDatabase(t *testing.T) {
	d := idleDaemon(t)
	now := time.Unix(1_800_000_000, 0).UTC()
	working := d.store
	d.store = openStore(t, filepath.Join(t.TempDir(), "broken.db"))
	if err := d.store.Close(); err != nil {
		t.Fatal(err)
	}
	for i := range maxPending + 10 {
		d.queueEvent(now.Add(time.Duration(i)*time.Second), agent.EventStarted, "", "event")
	}
	d.record(t.Context(), now, false)
	if d.problems["history"] == "" || len(d.pending.Events) != maxPending {
		t.Fatalf("problems: %v, %d events wait, want %d", d.problems, len(d.pending.Events), maxPending)
	}

	d.store = working
	d.record(t.Context(), now, false)
	stats, err := d.store.Stats(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stats.Events != maxPending || len(d.pending.Events) != 0 || len(d.problems) != 0 {
		t.Errorf("%d events recorded, %d still wait, problems: %v", stats.Events, len(d.pending.Events), d.problems)
	}
}
