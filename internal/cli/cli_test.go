package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/api"
)

// The test binary is three programs: the tests, mosaic itself, and a stand-in for an agent. So the
// tests run what users run, with real processes, and need no agent to be installed.
func TestMain(m *testing.M) {
	switch os.Getenv("MOSAIC_TEST_MAIN") {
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
	cmd.Env = append(os.Environ(), "MOSAIC_TEST_MAIN=mosaic", "MOSAIC_HOME="+string(h),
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
	s.Env = append(os.Environ(), "MOSAIC_TEST_MAIN=agent")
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

func TestDaemonStartsAndStops(t *testing.T) {
	t.Parallel()
	h := newHome(t)

	if r := h.run(t, "daemon", "status"); r.code != exitNotRunning || !strings.Contains(r.stderr, "mosaic daemon start") || r.stdout != "" {
		t.Errorf("status without a daemon: %+v", r)
	}
	if out := h.must(t, "daemon", "start"); !strings.HasPrefix(out, "daemon started, process ") {
		t.Errorf("start: %q", out)
	}
	if out := h.must(t, "daemon", "start"); !strings.HasPrefix(out, "daemon already running, process ") {
		t.Errorf("second start: %q", out)
	}
	status := read[api.Status](t, h, "daemon", "status")
	if status.Mode != "observe" || status.StateDir != string(h) || status.PID == 0 || status.Scans.Count == 0 || status.Scans.Failed != 0 {
		t.Errorf("status: %+v", status)
	}
	if _, bytes := status.Usage.Memory.Primary(); bytes == nil || *bytes == 0 {
		t.Errorf("the daemon does not know its own memory: %+v", status.Usage)
	}
	if r := h.run(t, "daemon", "run"); r.code != exitFailed || !strings.Contains(r.stderr, "another daemon already uses this state directory") {
		t.Errorf("second daemon for the same directory: %+v", r)
	}
	if runtime.GOOS != "windows" {
		files, err := os.ReadDir(string(h))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if info, err := file.Info(); err == nil && info.Mode().Perm()&0o077 != 0 {
				t.Errorf("%s has the permissions %v", file.Name(), info.Mode().Perm())
			}
		}
	}

	if out := h.must(t, "daemon", "stop"); out != "daemon stopped\n" {
		t.Errorf("stop: %q", out)
	}
	if out := h.must(t, "daemon", "stop"); out != "the daemon was not running\n" {
		t.Errorf("second stop: %q", out)
	}
	if r := h.run(t, "agents", "list"); r.code != exitNotRunning {
		t.Errorf("list after stop: %+v", r)
	}
}

// The daemon does not start by itself, so people start it in the profile of their shell, and
// several shells can open at the same moment.
func TestStartedByManyAtOnce(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	var commands [4]*exec.Cmd
	var outputs [len(commands)]strings.Builder
	for i := range commands {
		commands[i] = h.command("daemon", "start")
		commands[i].Stdout = &outputs[i]
		if err := commands[i].Start(); err != nil {
			t.Fatal(err)
		}
	}
	started := 0
	for i, cmd := range commands {
		if err := cmd.Wait(); err != nil {
			t.Errorf("start %d: %v", i, err)
		}
		if strings.HasPrefix(outputs[i].String(), "daemon started") {
			started++
		} else if !strings.HasPrefix(outputs[i].String(), "daemon already running") {
			t.Errorf("start %d says %q", i, outputs[i].String())
		}
	}
	if started != 1 {
		t.Errorf("%d commands say that they started the daemon, want 1", started)
	}
}

func TestDiscoverNeedsNoDaemon(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	family := startAgents(t, "claude", "codex", "tool")

	var outer, inner *agent.Agent
	eventually(t, "discover finds the agent and the agent it started", func() bool {
		agents := read[[]agent.Agent](t, h, "discover")
		if outer = byPID(agents, family.Process.Pid); outer == nil {
			return false
		}
		inner = childOf(agents, outer.ID)
		return inner != nil && inner.Usage.Processes == 2 // it started its tool
	})
	if outer.Integration != "claude-code" || inner.Integration != "codex" {
		t.Errorf("integrations: %s started %s", outer.Integration, inner.Integration)
	}
	if outer.Usage.Processes != 1 {
		t.Errorf("the outer agent has %d processes. Those of the inner agent belong to the inner agent", outer.Usage.Processes)
	}
	if runtime.GOOS == "windows" {
		if outer.Project != nil {
			t.Errorf("project %q, but Windows does not tell", *outer.Project)
		}
	} else if outer.Project == nil || *outer.Project != family.project {
		t.Errorf("project %v, want %s", outer.Project, family.project)
	}
	if text := h.must(t, "discover"); !strings.Contains(text, outer.ID) || !strings.Contains(text, "└ codex") {
		t.Errorf("table:\n%s", text)
	}
}

func TestAgentFromStartToEnd(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	h.must(t, "daemon", "start")
	family := startAgents(t, "claude", "tool")

	var a *agent.Agent
	eventually(t, "the daemon finds the agent and its tool", func() bool {
		a = byPID(read[[]agent.Agent](t, h, "agents", "list"), family.Process.Pid)
		return a != nil && a.Usage.Processes == 2
	})
	if a.Phase != agent.PhaseRunning || a.Outcome != nil || a.ExitedAt != nil {
		t.Errorf("a running agent: %+v", a)
	}
	eventually(t, "two samples are recorded", func() bool {
		return len(read[[]agent.Sample](t, h, "agents", "history", a.ID)) >= 2
	})
	detail := read[api.AgentDetail](t, h, "agents", "inspect", a.ID[:8])
	if detail.ID != a.ID || len(detail.Processes) != 2 || detail.History == nil || detail.History.AverageBytes == 0 {
		t.Errorf("detail: %+v", detail)
	}
	if detail.Usage.Memory.Resident == nil || detail.Usage.CPUPercent == nil {
		t.Errorf("usage: %+v", detail.Usage)
	}
	if text := h.must(t, "agents", "inspect", a.ID); !strings.Contains(text, "└ tool") {
		t.Errorf("inspect:\n%s", text)
	}
	if text := h.must(t, "monitor"); !strings.Contains(text, a.ID) || strings.Contains(text, "\x1b") {
		t.Errorf("monitor without a terminal:\n%q", text)
	}

	family.kill(t)
	eventually(t, "the run ends and its tool is listed as a leftover", func() bool {
		a = byPID(read[[]agent.Agent](t, h, "agents", "list"), family.Process.Pid)
		return a != nil && a.Phase == agent.PhaseExited
	})
	if a.Usage.Processes != 1 || a.ExitedAt == nil || a.Outcome == nil {
		t.Errorf("a run with a leftover: %+v", a)
	}
	if text := h.must(t, "agents", "list"); !strings.Contains(text, "leftover") {
		t.Errorf("list:\n%s", text)
	}

	family.stdin.Close() // ends the tool
	eventually(t, "the leftover ends", func() bool {
		return byPID(read[[]agent.Agent](t, h, "agents", "list"), family.Process.Pid) == nil
	})
	if recorded := byPID(read[[]agent.Agent](t, h, "agents", "list", "--all"), family.Process.Pid); recorded == nil || recorded.Phase != agent.PhaseExited {
		t.Errorf("the run is not in the history: %+v", recorded)
	}
	var log string
	for _, e := range read[[]agent.Event](t, h, "events") {
		if e.AgentID != nil && *e.AgentID == a.ID {
			log = string(e.Kind) + " " + e.Message + "\n" + log
		}
	}
	want := fmt.Sprintf("agent.started found claude-code, process %d\n"+
		"agent.exited claude-code exited and left a process running (tool)\n"+
		"agent.leftovers_ended the last process that claude-code left has ended\n", family.Process.Pid)
	if log != want {
		t.Errorf("events:\n%s\nwant:\n%s", log, want)
	}
}

func TestAgentEndsWhileTheDaemonIsDown(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	family := startAgents(t, "codex")
	h.must(t, "daemon", "start")
	before := byPID(read[[]agent.Agent](t, h, "agents", "list"), family.Process.Pid)
	if before == nil {
		t.Fatal("the first scan did not find the agent")
	}
	h.must(t, "daemon", "stop")
	family.kill(t)
	h.must(t, "daemon", "start")

	after := byPID(read[[]agent.Agent](t, h, "agents", "list", "--all"), family.Process.Pid)
	if after == nil || after.ID != before.ID || after.Phase != agent.PhaseExited {
		t.Errorf("the run: %+v, before: %+v", after, before)
	}
	log := messages(read[[]agent.Event](t, h, "events"))
	if !strings.Contains(log, "codex exited while the daemon was not running") {
		t.Errorf("events:\n%s", log)
	}
	if n := strings.Count(log, fmt.Sprintf("found codex, process %d\n", family.Process.Pid)); n != 1 {
		t.Errorf("the agent was found %d times:\n%s", n, log)
	}
}

// A daemon that is killed must not lose what it recorded, block the next one or leave a false state.
func TestDaemonIsKilled(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	family := startAgents(t, "claude")
	victim := h.command("daemon", "run") // a child of this test, so that killing it is safe
	if err := victim.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = victim.Process.Kill(); _ = victim.Wait() })
	eventually(t, "the daemon in the foreground records the agent", func() bool {
		r := h.run(t, "agents", "list", "--all")
		return r.code == 0 && strings.Contains(r.stdout, fmt.Sprint(family.Process.Pid))
	})
	if err := victim.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = victim.Wait()

	if r := h.run(t, "daemon", "status"); r.code != exitNotRunning {
		t.Errorf("status after the daemon was killed: %+v", r)
	}
	if out := h.must(t, "daemon", "start"); !strings.HasPrefix(out, "daemon started") {
		t.Errorf("start after the daemon was killed: %q", out)
	}
	log := messages(read[[]agent.Event](t, h, "events"))
	if n := strings.Count(log, "daemon.started: "); n != 2 {
		t.Errorf("%d starts are recorded, want 2:\n%s", n, log)
	}
	if n := strings.Count(log, fmt.Sprintf("found claude-code, process %d\n", family.Process.Pid)); n != 1 {
		t.Errorf("the agent was found %d times:\n%s", n, log)
	}
}

