package cli

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// none stands for a value that was not measured.
const none = "-"

// clean makes text from processes safe to print. Names and paths can contain terminal commands,
// characters that reverse the direction of a line, and line breaks that would fake a row of a table.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return '\uFFFD'
	}, s)
}

// size prints bytes with three significant digits.
func size[T uint64 | int64](bytes T) string {
	value, unit := float64(bytes), "B"
	for _, next := range []string{"KiB", "MiB", "GiB", "TiB"} {
		if value < 999.5 {
			break
		}
		value, unit = value/1024, next
	}
	switch {
	case unit == "B" || value >= 99.95:
		return fmt.Sprintf("%.0f %s", value, unit)
	case value >= 9.995:
		return fmt.Sprintf("%.1f %s", value, unit)
	default:
		return fmt.Sprintf("%.2f %s", value, unit)
	}
}

func optionalSize(bytes *uint64) string {
	if bytes == nil {
		return none
	}
	return size(*bytes)
}

func percent(value *float64) string {
	if value == nil {
		return none
	}
	return fmt.Sprintf("%.0f%%", *value)
}

// span prints a duration with its two largest units.
func span(d time.Duration) string {
	d = max(0, d)
	days, hours, minutes := int(d.Hours())/24, int(d.Hours())%24, int(d.Minutes())%60
	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh", days, hours)
	case hours > 0:
		return fmt.Sprintf("%dh %dm", hours, minutes)
	case minutes > 0:
		return fmt.Sprintf("%dm", minutes)
	default:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
}

func moment(t time.Time) string { return t.Local().Format("2006-01-02 15:04:05") }

// path shortens the home directory and removes what a terminal could interpret.
func path(p string) string {
	if home, err := os.UserHomeDir(); err == nil {
		if rest, ok := strings.CutPrefix(p, home); ok && (rest == "" || os.IsPathSeparator(rest[0])) {
			p = "~" + rest
		}
	}
	return clean(p)
}

