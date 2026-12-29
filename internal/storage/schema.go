package storage

import (
	"context"
	"database/sql"
	"fmt"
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
