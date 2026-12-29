package cli

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// table prints rows with two spaces between columns. A header that starts with ">" marks a column
// of numbers, which is aligned to the right.
type table struct {
	header []string
	rows   [][]string
	// empty is printed instead of a table that has no rows.
	empty string
	// width cuts lines, if it is not zero.
	width int
}

func (t *table) add(cells ...string) { t.rows = append(t.rows, cells) }

func (t *table) print(out io.Writer) error {
	if len(t.rows) == 0 && t.empty != "" {
		_, err := fmt.Fprintln(out, t.empty)
		return err
	}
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
		if _, err := fmt.Fprintln(out, truncate(strings.TrimRight(b.String(), " "), t.width)); err != nil {
			return err
		}
	}
	return nil
}

func truncate(line string, width int) string {
	if width <= 0 || utf8.RuneCountInString(line) <= width {
		return line
	}
	return string([]rune(line)[:max(0, width-1)]) + "…"
}

// tree visits every item after its parent, and passes how many parents are above it. Items keep their
// order. An item whose parent is not in the list is at the top.
func tree[T any, K comparable](items []T, id, parent func(T) K, visit func(item T, depth int)) {
	listed := map[K]bool{}
	for _, item := range items {
		listed[id(item)] = true
	}
	var top []T
	children := map[K][]T{}
	for _, item := range items {
		if above := parent(item); listed[above] && above != id(item) {
			children[above] = append(children[above], item)
		} else {
			top = append(top, item)
		}
	}
	var walk func(items []T, depth int)
	walk = func(items []T, depth int) {
		for _, item := range items {
			visit(item, depth)
			walk(children[id(item)], depth+1)
		}
	}
	walk(top, 0)
}

// indent shows a name below the name of its parent.
func indent(name string, depth int) string {
	if depth == 0 {
		return name
	}
	return strings.Repeat("  ", depth-1) + "└ " + name
}

// printFields prints names and values below each other.
func printFields(out io.Writer, list [][2]string) error {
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

func cpuTitle() string {
	if cpuIsPartial() {
		return "CPU AT LEAST"
	}
	return "CPU"
}

// cpuIsPartial reports whether CPU numbers are lower bounds, because the system does not tell the
// time of children that have ended.
func cpuIsPartial() bool {
	return slices.ContainsFunc(platform.Capabilities(), func(c platform.Capability) bool {
		return c.Name == "cpu.usage" && c.Platform != platform.Supported
	})
}
