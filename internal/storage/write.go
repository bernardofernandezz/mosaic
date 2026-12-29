package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
)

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
		if err := writeSample(ctx, tx, id, sample); err != nil {
			return fmt.Errorf("record a sample of agent %s: %w", id, err)
		}
	}
	for _, e := range b.Events {
		if err := writeEvent(ctx, tx, e); err != nil {
			return fmt.Errorf("record an event: %w", err)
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
		a.Executable, a.Project, a.StartedAt.UnixMilli(), a.LastSeenAt.UnixMilli(), toMillis(a.ExitedAt))
	return err
}

func writeSample(ctx context.Context, tx *sql.Tx, id string, s agent.Sample) error {
	m := s.Memory
	_, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO samples
		(agent_id, at, resident, proportional, private, committed, swap, cgroup, peak, cpu_ms, processes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, s.At.UnixMilli(), m.Resident, m.Proportional, m.Private, m.Commit, m.Swap, m.Cgroup,
		s.PeakBytes, int64(s.CPUSeconds*1000), s.Processes)
	return err
}

func writeEvent(ctx context.Context, tx *sql.Tx, e agent.Event) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO events (at, kind, agent_id, message) VALUES (?, ?, ?, ?)",
		e.At.UnixMilli(), e.Kind, e.AgentID, e.Message)
	return err
}

func toMillis(t *time.Time) *int64 {
	if t == nil {
		return nil
	}
	return new(t.UnixMilli())
}
