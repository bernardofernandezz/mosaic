package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func load(t *testing.T, content string) (Config, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return Load(path)
}

func TestDefaultsAndDocumentedExample(t *testing.T) {
	missing, err := Load(filepath.Join(t.TempDir(), "none.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if missing.Interval != 5*time.Second || missing.RecordEvery != 30*time.Second ||
		missing.Retention != 7*24*time.Hour || missing.MaxSize != 256<<20 || len(missing.Integrations) != 3 {
		t.Errorf("defaults = %+v", missing)
	}

	// The example in DESIGN.md must be valid and must show the real defaults.
	design, err := os.ReadFile(filepath.Join("..", "..", "DESIGN.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, example, _ := strings.Cut(string(design), "```toml\n")
	example, _, _ = strings.Cut(example, "```")
	documented, err := load(t, example)
	if err != nil {
		t.Fatalf("the example in DESIGN.md is not valid: %v", err)
	}
	if documented.Interval != missing.Interval || documented.RecordEvery != missing.RecordEvery ||
		documented.Retention != missing.Retention || documented.MaxSize != missing.MaxSize ||
		documented.LogLevel != missing.LogLevel || documented.LogLevel != slog.LevelInfo {
		t.Errorf("DESIGN.md documents %+v, but the defaults are %+v", documented, missing)
	}
	if len(documented.Integrations) != 4 || documented.Integrations[3].Name != "aider" || !documented.Integrations[3].Features.Storage {
		t.Errorf("integrations = %+v", documented.Integrations)
	}
}

func TestMistakesAreNamed(t *testing.T) {
	const custom = "[[agents]]\nname = \"x\"\nprograms = "
	for content, want := range map[string]string{
		"[sampling]\nintervall = \"5s\"":                       `unknown key "sampling.intervall"`,
		"[sampling]\ninterval = \"5 seconds\"":                 `"5 seconds" is not a duration`,
		"[sampling]\ninterval = \"10ms\"":                      "sampling.interval must be between 1s and 5m",
		"[sampling]\ninterval = \"1m\"\nrecord_every = \"5s\"": "sampling.record_every must be between",
		"[storage]\nretention_days = 0":                        "storage.retention_days",
		"[storage]\nmax_size_mib = 1":                          "storage.max_size_mib",
		"log_level = \"loud\"":                                 "loud",
		"log_level = ":                                         "config.toml",
		"[[agents]]\nname = \"My Agent\"\nprograms = [\"a\"]":  "agents[0].name",
		"[[agents]]\nname = \"codex\"\nprograms = [\"a\"]":     `"codex" exists already`,
		"[[agents]]\nname = \"x\"":                             "at least one entry",
		custom + "[\"claude\"]":                                "already belongs to claude-code",
		custom + "[\"Claude\"]":                                "already belongs to claude-code",
		custom + "[\"agent.py\"]":                              "without an extension",
		custom + "[\"node\"]":                                  "runs scripts of all kinds",
		custom + "[\"/usr/bin/x\"]":                            "without a path",
		custom + "[\"x.exe\"]":                                 "without an extension",
		custom + "[\"\"]":                                      "without a path",
	} {
		_, err := load(t, content)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want an error with %q", content, err, want)
		}
	}
	if _, err := Load(t.TempDir()); err == nil {
		t.Error("a directory was accepted as a configuration file")
	}
}

func TestLocate(t *testing.T) {
	home := t.TempDir()
	t.Setenv("MOSAIC_HOME", home)
	paths, err := Locate()
	if err != nil || paths.State != home || paths.File != filepath.Join(home, "config.toml") {
		t.Errorf("paths = %+v, %v", paths, err)
	}
	t.Setenv("MOSAIC_HOME", "")
	paths, err = Locate()
	if err != nil || filepath.Base(paths.State) != "mosaic" || !filepath.IsAbs(paths.State) || !filepath.IsAbs(paths.File) {
		t.Errorf("paths = %+v, %v", paths, err)
	}
}