func optionalPath(p *string) string {
	if p == nil {
		return none
	}
	return path(*p)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// table prints rows with two spaces between columns. A header that starts with ">" marks a column
// of numbers, which is aligned to the right.
type table struct {
	header []string
	rows   [][]string
	// width cuts lines, if it is not zero.
	width int
}

func (t *table) add(cells ...string) { t.rows = append(t.rows, cells) }

func (t *table) print(out io.Writer) error {
	widths := make([]int, len(t.header))
	right := make([]bool, len(t.header))
	header := make([]string, len(t.header))
	for i, title := range t.header {
		header[i], right[i] = strings.CutPrefix(title, ">")
	}
	lines := append([][]string{header}, t.rows...)
	for _, line := range lines {
		for i, cell := range line {
			// ponytail: counts characters. Double-width scripts in a path shift the columns after it.
			widths[i] = max(widths[i], utf8.RuneCountInString(cell))
		}
	}
	for _, line := range lines {
		var b strings.Builder
		for i, cell := range line {
			padding := strings.Repeat(" ", widths[i]-utf8.RuneCountInString(cell))
			if right[i] {
				b.WriteString(padding + cell)
			} else {
				b.WriteString(cell + padding)
			}
			if i < len(line)-1 {
				b.WriteString("  ")
			}
		}
		if _, err := fmt.Fprintln(out, cut(strings.TrimRight(b.String(), " "), t.width)); err != nil {
			return err
		}
	}
	return nil
}

func cut(line string, width int) string {
	if width <= 0 || utf8.RuneCountInString(line) <= width {
		return line
	}
	return string([]rune(line)[:max(0, width-1)]) + "…"
}

// measureTitle is the heading for a memory column.
func measureTitle(measure string) string {
	switch measure {
	case "proportional":
		return "MEMORY PSS"
	case "private":
		return "MEMORY PRIVATE"
	default:
		return "MEMORY RESIDENT"
	}
}

// cpuIsPartial reports whether CPU numbers are lower bounds, because the system does not tell the
// time of children that have ended.
func cpuIsPartial() bool {
	return slices.ContainsFunc(platform.Capabilities(), func(c platform.Capability) bool {
		return c.Name == "cpu.usage" && c.Platform != platform.Supported
	})
}

func cpuTitle() string {
	if cpuIsPartial() {
		return "CPU AT LEAST"
	}
	return "CPU"
}

// mainMeasure returns the measure that this system offers, for the heading of an empty table too.
func mainMeasure(agents []agent.Agent) string {
	for _, a := range agents {
		if a.Usage != nil {
			measure, _ := a.Usage.Memory.Primary()
			return measure
		}
	}
	return "resident"
}

// agentTable lists agents, each one followed by the agents it started.
func agentTable(agents []agent.Agent, now time.Time, live bool) *table {
	t := &table{header: []string{"ID", "AGENT", "STATE", ">PID", ">PROCS", ">" + measureTitle(mainMeasure(agents))}}
	if live {
		t.header = append(t.header, ">"+cpuTitle())
	}
	t.header = append(t.header, ">AGE", "PROJECT")

	listed := map[string]bool{}
	for _, a := range agents {
		listed[a.ID] = true
	}
	var add func(parent string, depth int)
	add = func(parent string, depth int) {
		for _, a := range agents {
			above := ""
			if a.ParentID != nil && listed[*a.ParentID] {
				above = *a.ParentID
			}
			if above != parent {
				continue
			}
			name := clean(a.Integration)
			if depth > 0 {
				name = strings.Repeat("  ", depth-1) + "└ " + name
			}
			processes, memory, cpu := none, none, none
			if a.Usage != nil {
				_, bytes := a.Usage.Memory.Primary()
				processes, memory, cpu = fmt.Sprint(a.Usage.Processes), optionalSize(bytes), percent(a.Usage.CPUPercent)
			}
			row := []string{a.ID, name, state(a), fmt.Sprint(a.Process.PID), processes, memory}
			if live {
				row = append(row, cpu)
			}
			t.add(append(row, span(now.Sub(a.StartedAt)), optionalPath(a.Project))...)
			add(a.ID, depth+1)
		}
	}
	add("", 0)
	return t
}

// state is the phase in the words of a user. A run that exited and still has processes is what most
// people look for.
func state(a agent.Agent) string {
	if a.Phase == agent.PhaseExited && a.Usage != nil && a.Usage.Processes > 0 {
		return "leftover"
	}
	return string(a.Phase)
}

// pairs prints names and values below each other.
func pairs(out io.Writer, list [][2]string) error {
	width := 0
	for _, pair := range list {
		width = max(width, len(pair[0]))
	}
	for _, pair := range list {
		if _, err := fmt.Fprintf(out, "%-*s  %s\n", width, pair[0], pair[1]); err != nil {
			return err
		}
	}
	return nil
}

// hostLine describes the machine in one line.
func hostLine(h platform.Host) string {
	parts := []string{
		"cpu " + percent(h.CPUPercent),
		fmt.Sprintf("memory %s of %s", size(h.MemoryTotal-h.MemoryAvailable), size(h.MemoryTotal)),
	}
	if h.SwapTotal != nil && h.SwapUsed != nil {
		parts = append(parts, fmt.Sprintf("swap %s of %s", size(*h.SwapUsed), size(*h.SwapTotal)))
	}
	if h.CommitLimit != nil && h.CommitUsed != nil {
		parts = append(parts, fmt.Sprintf("commit %s of %s", size(*h.CommitUsed), size(*h.CommitLimit)))
	}
	if p := h.Pressure; p != nil {
		parts = append(parts, fmt.Sprintf("pressure cpu %.0f%% memory %.0f%% io %.0f%%", p.CPUSome, p.MemorySome, p.IOSome))
	}
	if h.MemoryLow != nil && *h.MemoryLow {
		parts = append(parts, "MEMORY IS LOW")
	}
	return strings.Join(parts, "   ")
}
