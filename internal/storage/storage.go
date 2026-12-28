// Package storage keeps runs, samples and events in SQLite.
package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"modernc.org/sqlite"

	"github.com/bernardofernandezz/mosaic/internal/agent"
)

// migrations turn a database of version n into version n+1. Append to the list. Never change an
// entry that was released.
var migrations = []string{`
CREATE TABLE agents (
	id           TEXT PRIMARY KEY,
	integration  TEXT NOT NULL,
	level        TEXT NOT NULL,
	phase        TEXT NOT NULL,
	outcome      TEXT,
	pid          INTEGER NOT NULL,
	start        INTEGER NOT NULL,
	parent_id    TEXT,
	executable   TEXT,
	project      TEXT,
	started_at   INTEGER NOT NULL,
	last_seen_at INTEGER NOT NULL,
	exited_at    INTEGER,
	CHECK ((phase = 'exited') = (exited_at IS NOT NULL))
) STRICT;
CREATE TABLE samples (
	agent_id     TEXT NOT NULL REFERENCES agents (id) ON DELETE CASCADE,
	at           INTEGER NOT NULL,
	resident     INTEGER,
	proportional INTEGER,
	private      INTEGER,
	committed    INTEGER,
	swap         INTEGER,
	cgroup       INTEGER,
	peak         INTEGER,
	cpu_ms       INTEGER NOT NULL,
	processes    INTEGER NOT NULL,
	PRIMARY KEY (agent_id, at)
) STRICT, WITHOUT ROWID;
CREATE INDEX samples_by_time ON samples (at);
CREATE TABLE events (
	id       INTEGER PRIMARY KEY,
	at       INTEGER NOT NULL,
	kind     TEXT NOT NULL,
	agent_id TEXT,
	message  TEXT NOT NULL
) STRICT;
CREATE INDEX events_by_time ON events (at);
`}

// Store is an open database. Its methods can be used by several goroutines.
type Store struct {
	db   *sql.DB
	path string
	// Replaced is the new name of a damaged database that Open moved away. Usually empty.
	Replaced string
}

// Open opens or creates the database. A damaged file is renamed, never deleted, and a new database
// takes its place. A database of a newer MOSAIC is refused.
func Open(ctx context.Context, path string) (*Store, error) {
	store, err := open(ctx, path)
	if !errors.Is(err, errDamaged) {
		return store, err
	}
	replaced := path + ".damaged-" + time.Now().UTC().Format("20060102T150405Z")
	for _, suffix := range []string{"", "-wal", "-shm"} {
		if err := os.Rename(path+suffix, replaced+suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("the database is damaged and could not be moved away: %w", err)
		}
	}
	if store, err = open(ctx, path); err != nil {
		return nil, err
	}
	store.Replaced = replaced
	return store, nil
}

var errDamaged = errors.New("the database is damaged")

func open(ctx context.Context, path string) (_ *Store, err error) {
	// SQLite would create the file readable for everybody. Its helper files copy these permissions.
	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open the database: %w", err)
	}
	info, err := file.Stat()
	file.Close()
	if err != nil {
		return nil, fmt.Errorf("open the database: %w", err)
	}
	db, err := sql.Open("sqlite", address(path, info.Size() == 0))
	if err != nil {
		return nil, fmt.Errorf("open the database: %w", err)
	}
	defer func() {
		if err != nil {
			db.Close()
		}
		if isDamage(err) {
			err = errDamaged
		}
	}()
	// ponytail: one connection serves readers and the writer in turn. WAL allows parallel readers
	// if requests ever have to wait noticeably.
	db.SetMaxOpenConns(1)

	var verdict string
	if err := db.QueryRowContext(ctx, "PRAGMA quick_check(1)").Scan(&verdict); err != nil {
		return nil, fmt.Errorf("check the database: %w", err)
	}
	if verdict != "ok" {
		return nil, errDamaged
	}
	if err := migrate(ctx, db); err != nil {
		return nil, err
	}
	return &Store{db: db, path: path}, nil
}

