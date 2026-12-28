// Package ipc connects the command line with the daemon of the same user on the same machine.
//
// It owns the private state directory, the lock that allows one daemon per directory, and the
// channel: a Unix socket on Linux and a named pipe on Windows. SECURITY.md states the guarantees.
package ipc

import "errors"

// ErrNotRunning means that no daemon listens for this state directory.
var ErrNotRunning = errors.New("the daemon is not running")

// ErrLocked means that a daemon already uses this state directory.
var ErrLocked = errors.New("another daemon already uses this state directory")

// The locks of a state directory. The system releases them when their holder ends in any way.
const (
	DaemonLock = "daemon.lock" // held by the daemon as long as it runs
	StartLock  = "start.lock"  // held by "mosaic daemon start" until the daemon answers
)
