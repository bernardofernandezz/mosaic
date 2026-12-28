package ipc

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

// maxSocketPath is the size of sun_path in the kernel, minus the final zero byte.
const maxSocketPath = 107

// PrepareDir creates the state directory for this user alone. A directory that exists must already
// be private. It is not corrected silently, because MOSAIC_HOME can point to any directory.
func PrepareDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create the state directory: %w", err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		return fmt.Errorf("check the state directory: %w", err)
	}
	if owner, ok := info.Sys().(*syscall.Stat_t); ok && int(owner.Uid) != os.Geteuid() {
		return fmt.Errorf("the state directory %s belongs to another user", dir)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("the state directory %s is open to other users. Run: chmod 700 %s", dir, dir)
	}
	return nil
}

// Lock takes one of the locks until release is called or the process ends in any way. It does not
// wait, and returns ErrLocked if another process has it.
func Lock(dir, name string) (release func(), err error) {
	file, err := os.OpenFile(filepath.Join(dir, name), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("lock the state directory: %w", err)
	}
	if err := unix.Flock(int(file.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		file.Close()
		if errors.Is(err, unix.EWOULDBLOCK) {
			return nil, ErrLocked
		}
		return nil, fmt.Errorf("lock the state directory: %w", err)
	}
	return func() { file.Close() }, nil
}

func address(dir string) (string, error) {
	path := filepath.Join(dir, "daemon.sock")
	if len(path) > maxSocketPath {
		return "", fmt.Errorf("the path %s is too long for a Unix socket. Set MOSAIC_HOME to a shorter directory", path)
	}
	return path, nil
}

// Listen opens the channel. The caller must hold the lock, so a socket that exists is a leftover of
// a crash.
func Listen(dir string) (net.Listener, error) {
	path, err := address(dir)
	if err != nil {
		return nil, err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("remove the old socket: %w", err)
	}
	listener, err := net.Listen("unix", path)
	if err != nil {
		return nil, fmt.Errorf("open the socket: %w", err)
	}
	// The directory already keeps everybody else out. This protects the socket if it is ever moved.
	if err := os.Chmod(path, 0o600); err != nil {
		listener.Close()
		return nil, fmt.Errorf("protect the socket: %w", err)
	}
	return listener, nil
}

// Dial connects to the daemon, or returns ErrNotRunning.
func Dial(ctx context.Context, dir string) (net.Conn, error) {
	path, err := address(dir)
	if err != nil {
		return nil, err
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", path)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ECONNREFUSED) {
		return nil, ErrNotRunning
	}
	return conn, err
}
