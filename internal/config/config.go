// Package config finds MOSAIC's files and reads the configuration. It never writes the configuration.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/bernardofernandezz/mosaic/internal/agent"
)

// maxFileSize is far above any real configuration and keeps a wrong path from filling the memory.
const maxFileSize = 1 << 20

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

// file is the shape of config.toml. docs/user/configuration.md documents it.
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
	Agents []customAgent `toml:"agents"`
}

type customAgent struct {
	Name     string   `toml:"name"`
	Programs []string `toml:"programs"`
	DataDirs []string `toml:"data_dirs"`
}

func defaults() file {
	var f file
	f.Sampling.Interval.Duration = 5 * time.Second
	f.Sampling.RecordEvery.Duration = 30 * time.Second
	f.Storage.RetentionDays = 7
	f.Storage.MaxSizeMiB = 256
	return f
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
	f := defaults()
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
	config, err := f.validate()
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

// validate checks every value and returns the configuration in the units that the code uses.
func (f *file) validate() (Config, error) {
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
	integrations, err := f.integrations()
	if err != nil {
		return Config{}, err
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

// integrations returns the built-in agents, followed by those from the file. A program belongs to
// one agent only.
func (f *file) integrations() ([]agent.Integration, error) {
	integrations := agent.BuiltIn(os.Getenv)
	owners := map[string]string{} // by program name in lower case, because Windows ignores case
	for _, known := range integrations {
		for _, program := range known.Programs {
			owners[strings.ToLower(program)] = known.Name
		}
	}
	for i, a := range f.Agents {
		if !validName.MatchString(a.Name) {
			return nil, fmt.Errorf("agents[%d].name must be lower case letters, digits and dashes, not %q", i, a.Name)
		}
		if slices.ContainsFunc(integrations, func(known agent.Integration) bool { return known.Name == a.Name }) {
			return nil, fmt.Errorf("agents[%d].name: %q exists already", i, a.Name)
		}
		if len(a.Programs) == 0 {
			return nil, fmt.Errorf("agents[%d] (%s) needs at least one entry in programs", i, a.Name)
		}
		for _, program := range a.Programs {
			lower := strings.ToLower(program)
			switch {
			case program == "" || strings.ContainsAny(program, `/\`) || strings.HasSuffix(lower, ".exe") || agent.WithoutExtension(lower) != lower:
				return nil, fmt.Errorf("agents[%d] (%s): %q must be a program or script name without a path and without an extension such as .exe or .py", i, a.Name, program)
			case agent.IsInterpreter(lower):
				return nil, fmt.Errorf("agents[%d] (%s): %q runs scripts of all kinds. Use the name of the script instead", i, a.Name, program)
			case owners[lower] != "":
				return nil, fmt.Errorf("agents[%d] (%s): %q already belongs to %s", i, a.Name, program, owners[lower])
			}
			owners[lower] = a.Name
		}
		integrations = append(integrations, agent.NewIntegration(a.Name, a.Programs, a.DataDirs))
	}
	return integrations, nil
}
