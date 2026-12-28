package agent

import (
	"errors"
	"math"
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

func newMachine(t *testing.T) *machine {
	m := &machine{
		T: t, now: time.Unix(1_800_000_000, 0), ticks: 1000, boot: "boot-1",
		processes: map[int]*platform.Process{}, broken: map[int]error{}, charged: map[string]uint64{},
	}
	m.registry = NewRegistry(BuiltIn(), m, mosaicPID)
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

func TestOnlyProgramNamesMakeAnAgent(t *testing.T) {
	m := newMachine(t)
	m.start(1, 0, "systemd")
	m.start(10, 1, "sh -c claude")            // mentions an agent
	m.start(11, 1, "tail -f /tmp/claude.log") // so does this
	m.start(12, 1, "node /srv/app/server.js") // an interpreter without an agent
	m.start(13, 1, "claude").GUI = true       // the desktop app on Windows
	m.start(14, 1, "node -e claude")          // code, not a script
	m.start(20, 1, "node --no-warnings /usr/bin/codex.js exec")
	m.start(21, 1, "opencode serve")
	m.scan()
	m.want("codex running 20", "opencode running 21")
}

func TestAgentFromTheConfiguration(t *testing.T) {
	m := newMachine(t)
	m.registry = NewRegistry([]Integration{NewIntegration("mine", []string{"MyAgent"}, nil)}, m, mosaicPID)
	m.start(10, 1, "MyAgent")
	m.start(11, 1, "myagent") // Windows reports names in lower case
	m.start(12, 1, "python3 /opt/MyAgent.py")
	m.scan()
	m.want("mine running 10", "mine running 11", "mine running 12")
}

func TestAnAgentOwnsWhatItStarts(t *testing.T) {
	m := newMachine(t)
	m.start(1, 0, "systemd")
	m.start(10, 1, "zsh")
	m.start(100, 10, "claude")
	m.start(101, 100, "zsh -c make")
	m.start(102, 101, "make")
	m.start(103, 100, "rg pattern") // Claude Code runs this from its own executable
	m.start(11, 10, "vim")
	changes := m.scan()
	a := m.want("claude-code running 100 101 102 103")[0]
	if len(changes.Started) != 1 || changes.Started[0].ID != a.ID {
		t.Errorf("started = %+v", changes.Started)
	}
	if a.ParentID != nil || a.Outcome != nil || *a.Project != "/work" || *a.Executable != "/bin/claude" {
		t.Errorf("agent = %+v", a)
	}
	if *a.Usage.Memory.Proportional != 40*mib || *a.Usage.Memory.Resident != 120*mib || a.Usage.Processes != 4 {
		t.Errorf("usage = %+v", a.Usage)
	}
	if a.Usage.Memory.Commit != nil || a.Usage.Memory.Cgroup != nil {
		t.Error("a measure that was not taken must be nil, not zero")
	}
	if changes := m.scan(); len(changes.Started)+len(changes.Exited) != 0 {
		t.Errorf("nothing happened, but the scan reports %+v", changes)
	}
}

func TestLauncherAndProgramAreOneAgent(t *testing.T) {
	m := newMachine(t)
	m.start(100, 1, "node /usr/bin/codex.js")
	m.start(101, 100, "codex")
	m.start(102, 101, "codex worker")
	m.start(103, 101, "cargo test")
	m.scan()
	m.want("codex running 100 101 102 103")

	// If only the launcher ends, the program is still a running agent and keeps what it started.
	m.end(100)
	changes := m.scan()
	m.want("codex running 101 102 103")
	if len(changes.Started) != 1 || len(changes.Exited) != 1 {
		t.Errorf("changes = %+v", changes)
	}
}

// An agent that runs another one of its own kind does so through a shell.
func TestNestedAgentOfTheSameKind(t *testing.T) {
	m := newMachine(t)
	m.start(100, 1, "claude")
	m.start(101, 100, "zsh -c claude")
	m.start(102, 101, "claude -p")
	m.start(103, 102, "make")
	m.scan()
	agents := m.want("claude-code running 100 101", "claude-code running 102 103")
	if agents[1].ParentID == nil || *agents[1].ParentID != agents[0].ID {
		t.Errorf("parent = %v, want %s", agents[1].ParentID, agents[0].ID)
	}
}

func TestNestedAgentIsSeparate(t *testing.T) {
	m := newMachine(t)
	m.start(100, 1, "claude")
	m.start(101, 100, "sh -c codex")
	m.start(102, 101, "codex")
	m.start(103, 102, "cargo test")
	m.scan()
	agents := m.want("claude-code running 100 101", "codex running 102 103")
	if agents[1].ParentID == nil || *agents[1].ParentID != agents[0].ID {
		t.Errorf("parent = %v, want %s", agents[1].ParentID, agents[0].ID)
	}
	if sum := *agents[0].Usage.Memory.Proportional + *agents[1].Usage.Memory.Proportional; sum != 40*mib {
		t.Errorf("both agents together use %d, so a process was counted twice or not at all", sum)
	}
}

func TestLeftoversStayWithTheirAgent(t *testing.T) {
	m := newMachine(t)
	m.start(1, 0, "systemd")
	m.start(100, 1, "claude")
	m.start(101, 100, "sh")
	m.start(102, 101, "mcp-server")
	m.scan()

	m.end(101) // the process in between dies, and the server becomes an orphan
	m.scan()
	m.want("claude-code running 100 102")

	seen := m.now
	m.end(100)
	changes := m.scan()
	a := m.want("claude-code exited 102")[0]
	if len(changes.Exited) != 1 || *a.Outcome != OutcomeUnknown || !a.ExitedAt.Equal(m.now) || !a.LastSeenAt.Equal(seen) {
		t.Errorf("exit = %+v", a)
	}

	m.start(103, 102, "mcp-worker") // a leftover can still start processes
	m.scan()
	m.want("claude-code exited 102 103")

	m.end(102, 103)
	if changes := m.scan(); len(changes.Cleared) != 1 || len(changes.Exited) != 0 {
		t.Errorf("changes = %+v", changes)
	}
	m.want()
}

func TestReusedPIDIsANewProcess(t *testing.T) {
	m := newMachine(t)
	m.start(100, 1, "claude")
	m.start(101, 100, "helper")
	m.scan()
	first := m.want("claude-code running 100 101")[0]

	// Windows keeps reporting the PID of a dead parent, and that PID now belongs to another agent.
	delete(m.processes, 100)
	m.start(100, 1, "claude")
	changes := m.scan()
	agents := m.want("claude-code exited 101", "claude-code running 100")
	if agents[1].ID == first.ID || len(changes.Exited) != 1 || len(changes.Started) != 1 {
		t.Errorf("the second process was taken for the first: %+v", changes)
	}

	// The same without any memory of the first agent.
	m.registry = NewRegistry(BuiltIn(), m, mosaicPID)
	m.scan()
	m.want("claude-code running 100")
}

func TestShellThatTurnsIntoAnAgent(t *testing.T) {
	m := newMachine(t)
	p := m.start(100, 1, "sh")
	m.scan()
	m.want()
	p.Name = "claude" // exec keeps PID and start time
	m.scan()
	m.want("claude-code running 100")
	p.Name = "node" // and a program can change its title later
	m.scan()
	m.want("claude-code running 100")
}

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

func TestMosaicIsNotPartOfAnAgent(t *testing.T) {
	m := newMachine(t)
	m.start(100, 1, "claude")
	m.start(mosaicPID, 100, "mosaic daemon run")
	m.start(101, mosaicPID, "helper")
	m.scan()
	m.want("claude-code running 100")
}

func TestGroupIsOwnedOnlyByItsFirstProcess(t *testing.T) {
	const scope, terminal, closed = "/user/agent.scope", "/user/terminal.scope", "/user/closed.scope"
	m := newMachine(t)
	m.charged[scope], m.charged[terminal], m.charged[closed] = 371*mib, 900*mib, 900*mib
	m.start(1, 0, "systemd").Group = "/init.scope"

	// A supervisor gave this agent a group. The orphan in it can only come from the agent.
	m.start(100, 1, "claude").Group = scope
	m.start(101, 1, "orphan").Group = scope + "/child"
	// These agents run in a terminal, together with other programs.
	m.start(200, 1, "zsh").Group = terminal
	m.start(201, 200, "codex").Group = terminal
	m.start(202, 1, "stranger").Group = terminal
	m.start(300, 1, "opencode").Group = "/"
	// The shell of this terminal is gone. What it started earlier is still there.
	m.start(400, 1, "backup").Group = closed
	m.start(401, 1, "claude").Group = closed
	m.scan()
	agents := m.want("claude-code running 100 101", "codex running 201", "opencode running 300", "claude-code running 401")
	if got := agents[0].Usage.Memory.Cgroup; got == nil || *got != 371*mib {
		t.Errorf("own group = %v", got)
	}
	for _, a := range agents[1:] {
		if a.Usage.Memory.Cgroup != nil {
			t.Errorf("process %d does not own its group, but the group was attributed to it", a.Process.PID)
		}
	}

	// A second agent in the group makes it shared.
	m.start(102, 101, "codex").Group = scope
	m.scan()
	if m.registry.Agents()[0].Usage.Memory.Cgroup != nil {
		t.Error("a group with two agents must not be attributed to one of them")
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
	m.registry = NewRegistry(BuiltIn(), m, mosaicPID) // the daemon restarts
	m.scan()
	if again := m.registry.Agents()[0].ID; again != first {
		t.Errorf("ID changed from %s to %s with a restart of the daemon", first, again)
	}
	m.boot = "boot-2" // the machine restarts, and by chance PID and start time are equal
	m.registry = NewRegistry(BuiltIn(), m, mosaicPID)
	m.scan()
	if other := m.registry.Agents()[0].ID; other == first {
		t.Error("two runs in different boots have the same ID")
	}
}

func TestInvalidTransitionsAreRejected(t *testing.T) {
	a := Agent{ID: "a"}
	if a.Exit(time.Now()) == nil {
		t.Error("an agent that never ran exited")
	}
	if err := a.enter(PhaseRunning); err != nil {
		t.Fatal(err)
	}
	if err := a.Exit(time.Now()); err != nil {
		t.Fatal(err)
	}
	before := a
	for _, next := range []Phase{PhaseRunning, PhaseExited, "suspended", ""} {
		if a.enter(next) == nil {
			t.Errorf("exited changed to %q", next)
		}
	}
	if a.Exit(time.Now().Add(time.Hour)) == nil || a.ExitedAt != before.ExitedAt {
		t.Error("the time of an exit was overwritten")
	}
}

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

func TestScriptName(t *testing.T) {
	for line, want := range map[string]string{
		"/usr/bin/codex":                          "codex",
		`C:\npm\node_modules\codex\bin\codex.js`:  "codex",
		"--max-old-space-size=4096 -r x ./gemini": "gemini",
		"-m aider.main --model x":                 "aider",
		"-m":                                      "",
		"run agent.ts":                            "agent",
		"-c claude":                               "",
		"-":                                       "",
		"":                                        "",
	} {
		if got := scriptName(strings.Fields(line)); got != want {
			t.Errorf("%q: %q, want %q", line, got, want)
		}
	}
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
