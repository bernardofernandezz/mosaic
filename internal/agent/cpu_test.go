package agent

import (
	"math"
	"testing"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// percent scans and returns the CPU of the oldest agent.
func (m *machine) percent() float64 {
	m.Helper()
	m.scan()
	p := m.registry.Agents()[0].Usage.CPUPercent
	if p == nil {
		m.Fatal("CPU was not measured")
	}
	return math.Round(*p)
}

func TestCPU(t *testing.T) {
	const second = time.Second
	setup := func(t *testing.T) (*machine, *platform.Process, *platform.Process) {
		t.Helper()
		m := newMachine(t)
		a := m.start(100, 1, "claude")
		child := m.start(101, 100, "make")
		a.CPU, child.CPU = 60*second, 10*second
		m.scan()
		if u := m.registry.Agents()[0].Usage; u.CPUPercent != nil || u.CPUSeconds != 70 {
			t.Fatalf("first scan: %+v, want no rate and 70 s in total", u)
		}
		return m, a, child
	}
	t.Run("running processes", func(t *testing.T) {
		m, a, child := setup(t)
		a.CPU += second
		child.CPU += 4 * second
		if p := m.percent(); p != 100 {
			t.Errorf("5 s of CPU in 5 s is 100%%, got %v%%", p)
		}
	})
	t.Run("children nobody saw", func(t *testing.T) {
		m, _, child := setup(t)
		child.ReapedCPU += 10 * second // compilers that started and ended between two scans
		if p := m.percent(); p != 200 {
			t.Errorf("got %v%%, want 200%%", p)
		}
	})
	t.Run("a known child ends", func(t *testing.T) {
		m, a, _ := setup(t)
		m.end(101)
		a.ReapedCPU += 11 * second // the 10 s already counted, and 1 s since
		if p := m.percent(); p != 20 {
			t.Errorf("got %v%%, want 20%%", p)
		}
	})
	t.Run("a child ends and is not collected", func(t *testing.T) {
		m, a, _ := setup(t)
		m.end(101)
		a.CPU += second
		if p := m.percent(); p != 20 {
			t.Errorf("got %v%%, want 20%%", p)
		}
	})
	t.Run("a whole branch ends", func(t *testing.T) {
		m, a, child := setup(t)
		m.start(102, 101, "cc").CPU = 0
		m.scan()
		m.processes[102].CPU = 5 * second
		m.scan()
		m.end(102, 101)
		child.CPU += second
		a.ReapedCPU += 10*second + 5*second + second
		if p := m.percent(); p != 20 {
			t.Errorf("got %v%%, want 20%%", p)
		}
	})
	t.Run("a nested agent ends", func(t *testing.T) {
		m, a, _ := setup(t)
		nested := m.start(200, 100, "codex")
		m.scan()
		nested.CPU = 3600 * second
		m.scan()
		m.end(200)
		a.ReapedCPU += 3600 * second
		if p := m.percent(); p != 0 {
			t.Errorf("the parent agent got %v%% for work of the nested one", p)
		}
	})
	t.Run("a new process", func(t *testing.T) {
		m, _, _ := setup(t)
		m.start(102, 100, "cc").CPU = 5 * second
		if p := m.percent(); p != 100 {
			t.Errorf("got %v%%, want 100%%", p)
		}
	})
	t.Run("an old process that was not visible before", func(t *testing.T) {
		m, _, _ := setup(t)
		p := m.start(102, 100, "old")
		p.StartedAt, p.CPU = m.now.Add(-time.Hour), 1000*second
		if p := m.percent(); p != 0 {
			t.Errorf("got %v%% from a total that is an hour old", p)
		}
	})
}

// A process can end after the table was read and before its memory is. Its time still counts.
func TestCPUOfAProcessThatEndsDuringTheScan(t *testing.T) {
	m := newMachine(t)
	root := m.start(100, 1, "claude")
	m.scan()
	m.start(101, 100, "go").CPU = 4 * time.Second
	m.broken[101] = platform.ErrGone
	m.scan()
	m.end(101)
	root.ReapedCPU = 5 * time.Second // it used one more second until its end
	m.scan()
	if got := m.registry.Agents()[0].Usage.CPUSeconds; got != 5 {
		t.Errorf("the agent used %v seconds, want 5", got)
	}
}

// The rate is unknown after the clock was set back, but the time was used all the same.
func TestCPUWhenTheClockIsSetBack(t *testing.T) {
	m := newMachine(t)
	root := m.start(100, 1, "claude")
	m.scan()
	root.CPU = 3 * time.Second
	m.now = m.now.Add(-time.Hour)
	m.scan()
	if u := m.registry.Agents()[0].Usage; u.CPUSeconds != 3 || u.CPUPercent != nil {
		t.Errorf("%v seconds, rate %v, want 3 seconds and no rate", u.CPUSeconds, u.CPUPercent)
	}
}
