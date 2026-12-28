package main

import (
	"strings"
	"testing"
	"time"
)

// A mode that does not exist must never fall back to another one, or a result would lie.
func TestOptions(t *testing.T) {
	good := options{modes: []string{"baseline"}, agents: 1, duration: time.Minute, runs: 1}
	for want, change := range map[string]func(*options){
		"needs MOSAIC v0.2.0":  func(o *options) { o.modes = []string{"baseline", "managed"} },
		`unknown mode "none"`:  func(o *options) { o.modes = []string{"none"} },
		"a run needs at least": func(o *options) { o.duration = period },
		"must be at least 1":   func(o *options) { o.runs = 0 },
	} {
		o := good
		change(&o)
		if err := lab(t.Context(), o, t.Output()); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%+v: error %v, want %q", o, err, want)
		}
	}
}

func TestReport(t *testing.T) {
	var out strings.Builder
	runs := [][]metric{{{"Memory", "MiB", 30}}, {{"Memory", "MiB", 10}}, {{"Memory", "MiB", 20}}}
	if err := report(&out, "baseline", runs); err != nil {
		t.Fatal(err)
	}
	if want := "| Memory (MiB) | 20 | 10 | 30 |\n"; !strings.HasSuffix(out.String(), want) {
		t.Errorf("got:\n%s\nwant the last line %q", out.String(), want)
	}
}
