package storage

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

var start = time.UnixMilli(1_800_000_000_000).UTC()

func openAt(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func newStore(t *testing.T) *Store {
	t.Helper()
	return openAt(t, filepath.Join(t.TempDir(), "mosaic.db"))
}

func run(id string, started time.Time) agent.Agent {
	return agent.Agent{
		ID: id, Integration: "codex", Level: agent.LevelObservable, Phase: agent.PhaseRunning,
		Process:   platform.Identity{PID: 7, Start: 134_000_000_000_000_000}, // a Windows creation time
		StartedAt: started, LastSeenAt: started,
	}
}

func write(t *testing.T, s *Store, b Batch) {
	t.Helper()
	if err := s.Write(t.Context(), b); err != nil {
		t.Fatal(err)
	}
}

// must unwraps results that are only wrong if the test itself is.
func must[T any](value T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
}

func TestWhatIsWrittenIsRead(t *testing.T) {
	s, ctx := newStore(t), t.Context()
	full := run("aaaa11112222", start)
	full.ParentID, full.Executable, full.Project = new("ffff"), new("/bin/x"), new("/work")
	sparse := run("bbbb11112222", start.Add(time.Second))
	sample := agent.Sample{
		At:         start.Add(time.Minute),
		Memory:     platform.Memory{Resident: new(uint64(300)), Proportional: new(uint64(100)), Swap: new(uint64(0))},
		PeakBytes:  new(uint64(150)),
		CPUSeconds: 1.5, Processes: 3,
	}
	event := agent.Event{At: start, Kind: agent.EventStarted, AgentID: &full.ID, Message: "found"}
	write(t, s, Batch{
		Agents:  []agent.Agent{full, sparse},
		Samples: map[string]agent.Sample{full.ID: sample},
		Events:  []agent.Event{event, {At: start, Kind: agent.EventDaemonStarted, Message: "hello"}},
	})

	if got := must(s.Agents(ctx, 10))(t); !reflect.DeepEqual(got, []agent.Agent{sparse, full}) {
		t.Errorf("agents = %+v", got)
	}
	// Nil and zero must stay different: swap was measured as zero, commit was not measured.
	if got := must(s.Samples(ctx, full.ID, start, 10))(t); !reflect.DeepEqual(got, []agent.Sample{sample}) {
		t.Errorf("samples = %+v", got)
	}
	want := &agent.History{Samples: 1, FirstAt: sample.At, LastAt: sample.At, Measure: "proportional", AverageBytes: 100, PeakBytes: 150}
	if got := must(s.History(ctx, full.ID))(t); !reflect.DeepEqual(got, want) {
		t.Errorf("history = %+v", got)
	}
	if got := must(s.History(ctx, sparse.ID))(t); got != nil {
		t.Errorf("history without samples = %+v", got)
	}
	if got := must(s.Events(ctx, full.ID, 10))(t); !reflect.DeepEqual(got, []agent.Event{event}) {
		t.Errorf("events = %+v", got)
	}
	if got := must(s.Events(ctx, "", 1))(t); len(got) != 1 || got[0].Message != "hello" {
		t.Errorf("newest event = %+v", got)
	}
	for prefix, want := range map[string]int{"aaaa": 1, "": 2, "aaaa1111%": 0, "____": 0, "' OR 1=1 --": 0} {
		if got := must(s.Find(ctx, prefix, 10))(t); len(got) != want {
			t.Errorf("prefix %q finds %d runs, want %d", prefix, len(got), want)
		}
	}
}

func TestExitIsFinal(t *testing.T) {
	s := newStore(t)
	a := run("aaaa", start)
	write(t, s, Batch{Agents: []agent.Agent{a}})
	exited := a
	if err := exited.Exit(start.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	write(t, s, Batch{Agents: []agent.Agent{exited}})
	a.LastSeenAt = start.Add(2 * time.Hour)
	write(t, s, Batch{Agents: []agent.Agent{a}}) // a late write from before the exit
	if got := must(s.Agents(t.Context(), 1))(t)[0]; !reflect.DeepEqual(got, exited) {
		t.Errorf("agent = %+v, want %+v", got, exited)
	}
	if got := must(s.Running(t.Context()))(t); len(got) != 0 {
		t.Errorf("running = %+v", got)
	}
}

func TestBatchIsAllOrNothing(t *testing.T) {
	s := newStore(t)
	err := s.Write(t.Context(), Batch{
		Agents:  []agent.Agent{run("aaaa", start)},
		Samples: map[string]agent.Sample{"unknown": {At: start}}, // violates the foreign key
		Events:  []agent.Event{{At: start, Kind: agent.EventStarted}},
	})
	if err == nil {
		t.Fatal("a sample of an unknown agent was accepted")
	}
	if stats := must(s.Stats(t.Context()))(t); stats.Agents+stats.Samples+stats.Events != 0 {
		t.Errorf("a failed batch left something behind: %+v", stats)
	}
}

func TestDataSurvivesACrash(t *testing.T) {
	dir := t.TempDir()
	s := openAt(t, filepath.Join(dir, "mosaic.db"))
	write(t, s, Batch{Agents: []agent.Agent{run("aaaa", start)}})
	// The files as a crashed process would leave them: the log is not merged, nothing is closed.
	crashed := t.TempDir()
	for _, name := range []string{"mosaic.db", "mosaic.db-wal"} {
		content, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(crashed, name), content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	again := openAt(t, filepath.Join(crashed, "mosaic.db"))
	if got := must(again.Agents(t.Context(), 10))(t); len(got) != 1 || again.Replaced != "" {
		t.Errorf("after the crash: %+v, replaced %q", got, again.Replaced)
	}
}

func TestDamagedDatabaseIsKept(t *testing.T) {
	garbage := bytes.Repeat([]byte("this is not a database "), 500)
	path := filepath.Join(t.TempDir(), "mosaic.db")
	if err := os.WriteFile(path, garbage, 0o600); err != nil {
		t.Fatal(err)
	}
	s := openAt(t, path)
	write(t, s, Batch{Agents: []agent.Agent{run("aaaa", start)}})
	if kept, err := os.ReadFile(s.Replaced); err != nil || !bytes.Equal(kept, garbage) {
		t.Errorf("the damaged file was not kept at %q: %v", s.Replaced, err)
	}

	// Damage inside of a real database.
	path = filepath.Join(t.TempDir(), "mosaic.db")
	good, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 200 {
		write(t, good, Batch{Agents: []agent.Agent{run(fmt.Sprintf("%04d", i), start)}})
	}
	good.Close()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := 4096; i < len(content); i += 16 {
		content[i] ^= 0xff
	}
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	if s := openAt(t, path); s.Replaced == "" {
		t.Error("damaged pages were not noticed")
	}
}

func TestNewerDatabaseIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mosaic.db")
	s := openAt(t, path)
	if _, err := s.db.Exec("PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	s.Close()
	before := must(os.ReadFile(path))(t)
	if _, err := Open(t.Context(), path); err == nil || !strings.Contains(err.Error(), "newer MOSAIC") {
		t.Errorf("error = %v", err)
	}
	if after := must(os.ReadFile(path))(t); !bytes.Equal(before, after) {
		t.Error("a refused database was changed")
	}
}

func TestRetention(t *testing.T) {
	s, ctx := newStore(t), t.Context()
	day := 24 * time.Hour
	gone, recent, alive := run("gone", start), run("recent", start), run("alive", start)
	if gone.Exit(start.Add(day)) != nil || recent.Exit(start.Add(9*day)) != nil {
		t.Fatal("setup")
	}
	write(t, s, Batch{Agents: []agent.Agent{gone, recent, alive}, Events: []agent.Event{{At: start}, {At: start.Add(9 * day)}}})
	for i := range 10 {
		sample := agent.Sample{At: start.Add(time.Duration(i) * day)}
		write(t, s, Batch{Samples: map[string]agent.Sample{"gone": sample, "alive": sample}})
	}
	removed := must(s.Enforce(ctx, start.Add(5*day), 1<<30))(t)
	if want := (Removed{Agents: 1, Samples: 10, Events: 1}); removed != want {
		t.Errorf("removed %+v, want %+v", removed, want)
	}
	stats := must(s.Stats(ctx))(t)
	// The samples of the removed run go with it.
	if stats.Agents != 2 || stats.Samples != 5 || stats.Events != 1 || !stats.OldestSampleAt.Equal(start.Add(5*day)) {
		t.Errorf("left: %+v", stats)
	}
	if removed := must(s.Enforce(ctx, start.Add(5*day), 1<<30))(t); removed != (Removed{}) {
		t.Errorf("the second run removed %+v", removed)
	}
}

func TestSizeLimitRemovesOldestSamples(t *testing.T) {
	s, ctx := newStore(t), t.Context()
	batch := Batch{Agents: []agent.Agent{run("aaaa", start)}}
	const samples = 5000
	tx := must(s.db.Begin())(t)
	if err := writeAgent(ctx, tx, batch.Agents[0]); err != nil {
		t.Fatal(err)
	}
	for i := range samples {
		if _, err := tx.Exec("INSERT INTO samples (agent_id, at, resident, cpu_ms, processes) VALUES ('aaaa', ?, 1, 1, 1)", i); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	limit := must(s.used(ctx))(t) / 2
	removed := must(s.Enforce(ctx, time.UnixMilli(0), limit))(t)
	if used := must(s.used(ctx))(t); used > limit {
		t.Errorf("%d bytes used, limit %d", used, limit)
	}
	stats := must(s.Stats(ctx))(t)
	if removed.ForSize == 0 || removed.ForSize != removed.Samples || stats.Samples != samples-int(removed.Samples) ||
		stats.Samples < samples/4 || stats.Agents != 1 || stats.OldestSampleAt.UnixMilli() != removed.Samples {
		t.Errorf("removed %+v, left %+v", removed, stats)
	}
	var free int
	if err := s.db.QueryRow("PRAGMA freelist_count").Scan(&free); err != nil || free != 0 {
		t.Errorf("%d free pages were not returned to the disk (%v)", free, err)
	}
	// A limit below the size of an empty database must not loop forever.
	must(s.Enforce(ctx, time.UnixMilli(0), 1))(t)
}

func TestFilesArePrivateAndPathsAreLiteral(t *testing.T) {
	name := "a b#c%20d"
	if runtime.GOOS != "windows" {
		name += "?mode=memory&x"
	}
	dir := filepath.Join(t.TempDir(), name)
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	s := openAt(t, filepath.Join(dir, "mosaic.db"))
	write(t, s, Batch{Agents: []agent.Agent{run("aaaa", start)}})
	files := must(os.ReadDir(dir))(t)
	if len(files) != 3 { // database, log and index
		t.Errorf("files = %v", files)
	}
	for _, file := range files {
		info := must(file.Info())(t)
		if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
			t.Errorf("%s has mode %v", file.Name(), info.Mode())
		}
	}
}