// address builds an SQLite URI, so that no character of the path has a special meaning.
func address(path string, isNew bool) string {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path // C:/Users/...
	}
	pragmas := []string{"busy_timeout(5000)", "journal_mode(wal)", "synchronous(normal)", "foreign_keys(on)"}
	if isNew {
		// This must come before the first write. On an existing database it would change the file,
		// even one that is about to be refused.
		pragmas = append([]string{"auto_vacuum(incremental)"}, pragmas...)
	}
	return (&url.URL{Scheme: "file", Path: path, RawQuery: url.Values{"_pragma": pragmas}.Encode()}).String()
}

func isDamage(err error) bool {
	const corrupt, notADatabase = 11, 26 // SQLITE_CORRUPT, SQLITE_NOTADB
	var failure *sqlite.Error
	if !errors.As(err, &failure) {
		return false
	}
	code := failure.Code() & 0xff
	return code == corrupt || code == notADatabase
}

func migrate(ctx context.Context, db *sql.DB) error {
	var version int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("read the database version: %w", err)
	}
	if version > len(migrations) {
		return fmt.Errorf("the database was written by a newer MOSAIC (version %d, this one knows %d). Install that version, or move the state directory away", version, len(migrations))
	}
	for ; version < len(migrations); version++ {
		// The version is part of the transaction, so a crash leaves either the old or the new schema.
		script := fmt.Sprintf("BEGIN IMMEDIATE;%s;PRAGMA user_version = %d;COMMIT", migrations[version], version+1)
		if _, err := db.ExecContext(ctx, script); err != nil {
			return fmt.Errorf("create version %d of the database: %w", version+1, err)
		}
	}
	return nil
}

// Close writes everything to the main file and closes it.
func (s *Store) Close() error { return s.db.Close() }

// Batch is what one scan has to write.
type Batch struct {
	// Agents are inserted, or updated if they are known. A run that exited is never changed again.
	Agents []agent.Agent
	// Samples are stored by agent ID.
	Samples map[string]agent.Sample
	Events  []agent.Event
}

// Write stores a batch completely or not at all.
func (s *Store) Write(ctx context.Context, b Batch) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("write to the database: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // does nothing after Commit
	for _, a := range b.Agents {
		if err := writeAgent(ctx, tx, a); err != nil {
			return fmt.Errorf("record agent %s: %w", a.ID, err)
		}
	}
	for id, sample := range b.Samples {
		m := sample.Memory
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO samples
			(agent_id, at, resident, proportional, private, committed, swap, cgroup, peak, cpu_ms, processes)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			id, sample.At.UnixMilli(), m.Resident, m.Proportional, m.Private, m.Commit, m.Swap, m.Cgroup,
			sample.PeakBytes, int64(sample.CPUSeconds*1000), sample.Processes); err != nil {
			return fmt.Errorf("record a sample of agent %s: %w", id, err)
		}
	}
	for _, e := range b.Events {
		if err := writeEvent(ctx, tx, e); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("write to the database: %w", err)
	}
	return nil
}

