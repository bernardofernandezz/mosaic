// Package config finds MOSAIC's files and reads the configuration. It never writes the configuration.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/bernardofernandezz/mosaic/internal/agent"
)

// maxFileSize is far above any real configuration and keeps a wrong path from filling the memory.
const maxFileSize = 1 << 20

// Paths are the two places that MOSAIC uses.
type Paths struct {
	// State is the private directory for the database, the log and the socket.
	State string
	// File is the configuration file. It does not have to exist.
	File string
}

// Locate returns the paths for the current user. MOSAIC_HOME puts everything into one directory.
func Locate() (Paths, error) {
	if home := os.Getenv("MOSAIC_HOME"); home != "" {
		home, err := filepath.Abs(home)
		if err != nil {
			return Paths{}, fmt.Errorf("resolve MOSAIC_HOME: %w", err)
		}
		return Paths{State: home, File: filepath.Join(home, "config.toml")}, nil
	}
	configuration, err := os.UserConfigDir()
	if err != nil {
		return Paths{}, fmt.Errorf("find the configuration directory: %w", err)
	}
	state, err := stateHome()
	if err != nil {
		return Paths{}, fmt.Errorf("find the state directory: %w", err)
	}
	return Paths{
		State: filepath.Join(state, "mosaic"),
		File:  filepath.Join(configuration, "mosaic", "config.toml"),
	}, nil
}

func stateHome() (string, error) {
	if runtime.GOOS == "windows" {
		return os.UserCacheDir() // %LOCALAPPDATA%
	}
	// The XDG specification says that a relative path must be ignored.
	if dir := os.Getenv("XDG_STATE_HOME"); filepath.IsAbs(dir) {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	return filepath.Join(home, ".local", "state"), err
}

// ExpandHome replaces a leading "~" with the home directory.
func ExpandHome(path string) string {
	if path != "~" && !strings.HasPrefix(path, "~/") && !strings.HasPrefix(path, `~\`) {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	return filepath.Join(home, path[1:])
}

// Config is the complete configuration, with defaults filled in.
type Config struct {
	LogLevel    slog.Level
	Interval    time.Duration
	RecordEvery time.Duration
	Retention   time.Duration
	MaxSize     int64
	// Integrations are the built-in ones, followed by those from the file.
	Integrations []agent.Integration
}

// file is the shape of config.toml. DESIGN.md documents it.
type file struct {
	LogLevel slog.Level `toml:"log_level"`
	Sampling struct {
		Interval    duration `toml:"interval"`
		RecordEvery duration `toml:"record_every"`
	} `toml:"sampling"`
	Storage struct {
		RetentionDays int `toml:"retention_days"`
		MaxSizeMiB    int `toml:"max_size_mib"`
	} `toml:"storage"`
	Agents []struct {
		Name     string   `toml:"name"`
		Programs []string `toml:"programs"`
		DataDirs []string `toml:"data_dirs"`
	} `toml:"agents"`
}

type duration struct{ time.Duration }

func (d *duration) UnmarshalText(text []byte) (err error) {
	d.Duration, err = time.ParseDuration(string(text))
	if err != nil {
		return fmt.Errorf(`%q is not a duration such as "5s" or "2m"`, text)
	}
	return nil
}

// Load reads the configuration. A file that does not exist means the defaults.
func Load(path string) (Config, error) {
	var f file
	f.Sampling.Interval.Duration = 5 * time.Second
	f.Sampling.RecordEvery.Duration = 30 * time.Second
	f.Storage.RetentionDays = 7
	f.Storage.MaxSizeMiB = 256

	content, err := readLimited(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Config{}, fmt.Errorf("read the configuration: %w", err)
	}
	meta, err := toml.Decode(string(content), &f)
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	if unknown := meta.Undecoded(); len(unknown) > 0 {
		return Config{}, fmt.Errorf("%s: unknown key %q", path, unknown[0].String())
	}
	config, err := f.check()
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return config, nil
}

func readLimited(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxFileSize {
		return nil, fmt.Errorf("%s is not a file of less than 1 MiB", path)
	}
	return os.ReadFile(path)
}

var validName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

func (f *file) check() (Config, error) {
	interval, record := f.Sampling.Interval.Duration, f.Sampling.RecordEvery.Duration
	switch {
	case interval < time.Second || interval > 5*time.Minute:
		return Config{}, fmt.Errorf("sampling.interval must be between 1s and 5m, not %v", interval)
	case record < interval || record > time.Hour:
		return Config{}, fmt.Errorf("sampling.record_every must be between sampling.interval (%v) and 1h, not %v", interval, record)
	case f.Storage.RetentionDays < 1 || f.Storage.RetentionDays > 3650:
		return Config{}, fmt.Errorf("storage.retention_days must be between 1 and 3650, not %d", f.Storage.RetentionDays)
	case f.Storage.MaxSizeMiB < 16 || f.Storage.MaxSizeMiB > 65536:
		return Config{}, fmt.Errorf("storage.max_size_mib must be between 16 and 65536, not %d", f.Storage.MaxSizeMiB)
	}
	integrations := agent.BuiltIn(os.Getenv)
	taken := map[string]string{}
	for _, known := range integrations {
		for _, program := range known.Programs {
			taken[strings.ToLower(program)] = known.Name
		}
	}
	for i, a := range f.Agents {
		if !validName.MatchString(a.Name) {
			return Config{}, fmt.Errorf("agents[%d].name must be lower case letters, digits and dashes, not %q", i, a.Name)
		}
		if slices.ContainsFunc(integrations, func(known agent.Integration) bool { return known.Name == a.Name }) {
			return Config{}, fmt.Errorf("agents[%d].name: %q exists already", i, a.Name)
		}
		if len(a.Programs) == 0 {
			return Config{}, fmt.Errorf("agents[%d] (%s) needs at least one entry in programs", i, a.Name)
		}
		for _, program := range a.Programs {
			lower := strings.ToLower(program) // Windows ignores case
			switch {
			case program == "" || strings.ContainsAny(program, `/\`) || strings.HasSuffix(lower, ".exe") || agent.WithoutExtension(lower) != lower:
				return Config{}, fmt.Errorf("agents[%d] (%s): %q must be a program or script name without a path and without an extension such as .exe or .py", i, a.Name, program)
			case agent.IsInterpreter(lower):
				return Config{}, fmt.Errorf("agents[%d] (%s): %q runs scripts of all kinds. Use the name of the script instead", i, a.Name, program)
			case taken[lower] != "":
				return Config{}, fmt.Errorf("agents[%d] (%s): %q already belongs to %s", i, a.Name, program, taken[lower])
			}
			taken[lower] = a.Name
		}
		integrations = append(integrations, agent.NewIntegration(a.Name, a.Programs, a.DataDirs))
	}
	return Config{
		LogLevel:     f.LogLevel,
		Interval:     interval,
		RecordEvery:  record,
		Retention:    time.Duration(f.Storage.RetentionDays) * 24 * time.Hour,
		MaxSize:      int64(f.Storage.MaxSizeMiB) << 20,
		Integrations: integrations,
	}, nil
}
