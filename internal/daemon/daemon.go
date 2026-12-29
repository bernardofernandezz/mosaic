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
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/api"
	"github.com/bernardofernandezz/mosaic/internal/config"
	"github.com/bernardofernandezz/mosaic/internal/ipc"
	"github.com/bernardofernandezz/mosaic/internal/platform"
	"github.com/bernardofernandezz/mosaic/internal/storage"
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
	scans      api.ScanStatus
	scanTime   time.Duration     // of all scans together
	problems   map[string]string // current problems, by area
	known      map[string]bool   // runs that an earlier daemon recorded, nil after the first scan
	peaks      map[string]uint64 // highest primary measure since the last recorded sample
	recordedAt time.Time
	enforcedAt time.Time
	pending    storage.Batch
}

// newDaemon prepares everything except the database, which needs the lock of the state directory.
func newDaemon(o Options) (*daemon, error) {
	reader, err := platform.NewReader()
	if err != nil {
		return nil, err
	}
	d := &daemon{
		Options:  o,
		started:  time.Now().UTC(),
		reader:   reader,
		registry: agent.NewRegistry(o.Config.Integrations, reader, os.Getpid()),
		problems: map[string]string{},
		peaks:    map[string]uint64{},
	}
	d.scans.IntervalSeconds = o.Config.Interval.Seconds()
	return d, nil
}

// failedMessage is what a daemon that gives up writes to its log. Start looks for it.
const failedMessage = "daemon failed"

// Run observes until the context ends or a client asks to stop. It returns an error only if the
// daemon could not start or could not finish properly.
func Run(ctx context.Context, o Options) error {
	err := run(ctx, o)
	if err != nil {
		o.Log.Error(failedMessage, "error", err.Error())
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
	d, err := newDaemon(o)
	if err != nil {
		return err
	}
	d.stop = stop
	if d.store, err = storage.Open(ctx, filepath.Join(o.Paths.State, "mosaic.db")); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, d.store.Close()) }()
	if err := d.loadPrevious(ctx); err != nil {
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

// loadPrevious loads what an earlier daemon left and records the start of this one.
func (d *daemon) loadPrevious(ctx context.Context) error {
	before, err := d.store.Running(ctx)
	if err != nil {
		return err
	}
	d.known = map[string]bool{}
	for _, a := range before {
		d.known[a.ID] = true
	}
	d.queueEvent(d.started, agent.EventDaemonStarted, "", "daemon "+d.Version+" started")
	if d.store.Replaced != "" {
		message := "the database was damaged. It was kept as " + d.store.Replaced + ", and a new one was created"
		d.problems["damaged database"] = message
		d.queueEvent(d.started, agent.EventDatabaseReplaced, "", message)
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
	d.queueEvent(now, agent.EventDaemonStopped, "", "daemon stopped")
	d.record(context.Background(), now, true) // a slow client may have used up the time above
	return err
}
