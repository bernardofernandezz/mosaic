package agent

import (
	"cmp"
	"strings"
)

// Level is how closely MOSAIC works with an agent.
type Level string

// LevelObservable means found and measured, never modified. It is the only level in this version.
const LevelObservable Level = "observable"

// Features declares what MOSAIC can do with one kind of agent. Code reads this declaration and
// never compares the name of an integration.
type Features struct {
	Discovery bool `json:"discovery"`
	Usage     bool `json:"usage"`
	// Storage means that the location of the provider's own data is known, so it can be measured.
	Storage bool `json:"storage"`
	// The rest needs the provider to cooperate, which no integration does in this version.
	Session    bool `json:"session"`
	Activity   bool `json:"activity"`
	Checkpoint bool `json:"checkpoint"`
	Resume     bool `json:"resume"`
}

// String lists what is available.
func (f Features) String() string {
	var names []string
	for _, feature := range []struct {
		name string
		has  bool
	}{
		{"discovery", f.Discovery}, {"usage", f.Usage}, {"storage", f.Storage}, {"session", f.Session},
		{"activity", f.Activity}, {"checkpoint", f.Checkpoint}, {"resume", f.Resume},
	} {
		if feature.has {
			names = append(names, feature.name)
		}
	}
	return strings.Join(names, ", ")
}

// Integration is what MOSAIC knows about one kind of agent. At the observable level it is only data.
type Integration struct {
	Name     string   `json:"name"`
	Level    Level    `json:"level"`
	Features Features `json:"features"`
	// Programs are names of programs or scripts, without a path and without ".exe".
	Programs []string `json:"programs"`
	// DataDirs belong to the provider. They are measured on request and never modified.
	DataDirs []string `json:"data_dirs"`
}

// NewIntegration describes an agent that is found by its program name.
func NewIntegration(name string, programs, dataDirs []string) Integration {
	return Integration{
		Name:     name,
		Level:    LevelObservable,
		Features: Features{Discovery: true, Usage: true, Storage: len(dataDirs) > 0},
		Programs: programs,
		DataDirs: append([]string{}, dataDirs...), // never nil, which would be null in JSON
	}
}

// BuiltIn returns the agents that work without configuration. The variables are the ones each
// provider documents for moving its data.
func BuiltIn(getenv func(string) string) []Integration {
	return []Integration{
		NewIntegration("claude-code", []string{"claude"}, []string{cmp.Or(getenv("CLAUDE_CONFIG_DIR"), "~/.claude")}),
		NewIntegration("codex", []string{"codex"}, []string{cmp.Or(getenv("CODEX_HOME"), "~/.codex")}),
		NewIntegration("opencode", []string{"opencode"}, []string{cmp.Or(getenv("XDG_DATA_HOME"), "~/.local/share") + "/opencode"}),
	}
}
