package ipc

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func privateDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "state")
	if err := PrepareDir(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestConversation(t *testing.T) {
	dir := privateDir(t)
	if _, err := Dial(t.Context(), dir); !errors.Is(err, ErrNotRunning) {
		t.Fatalf("without a daemon: %v, want ErrNotRunning", err)
	}
	listener, err := Listen(dir)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		if conn, err := listener.Accept(); err == nil {
			_, _ = io.WriteString(conn, "hello")
			conn.Close()
		}
	}()
	conn, err := Dial(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadAll(conn); string(got) != "hello" {
		t.Errorf("received %q, %v", got, err)
	}
	conn.Close()
	listener.Close()
	if _, err := Dial(t.Context(), dir); !errors.Is(err, ErrNotRunning) {
		t.Errorf("after the daemon ended: %v, want ErrNotRunning", err)
	}
}

func TestOneDaemonPerDirectory(t *testing.T) {
	dir := privateDir(t)
	release, err := Lock(dir, DaemonLock)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Lock(dir, DaemonLock); !errors.Is(err, ErrLocked) {
		t.Errorf("second lock: %v, want ErrLocked", err)
	}
	if other, err := Lock(privateDir(t), DaemonLock); err != nil {
		t.Errorf("another directory: %v", err)
	} else {
		other()
	}
	release()
	if again, err := Lock(dir, DaemonLock); err != nil {
		t.Errorf("after the release: %v", err)
	} else {
		again()
	}
}

func TestPrepareDirIsRepeatable(t *testing.T) {
	dir := privateDir(t)
	if err := PrepareDir(dir); err != nil {
		t.Error(err)
	}
	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if PrepareDir(file) == nil {
		t.Error("a file was accepted as state directory")
	}
}
