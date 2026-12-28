package ipc

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenDirectoryIsRefused(t *testing.T) {
	dir := privateDir(t)
	if err := os.Chmod(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := PrepareDir(dir); err == nil || !strings.Contains(err.Error(), "chmod 700") {
		t.Errorf("error = %v", err)
	}
	if info, err := os.Stat(dir); err != nil || info.Mode().Perm() != 0o750 {
		t.Errorf("the mode was changed to %v (%v)", info.Mode(), err)
	}
}

func TestSocketAfterACrash(t *testing.T) {
	dir := privateDir(t)
	crashed, err := net.Listen("unix", filepath.Join(dir, "daemon.sock"))
	if err != nil {
		t.Fatal(err)
	}
	crashed.(*net.UnixListener).SetUnlinkOnClose(false)
	crashed.Close()
	listener, err := Listen(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if info, err := os.Stat(filepath.Join(dir, "daemon.sock")); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("socket mode %v (%v)", info.Mode(), err)
	}
}

func TestLongPathIsExplained(t *testing.T) {
	dir := filepath.Join(t.TempDir(), strings.Repeat("x", 120))
	for name, err := range map[string]error{
		"listen": second(Listen(dir)),
		"dial":   second(Dial(t.Context(), dir)),
	} {
		if err == nil || !strings.Contains(err.Error(), "MOSAIC_HOME") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func second[T any](_ T, err error) error { return err }
