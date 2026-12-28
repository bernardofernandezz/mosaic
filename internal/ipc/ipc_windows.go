package ipc

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/Microsoft/go-winio"
	"golang.org/x/sys/windows"
)

// PrepareDir creates the state directory for this user, the system and administrators. The
// permissions of a directory that exists are left alone.
func PrepareDir(dir string) error {
	if info, err := os.Stat(dir); err == nil {
		if !info.IsDir() {
			return fmt.Errorf("the state directory %s is a file", dir)
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o700); err != nil {
		return fmt.Errorf("create the state directory: %w", err)
	}
	user, err := currentUser()
	if err != nil {
		return err
	}
	// Full access that new files inherit, and nothing inherited from the parent directory.
	descriptor, err := windows.SecurityDescriptorFromString(
		fmt.Sprintf("D:P(A;OICI;FA;;;%s)(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)", user))
	if err != nil {
		return fmt.Errorf("create the state directory: %w", err)
	}
	path, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return fmt.Errorf("create the state directory: %w", err)
	}
	attributes := windows.SecurityAttributes{SecurityDescriptor: descriptor}
	attributes.Length = uint32(unsafe.Sizeof(attributes))
	if err := windows.CreateDirectory(path, &attributes); err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return fmt.Errorf("create the state directory %s: %w", dir, err)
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
	err = windows.LockFileEx(windows.Handle(file.Fd()),
		windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
	if err != nil {
		file.Close()
		if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
			return nil, ErrLocked
		}
		return nil, fmt.Errorf("lock the state directory: %w", err)
	}
	return func() { file.Close() }, nil
}

// address derives the name of the pipe from the directory. Windows ignores case in paths.
func address(dir string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(dir))))
	return `\\.\pipe\mosaic-` + hex.EncodeToString(sum[:8])
}

// Listen opens the channel for the current user only. Connections from other machines are rejected
// by go-winio.
func Listen(dir string) (net.Listener, error) {
	user, err := currentUser()
	if err != nil {
		return nil, err
	}
	// The owner is stated because an elevated process would otherwise create an object that belongs
	// to the group of administrators, which clients do not accept.
	listener, err := winio.ListenPipe(address(dir), &winio.PipeConfig{
		SecurityDescriptor: fmt.Sprintf("O:%sD:P(A;;GRGW;;;%s)", user, user),
	})
	if err != nil {
		return nil, fmt.Errorf("open the pipe: %w", err)
	}
	return listener, nil
}

// Dial connects to the daemon, or returns ErrNotRunning. Any user can create a pipe with any name,
// so the connection is only returned if the pipe belongs to the current user.
func Dial(ctx context.Context, dir string) (net.Conn, error) {
	conn, err := winio.DialPipeContext(ctx, address(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotRunning
	} else if err != nil {
		return nil, err
	}
	user, err := currentUser()
	if err == nil {
		err = checkOwner(conn, user)
	}
	if err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}

func checkOwner(conn net.Conn, user string) error {
	pipe, ok := conn.(interface{ Fd() uintptr })
	if !ok {
		return errors.New("cannot check who owns the pipe")
	}
	descriptor, err := windows.GetSecurityInfo(windows.Handle(pipe.Fd()), windows.SE_KERNEL_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return fmt.Errorf("check who owns the pipe: %w", err)
	}
	owner, _, err := descriptor.Owner()
	if err != nil {
		return fmt.Errorf("check who owns the pipe: %w", err)
	}
	if owner.String() != user {
		return fmt.Errorf("the pipe of the daemon belongs to another user (%s). MOSAIC does not talk to it", owner)
	}
	return nil
}

func currentUser() (string, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", fmt.Errorf("read the current user: %w", err)
	}
	return user.User.Sid.String(), nil
}
