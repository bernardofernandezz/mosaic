package agent

import "testing"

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
