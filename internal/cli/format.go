package cli

import (
	"fmt"
	"os"
	"strings"
	"time"
	"unicode"
)

// notMeasured stands for a value that was not measured.
const notMeasured = "-"

// formatOptional formats a value that can be missing.
func formatOptional[T any](value *T, format func(T) string) string {
	if value == nil {
		return notMeasured
	}
	return format(*value)
}

// sanitize makes text from processes safe to print. Names and paths can contain terminal commands,
// characters that reverse the direction of a line, and line breaks that would fake a row of a table.
func sanitize(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return '\uFFFD'
	}, s)
}

// formatSize prints bytes with three significant digits.
func formatSize[T uint64 | int64](bytes T) string {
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

func formatPercent(value float64) string { return fmt.Sprintf("%.0f%%", value) }

// formatDuration prints a duration with its two largest units.
func formatDuration(d time.Duration) string {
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

// formatCPUTime prints seconds of CPU time as a duration such as "1m2.5s".
func formatCPUTime(seconds float64) string {
	return time.Duration(seconds * float64(time.Second)).Round(100 * time.Millisecond).String()
}

func formatTime(t time.Time) string { return t.Local().Format("2006-01-02 15:04:05") }

// formatPath shortens the home directory and removes what a terminal could interpret.
func formatPath(p string) string {
	if home, err := os.UserHomeDir(); err == nil {
		if rest, ok := strings.CutPrefix(p, home); ok && (rest == "" || os.IsPathSeparator(rest[0])) {
			p = "~" + rest
		}
	}
	return sanitize(p)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
