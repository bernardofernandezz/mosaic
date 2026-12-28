package platform

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The test binary starts itself again as a child with known behaviour. Tests read only such
// children and themselves.
func TestMain(m *testing.M) {
	switch os.Getenv("MOSAIC_TEST_CHILD") {
	case "":
		os.Exit(m.Run())
	case "hold": // keep an amount of memory
		mib, _ := strconv.Atoi(os.Args[1])
		block := make([]byte, mib<<20)
		for i := 0; i < len(block); i += 512 {
			block[i] = byte(i)
		}
		fmt.Println("ready")
		_, _ = io.Copy(io.Discard, os.Stdin)
		runtime.KeepAlive(block)
	case "wait":
		_, _ = io.Copy(io.Discard, os.Stdin)
	case "spin": // use one CPU until told to stop
		go func() {
			for { //nolint:staticcheck // using a whole CPU is the point
			}
		}()
		fmt.Println("ready")
		_, _ = io.Copy(io.Discard, os.Stdin)
	case "parent": // run a child that uses CPU and is gone before anybody looks
		child := exec.Command(testBinary)
		child.Env = append(os.Environ(), "MOSAIC_TEST_CHILD=burn")
		if err := child.Run(); err != nil {
			panic(err)
		}
		fmt.Println("ready")
		_, _ = io.Copy(io.Discard, os.Stdin)
	case "burn":
		for end := time.Now().Add(300 * time.Millisecond); time.Now().Before(end); {
		}
	}
}

// ARCHITECTURE.md explains what each capability means on each system.
func TestEveryCapabilityIsDocumented(t *testing.T) {
	document, err := os.ReadFile("../../ARCHITECTURE.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range Capabilities() {
		if !strings.Contains(string(document), "\n| `"+c.Name+"` |") {
			t.Errorf("ARCHITECTURE.md does not list %q", c.Name)
		}
	}
}

// raceEnabled is set by race_test.go.
var raceEnabled bool

// testBinary is absolute, because os.Args[0] can be relative.
var testBinary, _ = os.Executable()

func startChild(t *testing.T, mode string, args ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(testBinary, args...)
	cmd.Env = append(os.Environ(), "MOSAIC_TEST_CHILD="+mode)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		stdin.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	if _, err := bufio.NewReader(stdout).ReadString('\n'); err != nil {
		t.Fatalf("the child did not become ready: %v", err)
	}
	return cmd
}

func newReader(t *testing.T) *Reader {
	t.Helper()
	r, err := NewReader()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func inspectAll(string) bool { return true }

func find(t *testing.T, r *Reader, pid int) Process {
	t.Helper()
	list, err := r.Processes(inspectAll)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(list, func(p Process) bool { return p.PID == pid })
	if i < 0 {
		t.Fatalf("process %d is not among the %d processes found", pid, len(list))
	}
	return list[i]
}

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

func TestMemoryFollowsAllocation(t *testing.T) {
	r := newReader(t)
	const mib = 64
	small := find(t, r, startChild(t, "hold", "1").Process.Pid)
	large := find(t, r, startChild(t, "hold", strconv.Itoa(mib+1)).Process.Pid)
	a, err := r.Memory(small.Identity)
	if err != nil {
		t.Fatal(err)
	}
	b, err := r.Memory(large.Identity)
	if err != nil {
		t.Fatal(err)
	}
	for name, pair := range map[string][2]*uint64{
		"resident":     {a.Resident, b.Resident},
		"proportional": {a.Proportional, b.Proportional},
		"private":      {a.Private, b.Private},
		"commit":       {a.Commit, b.Commit},
	} {
		if pair[0] == nil {
			t.Logf("%s: not measured on this system", name)
			continue
		}
		// Both children run the same program, so the difference is the block. Allow 10 MiB for the runtime.
		most := int64(mib + 10)
		if raceEnabled {
			most += 3 * mib // the race detector keeps shadow memory for every byte
		}
		if diff := int64(*pair[1]-*pair[0]) >> 20; diff < mib-10 || diff > most {
			t.Errorf("%s grew by %d MiB for a block of %d MiB", name, diff, mib)
		}
	}
	if a.Resident == nil {
		t.Error("resident memory must be measured on every system")
	}
	if measure, bytes := b.Main(); bytes == nil || *bytes == 0 {
		t.Errorf("the main measure %q is empty", measure)
	}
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

func TestHost(t *testing.T) {
	r := newReader(t)
	first, err := r.Host()
	if err != nil {
		t.Fatal(err)
	}
	if first.MemoryTotal == 0 || first.MemoryAvailable == 0 || first.MemoryAvailable > first.MemoryTotal || first.CPUs < 1 {
		t.Errorf("implausible host: %+v", first)
	}
	if first.CPUPercent != nil {
		t.Error("the first reading has nothing to compare with, so CPU must be nil")
	}
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		next, err := r.Host()
		if err != nil {
			t.Fatal(err)
		}
		if next.CPUPercent != nil {
			if *next.CPUPercent < 0 || *next.CPUPercent > 100 {
				t.Errorf("CPU = %v%%", *next.CPUPercent)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("CPU was never measured")
		}
	}
}

// What the capabilities say must be what the readers do.
func TestCapabilitiesMatchReality(t *testing.T) {
	r := newReader(t)
	self := find(t, r, os.Getpid())
	m, err := r.Memory(self.Identity)
	if err != nil {
		t.Fatal(err)
	}
	details, err := r.Describe(self.Identity)
	if err != nil {
		t.Fatal(err)
	}
	host, err := r.Host()
	if err != nil {
		t.Fatal(err)
	}
	works := map[string]bool{
		"memory.resident":     m.Resident != nil,
		"memory.proportional": m.Proportional != nil,
		"memory.private":      m.Private != nil,
		"memory.commit":       m.Commit != nil,
		"memory.swap":         m.Swap != nil,
		"process.project":     details.Directory != "",
		"pressure":            host.Pressure != nil || host.MemoryLow != nil,
	}
	list := Capabilities()
	if len(list) != len(capabilityNames) {
		t.Fatalf("%d capabilities, want %d", len(list), len(capabilityNames))
	}
	for i, c := range list {
		if c.Name != capabilityNames[i] || c.Detail == "" || c.Detail == "MOSAIC has no answer for this system" {
			t.Errorf("capability %d is incomplete: %+v", i, c)
		}
		if c.InUse && c.Platform == Unsupported {
			t.Errorf("%s is in use and unsupported at the same time", c.Name)
		}
		if got, tested := works[c.Name]; tested && got != (c.Platform != Unsupported) {
			t.Errorf("%s is reported as %q, but reading it returned a value: %v", c.Name, c.Platform, got)
		}
		t.Logf("%-20s %-12s in use: %-5v %s", c.Name, c.Platform, c.InUse, c.Detail)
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

func BenchmarkMemory(b *testing.B) {
	r, err := NewReader()
	if err != nil {
		b.Fatal(err)
	}
	list, err := r.Processes(func(string) bool { return false })
	if err != nil {
		b.Fatal(err)
	}
	self := list[slices.IndexFunc(list, func(p Process) bool { return p.PID == os.Getpid() })]
	for b.Loop() {
		if _, err := r.Memory(self.Identity); err != nil {
			b.Fatal(err)
		}
	}
}
