package agent

import (
	"slices"
	"strings"

	"github.com/bernardofernandezz/mosaic/internal/platform"
)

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
