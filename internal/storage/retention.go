package storage

import (
	"context"
	"fmt"
	"time"
)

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
