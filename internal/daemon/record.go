package daemon

import (
	"context"
	"fmt"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/storage"
)

const (
	// Retention does not have to be punctual. A day of samples is a few megabytes at most.
	enforceEvery = 6 * time.Hour
	// If the database cannot be written, this many changes wait for it. Older ones are lost.
	maxPending = 1000
)

// queueRun adds a run that changed, and the event that says how.
func (d *daemon) queueRun(now time.Time, a agent.Agent, kind agent.EventKind, message string) {
	d.pending.Agents = append(d.pending.Agents, a)
	d.queueEvent(now, kind, a.ID, message)
}

// queueEvent adds an event to what record writes next. An empty ID means MOSAIC itself.
func (d *daemon) queueEvent(now time.Time, kind agent.EventKind, id, message string) {
	event := agent.Event{At: now, Kind: kind, Message: message}
	if id != "" {
		event.AgentID = &id
	}
	d.pending.Events = append(d.pending.Events, event)
	d.Log.Info(message, "event", string(kind), "agent", id)
}

// record writes what is pending and, if it is time, a sample of every agent. What could not be
// written is kept for the next attempt.
func (d *daemon) record(ctx context.Context, now time.Time, samples bool) {
	batch := d.pending
	if samples {
		batch.Samples = map[string]agent.Sample{}
		for _, a := range d.registry.Agents() {
			if a.Usage.MeasuredAt.Equal(d.recordedAt) {
				continue // the daemon stops right after a sample was recorded
			}
			sample := agent.Sample{
				At: a.Usage.MeasuredAt, Memory: a.Usage.Memory,
				CPUSeconds: a.Usage.CPUSeconds, Processes: a.Usage.Processes,
			}
			if peak, ok := d.peaks[a.ID]; ok {
				sample.PeakBytes = &peak
			}
			batch.Samples[a.ID] = sample
			batch.Agents = append(batch.Agents, a) // for the time it was last seen
		}
	}
	if len(batch.Agents)+len(batch.Events)+len(batch.Samples) == 0 {
		return
	}
	if err := d.store.Write(ctx, batch); err != nil {
		d.setProblem("history", "history is not being recorded: "+err.Error())
		d.pending.Agents = last(d.pending.Agents, maxPending)
		d.pending.Events = last(d.pending.Events, maxPending)
		return
	}
	d.clearProblem("history")
	d.pending = storage.Batch{}
	if samples {
		d.recordedAt = now
		clear(d.peaks)
	}
}

func last[T any](list []T, n int) []T { return list[max(0, len(list)-n):] }

// enforceRetention applies retention age and size limit to MOSAIC's own history.
func (d *daemon) enforceRetention(ctx context.Context, now time.Time) {
	removed, err := d.store.Enforce(ctx, now.Add(-d.Config.Retention), d.Config.MaxSize)
	if err != nil {
		d.setProblem("retention", "old history could not be removed: "+err.Error())
		return
	}
	d.clearProblem("retention")
	d.enforcedAt = now
	if removed != (storage.Removed{}) {
		message := fmt.Sprintf("removed %d samples, %d events and %d runs older than %d days",
			removed.Samples-removed.ForSize, removed.Events, removed.Agents, int(d.Config.Retention.Hours()/24))
		if removed.ForSize > 0 {
			message += fmt.Sprintf(", and %d samples to stay below %d MiB", removed.ForSize, d.Config.MaxSize>>20)
		}
		d.queueEvent(now, agent.EventHistoryRemoved, "", message)
	}
}

// setProblem remembers what is wrong until it is solved. It is logged once, not at every scan.
func (d *daemon) setProblem(area, message string) {
	if d.problems[area] != message {
		d.problems[area] = message
		d.Log.Error(message, "area", area)
	}
}

func (d *daemon) clearProblem(area string) {
	if _, was := d.problems[area]; was {
		delete(d.problems, area)
		d.Log.Info("problem solved", "area", area)
	}
}
