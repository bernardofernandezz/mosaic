// Package ipc connects the command line with the daemon of the same user on the same machine.
//
// It owns the private state directory, the lock that allows one daemon per directory, and the
// channel: a Unix socket on Linux and a named pipe on Windows. SECURITY.md states the guarantees.
package ipc

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ErrNotRunning means that no daemon listens for this state directory.
var ErrNotRunning = errors.New("the daemon is not running")

// ErrLocked means that a daemon already uses this state directory.
var ErrLocked = errors.New("another daemon already uses this state directory")

// The locks of a state directory. The system releases them when their holder ends in any way.
const (
	DaemonLock = "daemon.lock" // held by the daemon as long as it runs
	StartLock  = "start.lock"  // held by "mosaic daemon start" until the daemon answers
)

// Lock takes one of the locks until release is called or the process ends in any way. It does not
// wait, and returns ErrLocked if another process has it.
func Lock(dir, name string) (release func(), err error) {
	file, err := os.OpenFile(filepath.Join(dir, name), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("lock the state directory: %w", err)
	}
	if err := lockFile(file); err != nil {
		file.Close()
		if errors.Is(err, errHeld) {
			return nil, ErrLocked
		}
		return nil, fmt.Errorf("lock the state directory: %w", err)
	}
	return func() { file.Close() }, nil
}