func writeAgent(ctx context.Context, tx *sql.Tx, a agent.Agent) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO agents
		(id, integration, level, phase, outcome, pid, start, parent_id, executable, project, started_at, last_seen_at, exited_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET phase = excluded.phase, outcome = excluded.outcome,
			last_seen_at = excluded.last_seen_at, exited_at = excluded.exited_at
		WHERE agents.phase <> 'exited'`,
		a.ID, a.Integration, a.Level, a.Phase, a.Outcome, a.Process.PID, int64(a.Process.Start), a.ParentID,
		a.Executable, a.Project, a.StartedAt.UnixMilli(), a.LastSeenAt.UnixMilli(), millis(a.ExitedAt))
	return err
}

func writeEvent(ctx context.Context, tx *sql.Tx, e agent.Event) error {
	if _, err := tx.ExecContext(ctx, "INSERT INTO events (at, kind, agent_id, message) VALUES (?, ?, ?, ?)",
		e.At.UnixMilli(), e.Kind, e.AgentID, e.Message); err != nil {
		return fmt.Errorf("record an event: %w", err)
	}
	return nil
}

func millis(t *time.Time) *int64 {
	if t == nil {
		return nil
	}
	return new(t.UnixMilli())
}

const agentColumns = `id, integration, level, phase, outcome, pid, start, parent_id, executable, project,
	started_at, last_seen_at, exited_at`

// Agents returns recorded runs, newest first.
func (s *Store) Agents(ctx context.Context, limit int) ([]agent.Agent, error) {
	return s.agents(ctx, "ORDER BY started_at DESC, id LIMIT ?", limit)
}

// Running returns the runs that were alive when they were last recorded.
func (s *Store) Running(ctx context.Context) ([]agent.Agent, error) {
	return s.agents(ctx, "WHERE phase <> 'exited'")
}

// Find returns the runs whose ID starts with a prefix, at most limit of them.
func (s *Store) Find(ctx context.Context, prefix string, limit int) ([]agent.Agent, error) {
	return s.agents(ctx, "WHERE substr(id, 1, length(?)) = ? ORDER BY id LIMIT ?", prefix, prefix, limit)
}

func (s *Store) agents(ctx context.Context, clause string, args ...any) ([]agent.Agent, error) {
	return query(ctx, s.db, "SELECT "+agentColumns+" FROM agents "+clause, args, func(rows *sql.Rows) (agent.Agent, error) {
		var a agent.Agent
		var started, seen int64
		var exited *int64
		err := rows.Scan(&a.ID, &a.Integration, &a.Level, &a.Phase, &a.Outcome, &a.Process.PID, &a.Process.Start,
			&a.ParentID, &a.Executable, &a.Project, &started, &seen, &exited)
		a.StartedAt, a.LastSeenAt = fromMilli(started), fromMilli(seen)
		if exited != nil {
			a.ExitedAt = new(fromMilli(*exited))
		}
		return a, err
	})
}

// Samples returns the newest samples of a run since a moment, oldest first.
func (s *Store) Samples(ctx context.Context, id string, since time.Time, limit int) ([]agent.Sample, error) {
	return query(ctx, s.db, `SELECT * FROM (
			SELECT at, resident, proportional, private, committed, swap, cgroup, peak, cpu_ms, processes
			FROM samples WHERE agent_id = ? AND at >= ? ORDER BY at DESC LIMIT ?
		) ORDER BY at`, []any{id, since.UnixMilli(), limit},
		func(rows *sql.Rows) (agent.Sample, error) {
			var sample agent.Sample
			var at, cpu int64
			m := &sample.Memory
			err := rows.Scan(&at, &m.Resident, &m.Proportional, &m.Private, &m.Commit, &m.Swap, &m.Cgroup,
				&sample.PeakBytes, &cpu, &sample.Processes)
			sample.At, sample.CPUSeconds = fromMilli(at), float64(cpu)/1000
			return sample, err
		})
}

// History summarises the samples of a run, or returns nil if there are none. The measure is the one
// that the samples of this run have, which depends on the system that recorded them.
func (s *Store) History(ctx context.Context, id string) (*agent.History, error) {
	var h agent.History
	var first, last sql.NullInt64
	var average, peak sql.NullFloat64
	var measure sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT count(*), min(at), max(at), max(peak),
			avg(coalesce(proportional, private, resident)),
			max(CASE WHEN proportional IS NOT NULL THEN 'proportional'
			         WHEN private IS NOT NULL THEN 'private' ELSE 'resident' END)
		FROM samples WHERE agent_id = ?`, id).Scan(&h.Samples, &first, &last, &peak, &average, &measure)
	if err != nil {
		return nil, fmt.Errorf("read the history of agent %s: %w", id, err)
	}
	if h.Samples == 0 {
		return nil, nil
	}
	h.FirstAt, h.LastAt = fromMilli(first.Int64), fromMilli(last.Int64)
	h.Measure, h.AverageBytes, h.PeakBytes = measure.String, uint64(average.Float64), uint64(peak.Float64)
	return &h, nil
}

// Events returns the audit log, newest first. An empty ID means all agents and MOSAIC itself.
func (s *Store) Events(ctx context.Context, id string, limit int) ([]agent.Event, error) {
	return query(ctx, s.db, `SELECT at, kind, agent_id, message FROM events
		WHERE ? = '' OR agent_id = ? ORDER BY at DESC, id DESC LIMIT ?`, []any{id, id, limit},
		func(rows *sql.Rows) (agent.Event, error) {
			var e agent.Event
			var at int64
			err := rows.Scan(&at, &e.Kind, &e.AgentID, &e.Message)
			e.At = fromMilli(at)
			return e, err
		})
}

