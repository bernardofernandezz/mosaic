package daemon

import (
	"context"
	"testing"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
)

// Recording goes on when the clock is set back. It must not wait until the clock has caught up.
func TestHistoryWhenTheClockIsSetBack(t *testing.T) {
	d := idleDaemon(t)
	future := time.Now().Add(time.Hour)
	d.recordedAt, d.enforcedAt = future, future
	d.queueEvent(time.Now(), agent.EventDaemonStarted, "", "daemon started") // no agent has to run for this test
	d.scan(t.Context())
	if !d.recordedAt.Before(future) || !d.enforcedAt.Before(future) {
		t.Errorf("nothing happened: last recorded %v, retention enforced %v", d.recordedAt, d.enforcedAt)
	}
}

// Stopping in the middle of a scan must not be reported as a problem of the database.
func TestScanIsFinishedWhenTheDaemonStops(t *testing.T) {
	d := idleDaemon(t)
	d.queueEvent(time.Now(), agent.EventDaemonStarted, "", "daemon started")
	stopped, stop := context.WithCancel(t.Context())
	stop()
	d.scan(stopped)
	if len(d.problems) != 0 || len(d.pending.Events) != 0 {
		t.Errorf("problems %v, %d events not written", d.problems, len(d.pending.Events))
	}
}
