package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
)

// The test binary is three programs: the tests, mosaic itself, and a stand-in for an agent. So the
// tests run what users run, with real processes, and need no agent to be installed.
func TestMain(m *testing.M) {
	switch os.Getenv("MOSAIC_TEST_ROLE") {
	case "":
		os.Exit(m.Run())
	case "mosaic":
		os.Exit(Main(os.Args[1:], os.Stdout, os.Stderr))
	case "agent":
		// Starts the program in the first argument, which gets the other arguments. All of them
		// share stdin and end when the test closes it or ends.
		if len(os.Args) > 1 {
			child := exec.Command(os.Args[1], os.Args[2:]...)
			child.Stdin = os.Stdin
			if err := child.Start(); err != nil {
				panic(err)
			}
			go func() { _ = child.Wait() }()
		}
		_, _ = io.Copy(io.Discard, os.Stdin)
	}
}

var testBinary, _ = os.Executable()

// home is a private MOSAIC_HOME.
type home string

// newHome prepares a fast configuration and stops the daemon at the end of the test.
func newHome(t *testing.T) home {
	t.Helper()
	h := home(t.TempDir())
	if err := os.Chmod(string(h), 0o700); err != nil { // MOSAIC refuses a directory that others can read
		t.Fatal(err)
	}
	h.configure(t, "log_level = \"debug\"\n[sampling]\ninterval = \"1s\"\nrecord_every = \"1s\"\n")
	t.Cleanup(func() {
		if r := h.run(t, "daemon", "stop"); r.code != 0 {
			t.Errorf("stop the daemon: %s", r.stderr)
		}
		log, _ := os.ReadFile(filepath.Join(string(h), "daemon.log"))
		for _, bad := range []string{"DATA RACE", "panic:", "goroutine "} {
			if bytes.Contains(log, []byte(bad)) {
				t.Errorf("the log of the daemon contains %q:\n%s", bad, log)
			}
		}
	})
	return h
}

func (h home) configure(t *testing.T, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(string(h), "config.toml"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

type result struct {
	stdout, stderr string
	code           int
}

func (h home) command(args ...string) *exec.Cmd {
	cmd := exec.Command(testBinary, args...)
	cmd.Env = append(os.Environ(), "MOSAIC_TEST_ROLE=mosaic", "MOSAIC_HOME="+string(h),
		"GORACE=atexit_sleep_ms=0") // with -race, every command would end a second later
	return cmd
}

func (h home) run(t *testing.T, args ...string) result {
	t.Helper()
	cmd := h.command(args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	return result{stdout.String(), stderr.String(), cmd.ProcessState.ExitCode()}
}

// must runs a command that has to succeed and returns its output.
func (h home) must(t *testing.T, args ...string) string {
	t.Helper()
	r := h.run(t, args...)
	if r.code != 0 {
		t.Fatalf("mosaic %s: exit code %d\n%s", strings.Join(args, " "), r.code, r.stderr)
	}
	return r.stdout
}

// read runs a command with --json.
func read[T any](t *testing.T, h home, args ...string) T {
	t.Helper()
	var value T
	output := h.must(t, append(args, "--json")...)
	if err := json.Unmarshal([]byte(output), &value); err != nil {
		t.Fatalf("mosaic %s --json: %v\n%s", strings.Join(args, " "), err, output)
	}
	return value
}

// eventually waits until a condition holds.
func eventually(t *testing.T, what string, condition func() bool) {
	t.Helper()
	for deadline := time.Now().Add(30 * time.Second); !condition(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("this did not happen within 30 seconds: %s", what)
		}
	}
}

// standIns is a family of processes. The first one is a child of the test.
type standIns struct {
	*exec.Cmd
	project string
	stdin   io.Closer
}

// startAgents starts programs with these names. Each one starts the next one.
func startAgents(t *testing.T, names ...string) standIns {
	t.Helper()
	content, err := os.ReadFile(testBinary)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	var programs []string
	for _, name := range names {
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		program := filepath.Join(dir, name)
		// A test that forks now would give its child this file while it is open for writing, and
		// Linux does not run such a file ("text file busy"). The lock keeps forks out.
		syscall.ForkLock.RLock()
		err := os.WriteFile(program, content, 0o700)
		syscall.ForkLock.RUnlock()
		if err != nil {
			t.Fatal(err)
		}
		programs = append(programs, program)
	}
	s := standIns{Cmd: exec.Command(programs[0], programs[1:]...), project: t.TempDir()}
	s.Dir = s.project
	s.Env = append(os.Environ(), "MOSAIC_TEST_ROLE=agent")
	if s.stdin, err = s.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.stdin.Close(); _ = s.Wait() })
	return s
}

// kill ends only the first process of the family, without a chance to clean up.
func (s standIns) kill(t *testing.T) {
	t.Helper()
	if err := s.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_, _ = s.Process.Wait()
}

// byPID finds an agent. Other agents can run on the machine, and tests must not depend on them.
func byPID(agents []agent.Agent, pid int) *agent.Agent {
	for _, a := range agents {
		if a.Process.PID == pid {
			return &a
		}
	}
	return nil
}

// childOf finds the agent that another one started.
func childOf(agents []agent.Agent, parent string) *agent.Agent {
	for _, a := range agents {
		if a.ParentID != nil && *a.ParentID == parent {
			return &a
		}
	}
	return nil
}

func messages(events []agent.Event) string {
	var b strings.Builder
	for _, e := range events {
		fmt.Fprintf(&b, "%s: %s\n", e.Kind, e.Message)
	}
	return b.String()
}
