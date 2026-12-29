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
)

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
	db, err := sql.Open("sqlite", databaseURI(path, info.Size() == 0))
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

// databaseURI builds an SQLite URI, so that no character of the path has a special meaning.
func databaseURI(path string, isNew bool) string {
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

// Close writes everything to the main file and closes it.
func (s *Store) Close() error { return s.db.Close() }
