package daemon

import (
	"context"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/api"
	"github.com/bernardofernandezz/mosaic/internal/config"
	"github.com/bernardofernandezz/mosaic/internal/ipc"
	"github.com/bernardofernandezz/mosaic/internal/storage"
)

// optionsFor returns the default configuration for a state directory.
func optionsFor(t *testing.T, dir string) Options {
	t.Helper()
	settings, err := config.Load(filepath.Join(t.TempDir(), "missing"))
	if err != nil {
		t.Fatal(err)
	}
	return Options{Paths: config.Paths{State: dir}, Config: settings, Version: "test", Log: slog.New(slog.DiscardHandler)}
}

// idleDaemon returns a daemon that does not run. The tests in internal/cli cover one that does.
func idleDaemon(t *testing.T) *daemon {
	t.Helper()
	dir := t.TempDir()
	d, err := newDaemon(optionsFor(t, dir))
	if err != nil {
		t.Fatal(err)
	}
	d.store = openStore(t, filepath.Join(dir, "test.db"))
	d.view.Store(&view{})
	return d
}

func openStore(t *testing.T, path string) *storage.Store {
	t.Helper()
	store, err := storage.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func TestSilentClientDoesNotDisturbTheEnd(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	options := optionsFor(t, dir)
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- Run(ctx, options) }()
	var silent net.Conn
	var err error
	for deadline := time.Now().Add(10 * time.Second); silent == nil; time.Sleep(20 * time.Millisecond) {
		if silent, err = ipc.Dial(t.Context(), dir); err != nil && time.Now().After(deadline) {
			t.Fatal(err)
		}
	}
	defer silent.Close()
	stop()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("the daemon reported an error: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the daemon did not stop")
	}
	store := openStore(t, filepath.Join(dir, "mosaic.db"))
	if last, err := store.Events(t.Context(), "", 1); err != nil || len(last) != 1 || last[0].Kind != agent.EventDaemonStopped {
		t.Errorf("last event %+v (%v), want the end of the daemon", last, err)
	}
}

// A daemon that nobody can reach any more would run until the next restart of the machine.
func TestDaemonEndsWithItsDirectory(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "state")
	options := optionsFor(t, dir)
	options.Config.Interval = 20 * time.Millisecond
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = Run(t.Context(), options)
	}()
	client := api.NewClient(dir)
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if _, err := client.Status(t.Context()); err == nil {
			break
		} else if time.Now().After(deadline) {
			t.Fatal(err)
		}
	}
	if err := os.RemoveAll(dir); err != nil {
		t.Skipf("this system does not delete files that are in use: %v", err)
	}
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Error("the daemon still runs")
	}
}
