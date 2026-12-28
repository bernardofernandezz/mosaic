package daemon

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/api"
	"github.com/bernardofernandezz/mosaic/internal/config"
	"github.com/bernardofernandezz/mosaic/internal/ipc"
	"github.com/bernardofernandezz/mosaic/internal/platform"
	"github.com/bernardofernandezz/mosaic/internal/storage"
)

// newDaemon returns a daemon that does not run. The tests in internal/cli cover one that does.
func newDaemon(t *testing.T) *daemon {
	t.Helper()
	settings, err := config.Load(filepath.Join(t.TempDir(), "missing"))
	if err != nil {
		t.Fatal(err)
	}
	reader, err := platform.NewReader()
	if err != nil {
		t.Fatal(err)
	}
	d := &daemon{
		Options:  Options{Config: settings, Version: "test", Log: slog.New(slog.DiscardHandler)},
		reader:   reader,
		registry: agent.NewRegistry(settings.Integrations, reader, os.Getpid()),
		problems: map[string]string{}, peaks: map[string]uint64{},
	}
	d.store = openStore(t, filepath.Join(t.TempDir(), "test.db"))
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

func TestRequests(t *testing.T) {
	d := newDaemon(t)
	now := time.Unix(1_800_000_000, 0).UTC()
	recorded := agent.Agent{ID: "abcd00000001", Integration: "codex", Phase: agent.PhaseRunning, StartedAt: now, LastSeenAt: now}
	if err := recorded.Exit(now); err != nil {
		t.Fatal(err)
	}
	if err := d.store.Write(t.Context(), storage.Batch{Agents: []agent.Agent{recorded}}); err != nil {
		t.Fatal(err)
	}
	d.view.Store(&view{agents: []agent.Agent{
		{ID: "abcd00000002", Integration: "codex", Phase: agent.PhaseRunning},
		{ID: "ffff00000003", Integration: "codex", Phase: agent.PhaseRunning},
	}})
	server := httptest.NewServer(d.server().Handler)
	defer server.Close()

	for _, c := range []struct {
		method, path string
		status       int
		want         string
	}{
		{"GET", "/v1/agents/ffff", 200, `"id":"ffff00000003"`},
		{"GET", "/v1/agents/abcd00000001", 200, `"phase":"exited"`},
		{"GET", "/v1/agents/abcd", 409, "more than one agent starts with"}, // one runs, the other is history
		{"GET", "/v1/agents/abce", 404, "no agent matches"},
		{"GET", "/v1/agents/abc", 400, "is not an agent ID"},
		{"GET", "/v1/agents/%25%27--", 400, "is not an agent ID"},
		{"GET", "/v1/agents/ffff/samples?since=yesterday", 400, "is not a time"},
		{"GET", "/v1/agents/ffff/samples", 200, "[]"},
		{"GET", "/v1/events?limit=1001", 400, "limit must be between"},
		{"GET", "/v1/events?limit=x", 400, "limit must be between"},
		{"GET", "/v1/nothing", 404, "this daemon does not know GET"},
		{"GET", "/v1/shutdown", 404, "this daemon does not know GET"}, // reading must not stop anything
		{"DELETE", "/v1/agents/ffff", 404, "this daemon does not know DELETE"},
	} {
		request, err := http.NewRequest(c.method, server.URL+c.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		var body json.RawMessage
		if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
			t.Errorf("%s %s: the answer is not JSON: %v", c.method, c.path, err)
		}
		response.Body.Close()
		if response.StatusCode != c.status || !strings.Contains(string(body), c.want) {
			t.Errorf("%s %s: %d %s\nwant %d with %q", c.method, c.path, response.StatusCode, body, c.status, c.want)
		}
	}
}

// Events must survive a time in which the database cannot be written, for example on a full disk.
func TestHistoryWaitsForTheDatabase(t *testing.T) {
	d := newDaemon(t)
	now := time.Unix(1_800_000_000, 0).UTC()
	working := d.store
	d.store = openStore(t, filepath.Join(t.TempDir(), "broken.db"))
	if err := d.store.Close(); err != nil {
		t.Fatal(err)
	}
	for i := range maxPending + 10 {
		d.note(now.Add(time.Duration(i)*time.Second), agent.EventStarted, "", "event")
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

// Recording goes on when the clock is set back. It must not wait until the clock has caught up.
func TestHistoryWhenTheClockIsSetBack(t *testing.T) {
	d := newDaemon(t)
	future := time.Now().Add(time.Hour)
	d.recorded, d.enforced = future, future
	d.note(time.Now(), agent.EventDaemonStarted, "", "daemon started") // no agent has to run for this test
	d.scan(t.Context())
	if !d.recorded.Before(future) || !d.enforced.Before(future) {
		t.Errorf("nothing happened: last recorded %v, retention enforced %v", d.recorded, d.enforced)
	}
}

// Stopping in the middle of a scan must not be reported as a problem of the database.
func TestScanIsFinishedWhenTheDaemonStops(t *testing.T) {
	d := newDaemon(t)
	d.note(time.Now(), agent.EventDaemonStarted, "", "daemon started")
	stopped, stop := context.WithCancel(t.Context())
	stop()
	d.scan(stopped)
	if len(d.problems) != 0 || len(d.pending.Events) != 0 {
		t.Errorf("problems %v, %d events not written", d.problems, len(d.pending.Events))
	}
}

func TestSilentClientDoesNotDisturbTheEnd(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	settings, err := config.Load(filepath.Join(dir, "missing"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, Options{Paths: config.Paths{State: dir}, Config: settings, Version: "test", Log: slog.New(slog.DiscardHandler)})
	}()
	var silent net.Conn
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
	settings, err := config.Load(filepath.Join(t.TempDir(), "missing"))
	if err != nil {
		t.Fatal(err)
	}
	settings.Interval = 20 * time.Millisecond
	dir := filepath.Join(t.TempDir(), "state")
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = Run(t.Context(), Options{Paths: config.Paths{State: dir}, Config: settings, Version: "test", Log: slog.New(slog.DiscardHandler)})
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

func TestLogIsLimited(t *testing.T) {
	path := filepath.Join(t.TempDir(), "daemon.log")
	log, err := OpenLog(path)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	// The crash output of the Go runtime goes to the same file through another handle.
	crash, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer crash.Close()

	entry := []byte(strings.Repeat("x", 1<<20-1) + "\n")
	for range 12 {
		if _, err := log.Write(entry); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := crash.WriteString("panic: last words\n"); err != nil {
		t.Fatal(err)
	}
	for name, limit := range map[string]int64{path: maxLogSize, path + ".1": maxLogSize} {
		if size := sizeOf(name); size == 0 || size > limit {
			t.Errorf("%s has %d bytes, limit %d", name, size, limit)
		}
	}
	if content, err := os.ReadFile(path); err != nil || !strings.HasSuffix(string(content), "x\npanic: last words\n") {
		t.Errorf("the crash output is not at the end of the log: %v", err)
	}
}

func TestWhyTheDaemonGaveUp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "daemon.log")
	before := `{"level":"ERROR","msg":"daemon failed","error":"an older problem"}` + "\n"
	if err := os.WriteFile(path, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	if reason := lastError(path, int64(len(before))); reason != "" {
		t.Errorf("an old failure was reported again: %q", reason)
	}
	after := "not JSON\n" + `{"level":"INFO","msg":"daemon started"}` + "\n" + `{"level":"ERROR","msg":"daemon failed","error":"the disk is full"}` + "\n"
	if err := os.WriteFile(path, []byte(before+after), 0o600); err != nil {
		t.Fatal(err)
	}
	if reason := lastError(path, int64(len(before))); reason != "the disk is full" {
		t.Errorf("reason = %q", reason)
	}
}
