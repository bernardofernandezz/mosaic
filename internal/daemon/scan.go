package daemon

import (
	"context"
	"fmt"
	"maps"
	"os"
	"slices"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/api"
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// view is what clients see. It is never changed after it was published.
type view struct {
	agents   []agent.Agent
	members  map[string][]agent.Member
	host     platform.Host
	scans    api.ScanStatus
	usage    api.DaemonUsage
	warnings []string
}

// scan looks at the machine once, records what changed and publishes the result.
func (d *daemon) scan(ctx context.Context) {
	ctx = context.WithoutCancel(ctx) // it takes milliseconds, so it is finished and not interrupted
	now := time.Now().UTC()
	d.scans.Count++
	processes, err := d.reader.Processes(d.registry.Candidate)
	if err != nil {
		// Without a complete table nothing can be concluded, least of all that something exited.
		d.scans.Failed++
		d.setProblem("scan", "the last scan failed: "+err.Error())
	} else {
		d.clearProblem("scan")
		d.queueChanges(now, d.registry.Update(now, processes))
		if d.known != nil {
			d.closeMissing(ctx, now)
		}
		for _, a := range d.registry.Agents() {
			if _, bytes := a.Usage.Memory.Primary(); bytes != nil {
				d.peaks[a.ID] = max(d.peaks[a.ID], *bytes)
			}
		}
		// A little early is better than a whole interval late.
		d.record(ctx, now, due(now, d.recordedAt, d.Config.RecordEvery-d.Config.Interval/2))
	}
	if due(now, d.enforcedAt, enforceEvery) {
		d.enforceRetention(ctx, now)
	}
	took := time.Since(now)
	d.scanTime += took
	d.scans.LastAt = &now
	d.scans.LastMS = milliseconds(took)
	d.scans.AverageMS = milliseconds(d.scanTime / time.Duration(d.scans.Count))
	d.publish(processes)
	d.Log.Debug("scan", "processes", len(processes), "took", took)
}

// due reports whether it is time to do something again. If the clock was set back, it is: waiting
// until it has caught up could take hours.
func due(now, last time.Time, every time.Duration) bool {
	passed := now.Sub(last)
	return passed >= every || passed < 0
}

func milliseconds(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

// queueChanges turns the changes of one scan into runs and events to record.
func (d *daemon) queueChanges(now time.Time, changes agent.Changes) {
	for _, a := range changes.Started {
		if !d.known[a.ID] {
			d.queueRun(now, a, agent.EventStarted, fmt.Sprintf("found %s, process %d", a.Integration, a.Process.PID))
		}
	}
	for _, a := range changes.Exited {
		left := slices.DeleteFunc(d.registry.Members(a.ID), func(m agent.Member) bool { return m.Zombie })
		message := a.Integration + " exited"
		if len(left) == 1 {
			message += " and left a process running (" + left[0].Name + ")"
		} else if len(left) > 1 {
			message += fmt.Sprintf(" and left %d processes running", len(left))
		}
		d.queueRun(now, a, agent.EventExited, message)
	}
	for _, a := range changes.Cleared {
		d.queueEvent(now, agent.EventLeftoversEnded, a.ID, "the last process that "+a.Integration+" left has ended")
	}
}

// closeMissing ends the runs that were alive when an earlier daemon stopped and are gone now.
func (d *daemon) closeMissing(ctx context.Context, now time.Time) {
	before, err := d.store.Running(ctx)
	if err != nil {
		d.setProblem("history", err.Error())
		return // tried again at the next scan
	}
	running := map[string]bool{}
	for _, a := range d.registry.Agents() {
		running[a.ID] = a.Phase == agent.PhaseRunning
	}
	for _, a := range before {
		if !running[a.ID] && a.Exit(now) == nil {
			d.queueRun(now, a, agent.EventExited, a.Integration+" exited while the daemon was not running")
		}
	}
	d.known = nil
}

func (d *daemon) publish(processes []platform.Process) {
	v := &view{agents: d.registry.Agents(), members: map[string][]agent.Member{}, scans: d.scans}
	for _, a := range v.agents {
		v.members[a.ID] = d.registry.Members(a.ID)
	}
	if host, err := d.reader.Host(); err != nil {
		d.setProblem("host", err.Error())
	} else {
		d.clearProblem("host")
		v.host = host
	}
	if before := d.view.Load(); before != nil {
		v.usage = before.usage // stays if this scan failed
	}
	for _, p := range processes {
		if p.PID == os.Getpid() {
			v.usage.CPUSeconds = p.CPU.Seconds()
			v.usage.CPUPercent = 100 * p.CPU.Seconds() / max(1, time.Since(p.StartedAt).Seconds())
			v.usage.Memory, _ = d.reader.Memory(p.Identity)
		}
	}
	for _, area := range slices.Sorted(maps.Keys(d.problems)) {
		v.warnings = append(v.warnings, d.problems[area])
	}
	d.view.Store(v)
}
