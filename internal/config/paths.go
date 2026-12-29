package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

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
