// Package daemon observes agents in the background, records what they use and answers the clients.
//
// It never changes an agent. One goroutine scans and owns the registry; requests read the last
// published view.
package daemon

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/api"
	"github.com/bernardofernandezz/mosaic/internal/config"
	"github.com/bernardofernandezz/mosaic/internal/ipc"
	"github.com/bernardofernandezz/mosaic/internal/platform"
	"github.com/bernardofernandezz/mosaic/internal/storage"
)

const (
	// Retention does not have to be punctual. A day of samples is a few megabytes at most.
	enforceEvery = 6 * time.Hour
	// If the database cannot be written, this many changes wait for it. Older ones are lost.
	maxPending = 1000
)

// Options is what a daemon needs to run.
type Options struct {
	Paths   config.Paths
	Config  config.Config
	Version string
	Log     *slog.Logger
}

type daemon struct {
	Options
	started  time.Time
	reader   *platform.Reader
	registry *agent.Registry
	store    *storage.Store
	stop     context.CancelFunc
	view     atomic.Pointer[view]

	// The rest belongs to the goroutine that scans.
	scans    api.ScanStatus
	total    time.Duration
	problems map[string]string // current problems, by area
	known    map[string]bool   // runs that an earlier daemon recorded, nil after the first scan
	peaks    map[string]uint64 // highest main measure since the last recorded sample
	recorded time.Time
	enforced time.Time
	pending  storage.Batch
}

// view is what clients see. It is never changed after it was published.
type view struct {
	agents   []agent.Agent
	members  map[string][]agent.Member
	host     platform.Host
	scans    api.ScanStatus
	usage    api.DaemonUsage
	warnings []string
}

// failed is the log message of a daemon that gives up. Start looks for it.
const failed = "daemon failed"

// Run observes until the context ends or a client asks to stop. It returns an error only if the
// daemon could not start or could not finish properly.
func Run(ctx context.Context, o Options) error {
	err := run(ctx, o)
	if err != nil {
		o.Log.Error(failed, "error", err.Error())
	}
	return err
}

func run(ctx context.Context, o Options) (err error) {
	if err := ipc.PrepareDir(o.Paths.State); err != nil {
		return err
	}
	// A daemon that is just ending still holds the directory.
	release, err := lock(ctx, o.Paths.State, ipc.DaemonLock, 2*time.Second)
	if err != nil {
		return err
	}
	defer release() // last, because clients take it as proof that everything is finished

	ctx, stop := context.WithCancel(ctx)
	defer stop()
	d := &daemon{Options: o, started: time.Now().UTC(), stop: stop, problems: map[string]string{}, peaks: map[string]uint64{}}
	d.scans.IntervalSeconds = o.Config.Interval.Seconds()
	if d.reader, err = platform.NewReader(); err != nil {
		return err
	}
	d.registry = agent.NewRegistry(o.Config.Integrations, d.reader, os.Getpid())
	if d.store, err = storage.Open(ctx, filepath.Join(o.Paths.State, "mosaic.db")); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, d.store.Close()) }()
	if err := d.resume(ctx); err != nil {
		return err
	}
	d.scan(ctx) // before anybody can ask, so that the first answer is not empty

	listener, err := ipc.Listen(o.Paths.State)
	if err != nil {
		return err
	}
	o.Log.Info("answering clients", "pid", os.Getpid(), "state", o.Paths.State, "interval", o.Config.Interval.String())
	served := make(chan error, 1)
	server := d.server()
	go func() { served <- server.Serve(listener) }()

	d.loop(ctx, served)
	return d.finish(server, served)
}

