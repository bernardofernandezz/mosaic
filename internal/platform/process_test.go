package platform

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestProcessIsDescribed(t *testing.T) {
	r := newReader(t)
	before := time.Now()
	child := find(t, r, startChild(t, "hold", "1", "marker").Process.Pid)
	self := find(t, r, os.Getpid())

	if child.Parent != self.PID || self.Start > child.Start {
		t.Errorf("child %+v does not follow its parent %+v", child, self)
	}
	if want := strings.TrimSuffix(filepath.Base(testBinary), ".exe"); self.Name != want {
		t.Errorf("name = %q, want %q", self.Name, want)
	}
	if want := []string{"1", "marker"}; !slices.Equal(child.Args, want) {
		t.Errorf("arguments = %q, want %q", child.Args, want)
	}
	if off := child.StartedAt.Sub(before).Abs(); off > 3*time.Second {
		t.Errorf("start time is %v away from the real one", off)
	}
	if child.GUI || child.Zombie {
		t.Errorf("a running console program is reported as GUI or zombie: %+v", child)
	}
	details, err := r.Describe(child.Identity)
	if err != nil {
		t.Fatal(err)
	}
	same, err := sameFile(details.Executable, testBinary)
	if err != nil || !same {
		t.Errorf("executable = %q, want the test binary %q (%v)", details.Executable, testBinary, err)
	}
}

func sameFile(a, b string) (bool, error) {
	first, err := os.Stat(a)
	if err != nil {
		return false, err
	}
	second, err := os.Stat(b)
	return os.SameFile(first, second), err
}

func TestReusedPIDIsNotMeasured(t *testing.T) {
	r := newReader(t)
	cmd := startChild(t, "hold", "1")
	id := find(t, r, cmd.Process.Pid).Identity

	other := Identity{PID: id.PID, Start: id.Start - 1}
	if _, err := r.Memory(other); !errors.Is(err, ErrGone) {
		t.Errorf("Memory of an earlier process with the same PID: %v, want ErrGone", err)
	}
	if _, err := r.Describe(other); !errors.Is(err, ErrGone) {
		t.Errorf("Describe of an earlier process with the same PID: %v, want ErrGone", err)
	}
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	if _, err := r.Memory(id); !errors.Is(err, ErrGone) {
		t.Errorf("Memory of a process that ended: %v, want ErrGone", err)
	}
}

func TestCPUGrows(t *testing.T) {
	r := newReader(t)
	pid := startChild(t, "spin").Process.Pid
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if cpu := find(t, r, pid).CPU; cpu >= 200*time.Millisecond {
			return
		} else if time.Now().After(deadline) {
			t.Fatalf("a spinning process has used only %v", cpu)
		}
	}
}

// The daemon does this at every scan, so its cost is the cost of MOSAIC.
func BenchmarkProcesses(b *testing.B) {
	r, err := NewReader()
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		list, err := r.Processes(func(string) bool { return false })
		if err != nil {
			b.Fatal(err)
		}
		b.ReportMetric(float64(len(list)), "processes")
	}
}