func TestWrongUsage(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	h.must(t, "daemon", "start")
	for _, c := range []struct {
		args string
		code int
		want string
	}{
		{"nonsense", exitUsage, `unknown command "nonsense"`},
		{"agents nonsense", exitUsage, `unknown command "nonsense" for "mosaic agents"`},
		{"agents list --nonsense", exitUsage, "unknown flag: --nonsense"},
		{"agents inspect", exitUsage, "the agent ID is missing\nSee: mosaic agents inspect --help"},
		{"agents inspect 1234 5678", exitUsage, `unexpected argument "5678"`},
		{"agents inspect ../../etc", exitUsage, "is not an agent ID"},
		{"agents inspect 000", exitUsage, "is not an agent ID"},
		{"agents inspect 000000000000", exitFailed, "no agent matches \"000000000000\"\nSee every recorded agent with: mosaic agents list --all"},
		{"agents history 000000000000", exitFailed, "no agent matches"},
		{"agents history 0000 --since -1h", exitUsage, "--since must be a positive duration"},
		{"events --limit 0", exitUsage, "limit must be between 1 and 1000"},
		{"discover extra", exitUsage, `unexpected argument "extra"`},
	} {
		r := h.run(t, strings.Fields(c.args)...)
		if r.code != c.code || r.stdout != "" || !strings.HasPrefix(r.stderr, "mosaic: ") || !strings.Contains(r.stderr, c.want) {
			t.Errorf("mosaic %s: %+v\nwant exit code %d and %q", c.args, r, c.code, c.want)
		}
	}
}

