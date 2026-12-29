package cli

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/api"
)

func TestAgentFromStartToEnd(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	h.must(t, "daemon", "start")
	family := startAgents(t, "claude", "tool")

	var a *agent.Agent
	eventually(t, "the daemon finds the agent and its tool", func() bool {
		a = byPID(read[[]agent.Agent](t, h, "agents", "list"), family.Process.Pid)
		return a != nil && a.Usage.Processes == 2
	})
	if a.Phase != agent.PhaseRunning || a.Outcome != nil || a.ExitedAt != nil {
		t.Errorf("a running agent: %+v", a)
	}
	eventually(t, "two samples are recorded", func() bool {
		return len(read[[]agent.Sample](t, h, "agents", "history", a.ID)) >= 2
	})
	detail := read[api.AgentDetail](t, h, "agents", "inspect", a.ID[:8])
	if detail.ID != a.ID || len(detail.Processes) != 2 || detail.History == nil || detail.History.AverageBytes == 0 {
		t.Errorf("detail: %+v", detail)
	}
	if detail.Usage.Memory.Resident == nil || detail.Usage.CPUPercent == nil {
		t.Errorf("usage: %+v", detail.Usage)
	}
	if text := h.must(t, "agents", "inspect", a.ID); !strings.Contains(text, "└ tool") {
		t.Errorf("inspect:\n%s", text)
	}
	if text := h.must(t, "monitor"); !strings.Contains(text, a.ID) || strings.Contains(text, "\x1b") {
		t.Errorf("monitor without a terminal:\n%q", text)
	}

	family.kill(t)
	eventually(t, "the run ends and its tool is listed as a leftover", func() bool {
		a = byPID(read[[]agent.Agent](t, h, "agents", "list"), family.Process.Pid)
		return a != nil && a.Phase == agent.PhaseExited
	})
	if a.Usage.Processes != 1 || a.ExitedAt == nil || a.Outcome == nil {
		t.Errorf("a run with a leftover: %+v", a)
	}
	if text := h.must(t, "agents", "list"); !strings.Contains(text, "leftover") {
		t.Errorf("list:\n%s", text)
	}

	family.stdin.Close() // ends the tool
	eventually(t, "the leftover ends", func() bool {
		return byPID(read[[]agent.Agent](t, h, "agents", "list"), family.Process.Pid) == nil
	})
	if recorded := byPID(read[[]agent.Agent](t, h, "agents", "list", "--all"), family.Process.Pid); recorded == nil || recorded.Phase != agent.PhaseExited {
		t.Errorf("the run is not in the history: %+v", recorded)
	}
	var log string
	for _, e := range read[[]agent.Event](t, h, "events") {
		if e.AgentID != nil && *e.AgentID == a.ID {
			log = string(e.Kind) + " " + e.Message + "\n" + log
		}
	}
	want := fmt.Sprintf("agent.started found claude-code, process %d\n"+
		"agent.exited claude-code exited and left a process running (tool)\n"+
		"agent.leftovers_ended the last process that claude-code left has ended\n", family.Process.Pid)
	if log != want {
		t.Errorf("events:\n%s\nwant:\n%s", log, want)
	}
}

func TestAgentEndsWhileTheDaemonIsDown(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	family := startAgents(t, "codex")
	h.must(t, "daemon", "start")
	before := byPID(read[[]agent.Agent](t, h, "agents", "list"), family.Process.Pid)
	if before == nil {
		t.Fatal("the first scan did not find the agent")
	}
	h.must(t, "daemon", "stop")
	family.kill(t)
	h.must(t, "daemon", "start")

	after := byPID(read[[]agent.Agent](t, h, "agents", "list", "--all"), family.Process.Pid)
	if after == nil || after.ID != before.ID || after.Phase != agent.PhaseExited {
		t.Errorf("the run: %+v, before: %+v", after, before)
	}
	log := messages(read[[]agent.Event](t, h, "events"))
	if !strings.Contains(log, "codex exited while the daemon was not running") {
		t.Errorf("events:\n%s", log)
	}
	if n := strings.Count(log, fmt.Sprintf("found codex, process %d\n", family.Process.Pid)); n != 1 {
		t.Errorf("the agent was found %d times:\n%s", n, log)
	}
}
