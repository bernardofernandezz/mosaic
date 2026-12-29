package agent

import (
	"encoding/json"
	"strings"
	"testing"
)

// Both providers let people move their data. MOSAIC must measure the place that is really used.
func TestProviderDataCanBeMoved(t *testing.T) {
	moved := BuiltIn(func(name string) string {
		return map[string]string{"CLAUDE_CONFIG_DIR": "/a", "CODEX_HOME": "/b"}[name]
	})
	for i, want := range []string{"/a", "/b", builtIn[2].DataDirs[0]} {
		if got := moved[i].DataDirs[0]; got != want {
			t.Errorf("%s keeps its data in %q, want %q", moved[i].Name, got, want)
		}
	}
}

// docs/user/cli.md promises that a list is never null.
func TestIntegrationWithoutDataHasAnEmptyList(t *testing.T) {
	text, err := json.Marshal(NewIntegration("example", []string{"example"}, nil))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(text), `"data_dirs":[]`) {
		t.Errorf("integration = %s", text)
	}
}
