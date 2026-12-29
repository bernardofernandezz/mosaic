package cli

import (
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/bernardofernandezz/mosaic/internal/agent"
)

func TestWrongUsage(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	h.must(t, "daemon", "start")
	for _, c := range []struct {
		args string
		code int
		want string
	}{
		{"nonsense", exitUsage, `unknown command "nonsense"`},
		{"agents nonsense", exitUsage, `unknown command "nonsense" for "mosaic agents"`},
		{"agents list --nonsense", exitUsage, "unknown flag: --nonsense"},
		{"agents inspect", exitUsage, "the agent ID is missing\nSee: mosaic agents inspect --help"},
		{"agents inspect 1234 5678", exitUsage, `unexpected argument "5678"`},
		{"agents inspect ../../etc", exitUsage, "is not an agent ID"},
		{"agents inspect 000", exitUsage, "is not an agent ID"},
		{"agents inspect 000000000000", exitFailed, "no agent matches \"000000000000\"\nSee every recorded agent with: mosaic agents list --all"},
		{"agents history 000000000000", exitFailed, "no agent matches"},
		{"agents history 0000 --since -1h", exitUsage, "--since must be a positive duration"},
		{"events --limit 0", exitUsage, "limit must be between 1 and 1000"},
		{"discover extra", exitUsage, `unexpected argument "extra"`},
	} {
		r := h.run(t, strings.Fields(c.args)...)
		if r.code != c.code || r.stdout != "" || !strings.HasPrefix(r.stderr, "mosaic: ") || !strings.Contains(r.stderr, c.want) {
			t.Errorf("mosaic %s: %+v\nwant exit code %d and %q", c.args, r, c.code, c.want)
		}
	}
}

func TestBrokenConfiguration(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	h.configure(t, "[sampling]\nintervall = \"5s\"\n")
	for _, args := range [][]string{{"daemon", "start"}, {"daemon", "run"}, {"discover"}, {"storage", "status"}} {
		if r := h.run(t, args...); r.code != exitFailed || !strings.Contains(r.stderr, `unknown key "sampling.intervall"`) {
			t.Errorf("mosaic %v: %+v", args, r)
		}
	}
	if r := h.run(t, "doctor"); r.code != exitFailed || !strings.Contains(r.stdout, `unknown key "sampling.intervall"`) || r.stderr != "" {
		t.Errorf("doctor: exit code %d\n%s%s", r.code, r.stdout, r.stderr)
	}
}

// DESIGN.md promises these things about every command that prints JSON.
func TestJSONContract(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	family := startAgents(t, "claude")
	h.must(t, "daemon", "start")
	a := byPID(read[[]agent.Agent](t, h, "agents", "list"), family.Process.Pid)
	if a == nil {
		t.Fatal("the first scan did not find the agent")
	}
	key := regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	var check func(command, name string, value any)
	check = func(command, name string, value any) {
		switch value := value.(type) {
		case map[string]any:
			for _, k := range slices.Sorted(maps.Keys(value)) {
				if !key.MatchString(k) {
					t.Errorf("%s: the key %q is not snake_case", command, k)
				}
				check(command, k, value[k])
			}
		case []any:
			for _, v := range value {
				check(command, name, v)
			}
		case string:
			if name == "at" || strings.HasSuffix(name, "_at") {
				if _, err := time.Parse(time.RFC3339, value); err != nil || !strings.HasSuffix(value, "Z") {
					t.Errorf("%s: %s is %q, not a time in UTC", command, name, value)
				}
			}
		}
	}
	for _, command := range []string{
		"discover", "doctor", "version", "monitor", "events", "storage status",
		"daemon start", "daemon status", "agents list", "agents list --all",
		"agents inspect " + a.ID, "agents history " + a.ID, "daemon stop",
	} {
		check(command, "", read[any](t, h, strings.Fields(command)...))
	}
}

// A command without an entry in DESIGN.md has no contract.
func TestEveryCommandIsDocumented(t *testing.T) {
	design, err := os.ReadFile("../../DESIGN.md")
	if err != nil {
		t.Fatal(err)
	}
	var visit func(*cobra.Command)
	visit = func(parent *cobra.Command) {
		for _, command := range parent.Commands() {
			if command.HasSubCommands() {
				visit(command)
			} else if !strings.Contains(string(design), "| `"+command.CommandPath()) {
				t.Errorf("DESIGN.md does not list %q", command.CommandPath())
			}
		}
	}
	visit((&app{}).root())
}

// Lists are never null, so a script can always loop over them.
func TestEmptyLists(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	h.must(t, "daemon", "start")
	status := h.must(t, "daemon", "status", "--json")
	if !strings.Contains(status, `"warnings": []`) {
		t.Errorf("status: %s", status)
	}
}
