package daemon

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
)

// maxLogSize limits the log file. One older file is kept, so the log never needs more than twice
// this space.
const maxLogSize = 5 << 20

// LogFile is a log that cannot fill the disk.
type LogFile struct {
	path string
	mu   sync.Mutex
	file *os.File
	size int64
}

// OpenLog opens or creates a log file that only the user can read.
func OpenLog(path string) (*LogFile, error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open the log: %w", err)
	}
	info, err := file.Stat()
	if err != nil {
		file.Close()
		return nil, fmt.Errorf("open the log: %w", err)
	}
	return &LogFile{path: path, file: file, size: info.Size()}, nil
}

// Write appends one entry. A full file is copied to the older one and emptied.
func (l *LogFile) Write(entry []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.size+int64(len(entry)) > maxLogSize {
		// Renaming would be simpler, but Windows refuses it while the file is open, and it always is:
		// the crash output of the Go runtime goes to the same file.
		if err := errors.Join(copyFile(l.path, l.path+".1"), os.Truncate(l.path, 0)); err != nil {
			return 0, fmt.Errorf("start a new log: %w", err)
		}
		l.size = 0
	}
	n, err := l.file.Write(entry)
	l.size += int64(n)
	return n, err
}

// Close closes the file.
func (l *LogFile) Close() error { return l.file.Close() }

func copyFile(from, to string) error {
	source, err := os.Open(from)
	if err != nil {
		return err
	}
	defer source.Close()
	target, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, err = io.Copy(target, source)
	return errors.Join(err, target.Close())
}