func TestBrokenConfiguration(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	h.configure(t, "[sampling]\nintervall = \"5s\"\n")
	for _, args := range [][]string{{"daemon", "start"}, {"daemon", "run"}, {"discover"}, {"storage", "status"}} {
		if r := h.run(t, args...); r.code != exitFailed || !strings.Contains(r.stderr, `unknown key "sampling.intervall"`) {
			t.Errorf("mosaic %v: %+v", args, r)
		}
	}
	if r := h.run(t, "doctor"); r.code != exitFailed || !strings.Contains(r.stdout, `unknown key "sampling.intervall"`) || r.stderr != "" {
		t.Errorf("doctor: exit code %d\n%s%s", r.code, r.stdout, r.stderr)
	}
}

func TestDamagedDatabase(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	if err := os.WriteFile(filepath.Join(string(h), "mosaic.db"), bytes.Repeat([]byte("damaged "), 4096), 0o600); err != nil {
		t.Fatal(err)
	}
	h.must(t, "daemon", "start")
	if out := h.must(t, "doctor"); !strings.Contains(out, "the database was damaged. It was kept as ") {
		t.Errorf("doctor does not mention the damaged database:\n%s", out)
	}
	if kept, _ := filepath.Glob(filepath.Join(string(h), "mosaic.db.damaged-*")); len(kept) != 1 {
		t.Errorf("the damaged file was not kept: %v", kept)
	}
}

