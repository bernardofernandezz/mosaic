// Package agent decides which processes belong to which coding agent, and what each agent uses.
//
// It performs no I/O of its own. It gets a process table and a Probe, so that PID reuse, orphans and
// nested agents can be tested on invented tables. ARCHITECTURE.md sections 3 to 5 state the rules.
package agent

import (
	"os"
	"slices"
	"strings"

	"github.com/bernardofernandezz/mosaic/internal/platform"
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
		DataDirs: dataDirs,
	}
}

// BuiltIn returns the agents that work without configuration. The variables are the ones each
// provider documents for moving its data.
func BuiltIn() []Integration {
	return []Integration{
		NewIntegration("claude-code", []string{"claude"}, []string{fromEnv("CLAUDE_CONFIG_DIR", "~/.claude")}),
		NewIntegration("codex", []string{"codex"}, []string{fromEnv("CODEX_HOME", "~/.codex")}),
		NewIntegration("opencode", []string{"opencode"}, []string{"~/.local/share/opencode"}),
	}
}

func fromEnv(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// IsInterpreter reports whether a program runs scripts, so that the script is the real name.
func IsInterpreter(name string) bool {
	return slices.Contains([]string{"node", "nodejs", "bun", "deno"}, name) || strings.HasPrefix(name, "python")
}

// WithoutExtension returns the name of a script as a person would say it.
func WithoutExtension(script string) string {
	for _, extension := range []string{".js", ".mjs", ".cjs", ".ts", ".py"} {
		if name, found := strings.CutSuffix(script, extension); found {
			return name
		}
	}
	return script
}

// matcher recognises agents by program name. See docs/adr/0009 for what does not work.
type matcher map[string]string // program name to integration name

func newMatcher(integrations []Integration) matcher {
	m := matcher{}
	for _, integration := range integrations {
		for _, program := range integration.Programs {
			m[program] = integration.Name
			m[strings.ToLower(program)] = integration.Name // how the platform reports names on Windows
		}
	}
	return m
}

// match returns the name of the integration, or "".
func (m matcher) match(p *platform.Process) string {
	switch {
	case p.GUI:
		return ""
	case m[p.Name] != "":
		return m[p.Name]
	case IsInterpreter(p.Name):
		return m[scriptName(p.Args)]
	default:
		return ""
	}
}

// scriptName finds the script in the arguments of an interpreter, or "" if there is none.
func scriptName(args []string) string {
	for i := 0; i < len(args); i++ {
		switch arg := args[i]; arg {
		case "-e", "-c", "-p", "--eval", "--print", "-":
			return "" // the program is in the argument itself or on stdin
		case "-m": // python -m aider.main
			if i+1 == len(args) {
				return ""
			}
			module, _, _ := strings.Cut(args[i+1], ".")
			return module
		case "-r", "--require", "--import", "--loader", "-W", "-X":
			i++ // the next argument is the value of this flag
		case "run": // bun run, deno run
		default:
			if strings.HasPrefix(arg, "-") {
				continue
			}
			return WithoutExtension(arg[strings.LastIndexAny(arg, `/\`)+1:])
		}
	}
	return ""
}
