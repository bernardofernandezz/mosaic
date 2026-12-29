package agent

import (
	"strings"
	"testing"
)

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