// query collects all rows, so that the only connection is free again when it returns.
func query[T any](ctx context.Context, db *sql.DB, statement string, args []any, scan func(*sql.Rows) (T, error)) ([]T, error) {
	rows, err := db.QueryContext(ctx, statement, args...)
	if err != nil {
		return nil, fmt.Errorf("read the database: %w", err)
	}
	defer rows.Close()
	list := []T{}
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("read the database: %w", err)
		}
		list = append(list, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read the database: %w", err)
	}
	return list, nil
}

// Stats describes the database.
type Stats struct {
	Path                    string
	Size                    int64 // with the write-ahead log
	Agents, Samples, Events int
	OldestSampleAt          *time.Time
}

// Stats counts what is stored.
func (s *Store) Stats(ctx context.Context) (Stats, error) {
	stats := Stats{Path: s.path}
	var oldest *int64
	err := s.db.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM agents), (SELECT count(*) FROM samples),
		(SELECT count(*) FROM events), (SELECT min(at) FROM samples)`).
		Scan(&stats.Agents, &stats.Samples, &stats.Events, &oldest)
	if err != nil {
		return Stats{}, fmt.Errorf("read the database: %w", err)
	}
	if oldest != nil {
		stats.OldestSampleAt = new(fromMilli(*oldest))
	}
	for _, suffix := range []string{"", "-wal"} {
		if info, err := os.Stat(s.path + suffix); err == nil {
			stats.Size += info.Size()
		}
	}
	return stats, nil
}

// Removed counts what Enforce deleted.
type Removed struct {
	Agents, Samples, Events int64
	// ForSize is the part of Samples that was younger than the retention age.
	ForSize int64
}

// Enforce deletes what is older than the cutoff. If the database is still larger than maxSize, it
// also deletes the oldest samples. Running agents always stay.
func (s *Store) Enforce(ctx context.Context, cutoff time.Time, maxSize int64) (Removed, error) {
	var removed Removed
	for _, step := range []struct {
		count     *int64
		statement string
	}{
		{&removed.Samples, "DELETE FROM samples WHERE at < ?"},
		{&removed.Events, "DELETE FROM events WHERE at < ?"},
		{&removed.Agents, "DELETE FROM agents WHERE phase = 'exited' AND exited_at < ?"},
	} {
		n, err := s.delete(ctx, step.statement, cutoff.UnixMilli())
		if err != nil {
			return removed, err
		}
		*step.count = n
	}
	for {
		used, err := s.used(ctx)
		if err != nil {
			return removed, err
		}
		if used <= maxSize {
			break
		}
		// A tenth at a time, so that one run does not remove much more than needed.
		n, err := s.delete(ctx, `DELETE FROM samples WHERE at <= (
			SELECT at FROM samples ORDER BY at LIMIT 1 OFFSET (SELECT count(*) / 10 FROM samples))`)
		if err != nil {
			return removed, err
		}
		if n == 0 {
			break // what is left is not samples
		}
		removed.Samples += n
		removed.ForSize += n
	}
	if removed != (Removed{}) {
		if _, err := s.db.ExecContext(ctx, "PRAGMA incremental_vacuum"); err != nil {
			return removed, fmt.Errorf("return free space: %w", err)
		}
	}
	return removed, nil
}

func (s *Store) delete(ctx context.Context, statement string, args ...any) (int64, error) {
	result, err := s.db.ExecContext(ctx, statement, args...)
	if err != nil {
		return 0, fmt.Errorf("remove old history: %w", err)
	}
	return result.RowsAffected()
}

// used returns the size of the content, without pages that are already free.
func (s *Store) used(ctx context.Context) (int64, error) {
	var used int64
	err := s.db.QueryRowContext(ctx, `SELECT (page_count - freelist_count) * page_size
		FROM pragma_page_count, pragma_freelist_count, pragma_page_size`).Scan(&used)
	if err != nil {
		return 0, fmt.Errorf("measure the database: %w", err)
	}
	return used, nil
}

// fromMilli returns a time in UTC, because that is what clients are promised.
func fromMilli(ms int64) time.Time { return time.UnixMilli(ms).UTC() }
