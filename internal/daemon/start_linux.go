package daemon

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/config"
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// launch starts the daemon as a service of the user. A plain background process would stay in the
// cgroup of whatever started it. For an agent's shell that means it would be counted as part of the
// agent and end with it.
func launch(program string, args []string, logPath string, paths config.Paths) (hint string, err error) {
	if platform.HasUserManager() {
		if err = launchService(program, args, logPath, paths); err == nil {
			return "", nil
		}
		hint = fmt.Sprintf("systemd could not start it (%v), so", err)
	} else {
		hint = "systemd does not run for your user, so"
	}
	return hint + " it runs as a plain background process. It ends when the session or container that started it ends",
		launchProcess(program, args, logPath, paths)
}

func launchService(program string, args []string, logPath string, paths config.Paths) error {
	unit := "mosaic"
	if os.Getenv("MOSAIC_HOME") != "" {
		sum := sha256.Sum256([]byte(paths.State))
		unit += "-" + hex.EncodeToString(sum[:4])
	}
	command := []string{
		"--user", "--quiet", "--collect", "--unit=" + unit, "--description=MOSAIC daemon",
		// The daemon writes the log itself. This catches what the Go runtime prints when it crashes.
		"--property=StandardError=append:" + logPath,
	}
	for _, variable := range environment(paths) {
		command = append(command, "--setenv="+variable)
	}
	command = append(command, "--")
	for _, argument := range append([]string{program}, args...) {
		// systemd replaces variables in a command, and a path can contain a dollar sign.
		command = append(command, strings.ReplaceAll(argument, "$", "$$"))
	}
	run := exec.Command("systemd-run", command...)
	if os.Getenv("XDG_RUNTIME_DIR") == "" {
		run.Env = append(os.Environ(), fmt.Sprintf("XDG_RUNTIME_DIR=/run/user/%d", os.Geteuid()))
	}
	if output, err := run.CombinedOutput(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

// environment returns the variables that decide where files are. A service does not inherit them.
func environment(paths config.Paths) []string {
	var list []string
	// The integrations know which variables move the data of their provider.
	agent.BuiltIn(func(name string) string {
		value := os.Getenv(name)
		if value != "" {
			list = append(list, name+"="+value)
		}
		return value
	})
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		switch {
		case name == "MOSAIC_HOME":
			list = append(list, "MOSAIC_HOME="+paths.State) // absolute, whatever the user wrote
		case name == "XDG_STATE_HOME", name == "XDG_CONFIG_HOME", strings.HasPrefix(name, "MOSAIC_"):
			list = append(list, entry)
		}
	}
	return list
}

func launchProcess(program string, args []string, logPath string, paths config.Paths) error {
	stderr, err := os.OpenFile(logPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer stderr.Close()
	cmd := exec.Command(program, args...)
	cmd.Dir = "/" // so that no directory stays in use
	cmd.Env = append(os.Environ(), environment(paths)...)
	cmd.Stderr = stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
