package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// Desktop apps and command line tools can have the same name. The file header tells them apart.
func TestIsGUI(t *testing.T) {
	root := os.Getenv("SystemRoot")
	for file, want := range map[string]bool{
		`explorer.exe`:               true,
		`System32\cmd.exe`:           false,
		`SysWOW64\explorer.exe`:      true, // 32 bits
		`SysWOW64\cmd.exe`:           false,
		`System32\drivers\etc\hosts`: false, // not a program
		`System32\none.exe`:          false,
	} {
		if got := isGUI(filepath.Join(root, file)); got != want {
			t.Errorf("%s: GUI = %v, want %v", file, got, want)
		}
	}
}

// A parent can keep the handle of a child that ended, and with it the process object. Such a
// process must be gone for MOSAIC, not a process that uses zero bytes.
func TestEndedProcessWithAnOpenHandle(t *testing.T) {
	r := newReader(t)
	cmd := startChild(t, "hold", "1") // this test keeps the handle until the cleanup waits for it
	child := find(t, r, cmd.Process.Pid)
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		m, err := r.Memory(child.Identity)
		if errors.Is(err, ErrGone) {
			break
		}
		if time.Now().After(deadline) {
			resident := "nothing"
			if m.Resident != nil {
				resident = strconv.FormatUint(*m.Resident, 10)
			}
			t.Fatalf("five seconds after its end the process still uses %s bytes, error %v", resident, err)
		}
	}
	// Whether the system still lists it depends on the version and on the moment, so ask directly.
	entry := windows.ProcessEntry32{ProcessID: uint32(child.PID)}
	if _, _, err := r.read(&entry, func(string) bool { return false }); !errors.Is(err, ErrGone) {
		t.Errorf("a listed process that ended: error %v, want ErrGone", err)
	}
	processes, err := r.Processes(func(string) bool { return false })
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range processes {
		if p.Identity == child.Identity {
			t.Error("the ended process is still in the table")
		}
	}
}
