package agent

import (
	"encoding/json"
	"strings"
	"testing"
)

// Every provider lets people move its data. MOSAIC must measure the place that is really used.
func TestProviderDataCanBeMoved(t *testing.T) {
	moved := BuiltIn(func(name string) string {
		return map[string]string{"CLAUDE_CONFIG_DIR": "/a", "CODEX_HOME": "/b", "XDG_DATA_HOME": "/c"}[name]
	})
	for i, want := range []string{"/a", "/b", "/c/opencode"} {
		if got := moved[i].DataDirs[0]; got != want {
			t.Errorf("%s keeps its data in %q, want %q", moved[i].Name, got, want)
		}
	}
}

// docs/user/scripts.md promises that a list is never null.
func TestIntegrationWithoutDataHasAnEmptyList(t *testing.T) {
	text, err := json.Marshal(NewIntegration("example", []string{"example"}, nil))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(text), `"data_dirs":[]`) {
		t.Errorf("integration = %s", text)
	}
}
