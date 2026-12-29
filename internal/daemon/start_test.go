package daemon

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWhyTheDaemonGaveUp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "daemon.log")
	before := `{"level":"ERROR","msg":"daemon failed","error":"an older problem"}` + "\n"
	if err := os.WriteFile(path, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	if reason := lastError(path, int64(len(before))); reason != "" {
		t.Errorf("an old failure was reported again: %q", reason)
	}
	after := "not JSON\n" + `{"level":"INFO","msg":"daemon started"}` + "\n" + `{"level":"ERROR","msg":"daemon failed","error":"the disk is full"}` + "\n"
	if err := os.WriteFile(path, []byte(before+after), 0o600); err != nil {
		t.Fatal(err)
	}
	if reason := lastError(path, int64(len(before))); reason != "the disk is full" {
		t.Errorf("reason = %q", reason)
	}
}
