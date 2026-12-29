package api

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/ipc"
)

// The system accepts connections for a daemon that is frozen, and then nobody answers. No command
// may wait for that without a limit.
func TestDaemonThatDoesNotAnswer(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	listener, err := ipc.Listen(dir) // and never accept
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	client := NewClient(dir)
	if client.timeout <= 0 {
		t.Fatal("a new client waits without a limit")
	}
	client.timeout = 50 * time.Millisecond
	if _, err := client.Status(t.Context()); err == nil || !strings.Contains(err.Error(), "did not answer within 50ms") {
		t.Errorf("status: %v", err)
	}
	if err := client.Shutdown(t.Context()); err == nil || !strings.Contains(err.Error(), "did not answer within 50ms") {
		t.Errorf("shutdown: %v", err)
	}
}