// lock takes a lock of the state directory. If another process has it, it waits for that long.
func lock(ctx context.Context, dir, name string, patience time.Duration) (release func(), err error) {
	deadline := time.Now().Add(patience)
	for {
		if release, err = ipc.Lock(dir, name); !errors.Is(err, ipc.ErrLocked) || time.Now().After(deadline) {
			return release, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// resume loads what an earlier daemon left and notes the start.
func (d *daemon) resume(ctx context.Context) error {
	before, err := d.store.Running(ctx)
	if err != nil {
		return err
	}
	d.known = map[string]bool{}
	for _, a := range before {
		d.known[a.ID] = true
	}
	d.note(d.started, agent.EventDaemonStarted, "", "daemon "+d.Version+" started")
	if d.store.Replaced != "" {
		message := "the database was damaged. It was kept as " + d.store.Replaced + ", and a new one was created"
		d.problems["damaged database"] = message
		d.note(d.started, agent.EventDatabaseReplaced, "", message)
		d.Log.Warn("database replaced", "kept", d.store.Replaced)
	}
	return nil
}

func (d *daemon) loop(ctx context.Context, served chan error) {
	ticker := time.NewTicker(d.Config.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case err := <-served:
			served <- err // finish reports it
			return
		case <-ticker.C:
			if _, err := os.Stat(d.Paths.State); errors.Is(err, fs.ErrNotExist) {
				d.Log.Warn("the state directory is gone, so nobody can reach this daemon")
				return
			}
			d.scan(ctx)
		}
	}
}

// finish answers open requests, records the end and closes the channel.
func (d *daemon) finish(server *http.Server, served chan error) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := server.Shutdown(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		err = server.Close() // a client that never finishes its request
	}
	if serveErr := <-served; !errors.Is(serveErr, http.ErrServerClosed) {
		err = errors.Join(err, fmt.Errorf("answer clients: %w", serveErr))
	}
	now := time.Now().UTC()
	d.note(now, agent.EventDaemonStopped, "", "daemon stopped")
	d.record(context.Background(), now, true) // a slow client may have used up the time above
	return err
}

// scan looks at the machine once, records what changed and publishes the result.
func (d *daemon) scan(ctx context.Context) {
	ctx = context.WithoutCancel(ctx) // it takes milliseconds, so it is finished and not interrupted
	now := time.Now().UTC()
	d.scans.Count++
	processes, err := d.reader.Processes(d.registry.Interesting)
	if err != nil {
		// Without a complete table nothing can be concluded, least of all that something exited.
		d.scans.Failed++
		d.problem("scan", "the last scan failed: "+err.Error())
	} else {
		d.solved("scan")
		d.describe(now, d.registry.Update(now, processes))
		if d.known != nil {
			d.closeMissing(ctx, now)
		}
		for _, a := range d.registry.Agents() {
			if _, bytes := a.Usage.Memory.Primary(); bytes != nil {
				d.peaks[a.ID] = max(d.peaks[a.ID], *bytes)
			}
		}
		// A little early is better than a whole interval late.
		d.record(ctx, now, due(now, d.recorded, d.Config.RecordEvery-d.Config.Interval/2))
	}
	if due(now, d.enforced, enforceEvery) {
		d.enforce(ctx, now)
	}
	took := time.Since(now)
	d.total += took
	d.scans.LastAt = &now
	d.scans.LastMS = milliseconds(took)
	d.scans.AverageMS = milliseconds(d.total / time.Duration(d.scans.Count))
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

// describe turns changes into events.
func (d *daemon) describe(now time.Time, changes agent.Changes) {
	for _, a := range changes.Started {
		if !d.known[a.ID] {
			d.change(now, a, agent.EventStarted, fmt.Sprintf("found %s, process %d", a.Integration, a.Process.PID))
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
		d.change(now, a, agent.EventExited, message)
	}
	for _, a := range changes.Cleared {
		d.note(now, agent.EventLeftoversEnded, a.ID, "the last process that "+a.Integration+" left has ended")
	}
}

// closeMissing ends the runs that were alive when an earlier daemon stopped and are gone now.
func (d *daemon) closeMissing(ctx context.Context, now time.Time) {
	before, err := d.store.Running(ctx)
	if err != nil {
		d.problem("history", err.Error())
		return // tried again at the next scan
	}
	running := map[string]bool{}
	for _, a := range d.registry.Agents() {
		running[a.ID] = a.Phase == agent.PhaseRunning
	}
	for _, a := range before {
		if !running[a.ID] && a.Exit(now) == nil {
			d.change(now, a, agent.EventExited, a.Integration+" exited while the daemon was not running")
		}
	}
	d.known = nil
}

func (d *daemon) change(now time.Time, a agent.Agent, kind agent.EventKind, message string) {
	d.pending.Agents = append(d.pending.Agents, a)
	d.note(now, kind, a.ID, message)
}

func (d *daemon) note(now time.Time, kind agent.EventKind, id, message string) {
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
			if a.Usage.MeasuredAt.Equal(d.recorded) {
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
		d.problem("history", "history is not being recorded: "+err.Error())
		d.pending.Agents = last(d.pending.Agents, maxPending)
		d.pending.Events = last(d.pending.Events, maxPending)
		return
	}
	d.solved("history")
	d.pending = storage.Batch{}
	if samples {
		d.recorded = now
		clear(d.peaks)
	}
}

func last[T any](list []T, n int) []T { return list[max(0, len(list)-n):] }

// enforce applies retention age and size limit to MOSAIC's own history.
func (d *daemon) enforce(ctx context.Context, now time.Time) {
	removed, err := d.store.Enforce(ctx, now.Add(-d.Config.Retention), d.Config.MaxSize)
	if err != nil {
		d.problem("retention", "old history could not be removed: "+err.Error())
		return
	}
	d.solved("retention")
	d.enforced = now
	if removed != (storage.Removed{}) {
		message := fmt.Sprintf("removed %d samples, %d events and %d runs older than %d days",
			removed.Samples-removed.ForSize, removed.Events, removed.Agents, int(d.Config.Retention.Hours()/24))
		if removed.ForSize > 0 {
			message += fmt.Sprintf(", and %d samples to stay below %d MiB", removed.ForSize, d.Config.MaxSize>>20)
		}
		d.note(now, agent.EventHistoryRemoved, "", message)
	}
}

// problem remembers what is wrong until it is solved. It is logged once, not at every scan.
func (d *daemon) problem(area, message string) {
	if d.problems[area] != message {
		d.problems[area] = message
		d.Log.Error(message, "area", area)
	}
}

func (d *daemon) solved(area string) {
	if _, was := d.problems[area]; was {
		delete(d.problems, area)
		d.Log.Info("problem solved", "area", area)
	}
}

func (d *daemon) publish(processes []platform.Process) {
	v := &view{agents: d.registry.Agents(), members: map[string][]agent.Member{}, scans: d.scans}
	for _, a := range v.agents {
		v.members[a.ID] = d.registry.Members(a.ID)
	}
	if host, err := d.reader.Host(); err != nil {
		d.problem("host", err.Error())
	} else {
		d.solved("host")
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