// DESIGN.md promises these things about every command that prints JSON.
func TestJSONContract(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	family := startAgents(t, "claude")
	h.must(t, "daemon", "start")
	a := byPID(read[[]agent.Agent](t, h, "agents", "list"), family.Process.Pid)
	if a == nil {
		t.Fatal("the first scan did not find the agent")
	}
	key := regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	var check func(command, name string, value any)
	check = func(command, name string, value any) {
		switch value := value.(type) {
		case map[string]any:
			for _, k := range slices.Sorted(maps.Keys(value)) {
				if !key.MatchString(k) {
					t.Errorf("%s: the key %q is not snake_case", command, k)
				}
				check(command, k, value[k])
			}
		case []any:
			for _, v := range value {
				check(command, name, v)
			}
		case string:
			if name == "at" || strings.HasSuffix(name, "_at") {
				if _, err := time.Parse(time.RFC3339, value); err != nil || !strings.HasSuffix(value, "Z") {
					t.Errorf("%s: %s is %q, not a time in UTC", command, name, value)
				}
			}
		}
	}
	for _, command := range []string{
		"discover", "doctor", "version", "monitor", "events", "storage status",
		"daemon start", "daemon status", "agents list", "agents list --all",
		"agents inspect " + a.ID, "agents history " + a.ID, "daemon stop",
	} {
		check(command, "", read[any](t, h, strings.Fields(command)...))
	}
}

// A command without an entry in DESIGN.md has no contract.
func TestEveryCommandIsDocumented(t *testing.T) {
	design, err := os.ReadFile("../../DESIGN.md")
	if err != nil {
		t.Fatal(err)
	}
	var visit func(*cobra.Command)
	visit = func(parent *cobra.Command) {
		for _, command := range parent.Commands() {
			if command.HasSubCommands() {
				visit(command)
			} else if !strings.Contains(string(design), "| `"+command.CommandPath()) {
				t.Errorf("DESIGN.md does not list %q", command.CommandPath())
			}
		}
	}
	visit((&app{}).root())
}

// Lists are never null, so a script can always loop over them.
func TestEmptyLists(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	h.must(t, "daemon", "start")
	status := h.must(t, "daemon", "status", "--json")
	if !strings.Contains(status, `"warnings": []`) {
		t.Errorf("status: %s", status)
	}
}

func TestStorageStatus(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	data := t.TempDir()
	if err := os.WriteFile(filepath.Join(data, "session"), make([]byte, 3000), 0o600); err != nil {
		t.Fatal(err)
	}
	h.configure(t, fmt.Sprintf("[[agents]]\nname = \"example\"\nprograms = [\"example\"]\ndata_dirs = ['%s', '%s']\n",
		data, filepath.Join(data, "missing")))

	view := read[storageView](t, h, "storage", "status")
	if view.Database != nil {
		t.Errorf("the daemon is down, and this is known about its database: %+v", view.Database)
	}
	h.must(t, "daemon", "start")
	view = read[storageView](t, h, "storage", "status")
	if view.Database == nil || view.Database.SizeBytes == 0 || view.FreeBytes == nil || *view.FreeBytes == 0 {
		t.Errorf("storage: %+v", view)
	}
	var found []providerData
	for _, p := range view.ProviderData {
		if p.Agent == "example" {
			found = append(found, p)
		}
	}
	if len(found) != 2 || found[0].SizeBytes == nil || *found[0].SizeBytes != 3000 || *found[0].Files != 1 {
		t.Fatalf("provider data: %+v", found)
	}
	if found[1].SizeBytes != nil || found[1].Problem != "does not exist" {
		t.Errorf("a missing directory: %+v", found[1])
	}
}
