package agent

import "testing"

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
	m.registry = NewRegistry(builtIn, m, mosaicPID)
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
