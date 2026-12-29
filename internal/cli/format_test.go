package cli

import (
	"testing"
	"time"
)

func TestFormatSize(t *testing.T) {
	const ki, mi, gi, ti = 1 << 10, 1 << 20, 1 << 30, 1 << 40
	for bytes, want := range map[uint64]string{
		0: "0 B", 1: "1 B", 999: "999 B", 1000: "0.98 KiB", ki: "1.00 KiB", 1536: "1.50 KiB",
		10 * ki: "10.0 KiB", 100 * ki: "100 KiB", 999 * ki: "999 KiB", 1023 * ki: "1.00 MiB",
		10*mi - 1: "10.0 MiB", 412 * mi: "412 MiB", 3 * gi: "3.00 GiB", 5000 * ti: "5000 TiB",
	} {
		if got := formatSize(bytes); got != want {
			t.Errorf("formatSize(%d) = %q, want %q", bytes, got, want)
		}
	}
}

func TestFormatDuration(t *testing.T) {
	for d, want := range map[time.Duration]string{
		-time.Second: "0s", 59 * time.Second: "59s", time.Minute: "1m", 134 * time.Minute: "2h 14m", 49 * time.Hour: "2d 1h",
	} {
		if got := formatDuration(d); got != want {
			t.Errorf("formatDuration(%v) = %q, want %q", d, got, want)
		}
	}
}

// Names of processes and directories are chosen by others. They must not control the terminal.
func TestSanitize(t *testing.T) {
	for in, want := range map[string]string{
		"plain":                   "plain",
		"ação 模型":                 "ação 模型",
		"\x1b[31mred\x1b[0m":      "�[31mred�[0m",
		"\x1b]0;title\x07":        "�]0;title�",
		"back\rover\bwritten\x9b": "back�over�written�",
		"right\u202eot tfel":      "right�ot tfel",
		"/x\nffff  claude-code":   "/x�ffff  claude-code",
	} {
		if got := sanitize(in); got != want {
			t.Errorf("sanitize(%q) = %q, want %q", in, got, want)
		}
	}
}
