package daemon

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLogIsLimited(t *testing.T) {
	path := filepath.Join(t.TempDir(), "daemon.log")
	log, err := OpenLog(path)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	// The crash output of the Go runtime goes to the same file through another handle.
	crash, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer crash.Close()

	entry := []byte(strings.Repeat("x", 1<<20-1) + "\n")
	for range 12 {
		if _, err := log.Write(entry); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := crash.WriteString("panic: last words\n"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{path, path + ".1"} {
		if info, err := os.Stat(name); err != nil || info.Size() == 0 || info.Size() > maxLogSize {
			t.Errorf("%s: %+v (%v), limit %d", name, info, err, maxLogSize)
		}
	}
	if content, err := os.ReadFile(path); err != nil || !strings.HasSuffix(string(content), "x\npanic: last words\n") {
		t.Errorf("the crash output is not at the end of the log: %v", err)
	}
}
