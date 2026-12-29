package agent

import (
	"errors"
	"testing"

	"github.com/bernardofernandezz/mosaic/internal/platform"
)

func TestZombieIsNotRunning(t *testing.T) {
	m := newMachine(t)
	m.start(100, 1, "claude")
	child := m.start(101, 100, "git")
	m.scan()
	child.Zombie = true
	m.scan()
	if u := m.want("claude-code running 100 101")[0].Usage; u.Processes != 1 || u.Zombies != 1 || *u.Memory.Proportional != 10*mib {
		t.Errorf("usage = %+v", u)
	}
	m.processes[100].Zombie = true
	m.end(101)
	m.scan()
	if a := m.want("claude-code exited 100")[0]; a.Usage.Processes != 0 || a.Usage.Zombies != 1 {
		t.Errorf("usage = %+v", a.Usage)
	}
}

func TestUnreadableMemoryIsReported(t *testing.T) {
	m := newMachine(t)
	m.start(100, 1, "claude")
	m.start(101, 100, "ssh-agent")
	m.start(102, 100, "short")
	m.broken[101] = errors.New("permission denied")
	m.broken[102] = platform.ErrGone
	m.scan()
	if u := m.want("claude-code running 100 101")[0].Usage; u.Unmeasured != 1 || u.Processes != 2 {
		t.Errorf("usage = %+v", u)
	}
}

func TestAgentIDNamesOneRun(t *testing.T) {
	m := newMachine(t)
	m.start(100, 1, "claude")
	m.scan()
	first := m.registry.Agents()[0].ID
	if len(first) != 12 {
		t.Errorf("ID = %q", first)
	}
	m.registry = NewRegistry(builtIn, m, mosaicPID) // the daemon restarts
	m.scan()
	if again := m.registry.Agents()[0].ID; again != first {
		t.Errorf("ID changed from %s to %s with a restart of the daemon", first, again)
	}
	m.boot = "boot-2" // the machine restarts, and by chance PID and start time are equal
	m.registry = NewRegistry(builtIn, m, mosaicPID)
	m.scan()
	if other := m.registry.Agents()[0].ID; other == first {
		t.Error("two runs in different boots have the same ID")
	}
}

// The daemon runs for weeks, so what ended must not stay in memory.
func TestNothingIsKeptForever(t *testing.T) {
	m := newMachine(t)
	m.start(1, 0, "init")
	for i := range 20 {
		agent, shell, server := 100+3*i, 101+3*i, 102+3*i
		m.start(agent, 1, "claude")
		m.start(shell, agent, "bash")
		m.start(server, shell, "node server.js")
		m.scan()
		m.end(agent) // the other two are leftovers now
		m.scan()
		m.end(shell, server)
		m.scan()
	}
	if r := m.registry; len(r.agents)+len(r.owners) != 0 || len(r.cpu.before) != 1 {
		t.Errorf("only init is left, but the registry keeps %d agents, %d owners and %d CPU records",
			len(r.agents), len(r.owners), len(r.cpu.before))
	}
}
