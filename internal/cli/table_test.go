package cli

import (
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
)

func TestTable(t *testing.T) {
	list := &table{header: []string{"NAME", ">SIZE", "PATH"}, width: 20}
	list.add("a", "1", "/short")
	list.add("longer", "1000", "/much/too/long")
	var out strings.Builder
	if err := list.print(&out); err != nil {
		t.Fatal(err)
	}
	want := "NAME    SIZE  PATH\n" +
		"a          1  /short\n" +
		"longer  1000  /much…\n"
	if out.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}

// Windows hides the time of children that have ended, which can be most of the work of an agent. A
// number that leaves it out must say so.
func TestPartialCPUIsNamed(t *testing.T) {
	var usage strings.Builder
	if err := printUsage(&usage, agent.Usage{}); err != nil {
		t.Fatal(err)
	}
	for what, named := range map[string]bool{
		"list":    slices.Contains(agentTable(nil, time.Now(), true).header, ">CPU AT LEAST"),
		"history": slices.Contains(historyTable([]agent.Sample{{}}).header, ">CPU AT LEAST"),
		"inspect": strings.Contains(usage.String(), "too low"),
	} {
		if want := runtime.GOOS == "windows"; named != want {
			t.Errorf("%s: lower bound named = %v, want %v", what, named, want)
		}
	}
}
