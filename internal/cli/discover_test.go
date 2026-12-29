package cli

import (
	"runtime"
	"strings"
	"testing"

	"github.com/bernardofernandezz/mosaic/internal/agent"
)

func TestDiscoverNeedsNoDaemon(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	family := startAgents(t, "claude", "codex", "tool")

	var outer, inner *agent.Agent
	eventually(t, "discover finds the agent and the agent it started", func() bool {
		agents := read[[]agent.Agent](t, h, "discover")
		if outer = byPID(agents, family.Process.Pid); outer == nil {
			return false
		}
		inner = childOf(agents, outer.ID)
		return inner != nil && inner.Usage.Processes == 2 // it started its tool
	})
	if outer.Integration != "claude-code" || inner.Integration != "codex" {
		t.Errorf("integrations: %s started %s", outer.Integration, inner.Integration)
	}
	if outer.Usage.Processes != 1 {
		t.Errorf("the outer agent has %d processes. Those of the inner agent belong to the inner agent", outer.Usage.Processes)
	}
	if runtime.GOOS == "windows" {
		if outer.Project != nil {
			t.Errorf("project %q, but Windows does not tell", *outer.Project)
		}
	} else if outer.Project == nil || *outer.Project != family.project {
		t.Errorf("project %v, want %s", outer.Project, family.project)
	}
	if text := h.must(t, "discover"); !strings.Contains(text, outer.ID) || !strings.Contains(text, "└ codex") {
		t.Errorf("table:\n%s", text)
	}
}
