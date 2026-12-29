package storage

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
)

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
		a.StartedAt, a.LastSeenAt = fromMillis(started), fromMillis(seen)
		if exited != nil {
			a.ExitedAt = new(fromMillis(*exited))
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
			sample.At, sample.CPUSeconds = fromMillis(at), float64(cpu)/1000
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
	h.FirstAt, h.LastAt = fromMillis(first.Int64), fromMillis(last.Int64)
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
			e.At = fromMillis(at)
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
		stats.OldestSampleAt = new(fromMillis(*oldest))
	}
	for _, suffix := range []string{"", "-wal"} {
		if info, err := os.Stat(s.path + suffix); err == nil {
			stats.Size += info.Size()
		}
	}
	return stats, nil
}

// fromMillis returns a time in UTC, because that is what clients are promised.
func fromMillis(ms int64) time.Time { return time.UnixMilli(ms).UTC() }
