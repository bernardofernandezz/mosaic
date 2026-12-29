package agent

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/platform"
)

const mib = 1 << 20

// machine is an invented computer. Every process uses 10 MiB PSS and 30 MiB RSS.
type machine struct {
	*testing.T
	registry  *Registry
	now       time.Time
	ticks     uint64
	processes map[int]*platform.Process
	broken    map[int]error
	charged   map[string]uint64
	boot      string
}

const mosaicPID = 999

var builtIn = BuiltIn(func(string) string { return "" })

func newMachine(t *testing.T) *machine {
	t.Helper()
	m := &machine{
		T: t, now: time.Unix(1_800_000_000, 0), ticks: 1000, boot: "boot-1",
		processes: map[int]*platform.Process{}, broken: map[int]error{}, charged: map[string]uint64{},
	}
	m.registry = NewRegistry(builtIn, m, mosaicPID)
	return m
}

func (m *machine) BootID() string { return m.boot }

func (m *machine) Memory(id platform.Identity) (platform.Memory, error) {
	return platform.Memory{Resident: new(uint64(30 * mib)), Proportional: new(uint64(10 * mib))}, m.broken[id.PID]
}

func (m *machine) Describe(id platform.Identity) (platform.Details, error) {
	return platform.Details{Executable: "/bin/" + m.processes[id.PID].Name, Directory: "/work"}, nil
}

func (m *machine) GroupMemory(group string) *uint64 {
	if v, ok := m.charged[group]; ok {
		return &v
	}
	return nil
}

// start creates a process from a command line such as "node /usr/bin/codex.js".
func (m *machine) start(pid, parent int, command string) *platform.Process {
	m.ticks++
	words := strings.Fields(command)
	p := &platform.Process{
		Identity: platform.Identity{PID: pid, Start: m.ticks}, Parent: parent,
		Name: words[0], Args: words[1:], StartedAt: m.now.Add(time.Duration(m.ticks) * time.Microsecond),
	}
	m.processes[pid] = p
	return p
}

// end removes processes. Their children go to process 1, as on a real system.
func (m *machine) end(pids ...int) {
	for _, pid := range pids {
		delete(m.processes, pid)
		for _, p := range m.processes {
			if p.Parent == pid {
				p.Parent = 1
			}
		}
	}
}

func (m *machine) scan() Changes {
	m.now = m.now.Add(5 * time.Second)
	list := make([]platform.Process, 0, len(m.processes))
	for _, p := range m.processes {
		list = append(list, *p)
	}
	return m.registry.Update(m.now, list)
}

// want compares the agents with lines such as "claude-code running 100 101", in order of age.
func (m *machine) want(lines ...string) []Agent {
	m.Helper()
	agents := m.registry.Agents()
	got := make([]string, 0, len(agents))
	for _, a := range agents {
		words := []string{a.Integration, string(a.Phase)}
		for _, member := range m.registry.Members(a.ID) {
			words = append(words, strconv.Itoa(member.PID))
		}
		got = append(got, strings.Join(words, " "))
	}
	if !slices.Equal(got, lines) {
		m.Fatalf("agents:\n  %s\nwant:\n  %s", strings.Join(got, "\n  "), strings.Join(lines, "\n  "))
	}
	return agents
}
