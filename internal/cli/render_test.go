package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

func TestSize(t *testing.T) {
	const ki, mi, gi, ti = 1 << 10, 1 << 20, 1 << 30, 1 << 40
	for bytes, want := range map[uint64]string{
		0: "0 B", 1: "1 B", 999: "999 B", 1000: "0.98 KiB", ki: "1.00 KiB", 1536: "1.50 KiB",
		10 * ki: "10.0 KiB", 100 * ki: "100 KiB", 999 * ki: "999 KiB", 1023 * ki: "1.00 MiB",
		10*mi - 1: "10.0 MiB", 412 * mi: "412 MiB", 3 * gi: "3.00 GiB", 5000 * ti: "5000 TiB",
	} {
		if got := size(bytes); got != want {
			t.Errorf("size(%d) = %q, want %q", bytes, got, want)
		}
	}
}

func TestSpan(t *testing.T) {
	for d, want := range map[time.Duration]string{
		-time.Second: "0s", 59 * time.Second: "59s", time.Minute: "1m", 134 * time.Minute: "2h 14m", 49 * time.Hour: "2d 1h",
	} {
		if got := span(d); got != want {
			t.Errorf("span(%v) = %q, want %q", d, got, want)
		}
	}
}

// Names of processes and directories are chosen by others. They must not control the terminal.
func TestClean(t *testing.T) {
	for in, want := range map[string]string{
		"plain":                   "plain",
		"ação 模型":                 "ação 模型",
		"\x1b[31mred\x1b[0m":      "�[31mred�[0m",
		"\x1b]0;title\x07":        "�]0;title�",
		"back\rover\bwritten\x9b": "back�over�written�",
		"right\u202eot tfel":      "right�ot tfel",
		"/x\nffff  claude-code":   "/x�ffff  claude-code",
	} {
		if got := clean(in); got != want {
			t.Errorf("clean(%q) = %q, want %q", in, got, want)
		}
	}
}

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

// The CPU of a period is the difference between two samples. The first one has nothing before it.
func TestHistoryTable(t *testing.T) {
	at := time.Now()
	rows := historyTable([]agent.Sample{
		{At: at, CPUSeconds: 1}, {At: at.Add(10 * time.Second), CPUSeconds: 6}, {At: at.Add(20 * time.Second), CPUSeconds: 6},
	}).rows
	for i, want := range []string{none, "50%", "0%"} {
		if got := rows[i][3]; got != want {
			t.Errorf("row %d: CPU %q, want %q", i, got, want)
		}
	}
}

func TestFrameFitsTheScreen(t *testing.T) {
	now := time.Now()
	view := monitorView{Host: platform.Host{CPUs: 1, MemoryTotal: 1 << 30, MemoryAvailable: 1 << 29}}
	for range 30 {
		view.Agents = append(view.Agents, agent.Agent{
			ID: "0123456789ab", Integration: "claude-code", Phase: agent.PhaseRunning, StartedAt: now,
			Project: new("/a/long/path/that/does/not/fit/into/the/width/of/this/screen"),
			Usage:   &agent.Usage{MeasuredAt: now, Processes: 1},
		})
	}
	for _, rows := range []int{3, 6, 24, 40} {
		var out strings.Builder
		if err := printFrame(&out, view, now, 80, rows); err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
		if len(lines) > max(rows-1, 5) { // a full last line would scroll the screen
			t.Errorf("%d lines on a screen with %d rows", len(lines), rows)
		}
		for _, line := range lines {
			if n := len([]rune(line)); n > 80 {
				t.Errorf("a line has %d columns: %s", n, line)
			}
		}
	}
}

// The data directory of an agent is often a link to another place. Links inside it are not followed.
func TestMeasureLinks(t *testing.T) {
	outside, data := t.TempDir(), t.TempDir()
	for name, bytes := range map[string]int{filepath.Join(outside, "big"): 5000, filepath.Join(data, "small"): 10} {
		if err := os.WriteFile(name, make([]byte, bytes), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(data, link); err != nil {
		t.Skipf("this user cannot create links: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(data, "elsewhere")); err != nil {
		t.Fatal(err)
	}
	if got := measure("x", link); got.SizeBytes == nil || *got.SizeBytes != 10 || *got.Files != 1 || got.Problem != "" {
		t.Errorf("measured %+v", got)
	}
}
