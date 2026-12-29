package cli

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/api"
)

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
		return r.code == 0 && strings.Contains(r.stdout, strconv.Itoa(family.Process.Pid))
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
