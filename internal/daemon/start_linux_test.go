package daemon

import (
	"slices"
	"testing"

	"github.com/bernardofernandezz/mosaic/internal/config"
)

// systemd gives a service none of the variables of the shell. The daemon has to know where files
// are, those of the providers included, and nothing else.
func TestEnvironmentOfTheService(t *testing.T) {
	t.Setenv("MOSAIC_HOME", "relative")
	t.Setenv("CLAUDE_CONFIG_DIR", "/moved/claude")
	t.Setenv("CODEX_HOME", "/moved/codex")
	t.Setenv("XDG_DATA_HOME", "/moved/data")
	t.Setenv("ANTHROPIC_API_KEY", "secret")
	got := environment(config.Paths{State: "/state"})
	for _, want := range []string{
		"MOSAIC_HOME=/state", "CLAUDE_CONFIG_DIR=/moved/claude", "CODEX_HOME=/moved/codex", "XDG_DATA_HOME=/moved/data",
	} {
		if !slices.Contains(got, want) {
			t.Errorf("%s is missing in %q", want, got)
		}
	}
	if slices.Contains(got, "ANTHROPIC_API_KEY=secret") {
		t.Error("the service gets a variable that it does not need")
	}
}
