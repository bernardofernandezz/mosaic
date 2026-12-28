package platform

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestReapedCPUIncludesFinishedChildren(t *testing.T) {
	r := newReader(t)
	// The grandchild used about 300 ms of CPU and was gone before the first look.
	p := find(t, r, startChild(t, "parent").Process.Pid)
	if p.ReapedCPU < 100*time.Millisecond {
		t.Errorf("finished child used about 300ms, but only %v is reported", p.ReapedCPU)
	}
}

func TestParseStat(t *testing.T) {
	const tail = " S 7 1 1 0 -1 0 0 0 0 0 11 12 13 14 20 0 1 0 9999 0 0\n"
	for name, want := range map[string]string{
		"42 (claude)" + tail:        "claude",
		"42 (a b) (c) S 1 )" + tail: "a b) (c) S 1 ",
		"42 ()" + tail:              "",
	} {
		s, err := parseStat([]byte(name))
		if err != nil {
			t.Errorf("%q: %v", name, err)
			continue
		}
		if s.name != want || s.state != 'S' || s.parent != 7 || s.start != 9999 ||
			s.cpu != 23*tick || s.reaped != 27*tick {
			t.Errorf("%q parsed as %+v", name, s)
		}
	}
	for _, bad := range []string{"", "42", "42 (x", "42 (x) S 1", "42 (x) S x 1 1 0 -1 0 0 0 0 0 11 12 13 14 20 0 1 0 9999 0 0"} {
		if s, err := parseStat([]byte(bad)); err == nil {
			t.Errorf("%q parsed as %+v, want an error", bad, s)
		}
	}
}

func TestGroupMemoryStaysInsideTheCgroupTree(t *testing.T) {
	r := newReader(t)
	for _, group := range []string{"", "/", "/..", "/../../etc", "/a/../../../etc"} {
		if v := r.GroupMemory(group); v != nil {
			t.Errorf("group %q returned %d", group, *v)
		}
	}
}

func TestKernelKind(t *testing.T) {
	for release, want := range map[string]string{
		"6.18.58.1-microsoft-standard-WSL2": "wsl2",
		"5.10.16.3-microsoft-standard":      "wsl2",
		"4.4.0-19041-Microsoft":             "wsl1",
		"6.14.0-29-generic":                 "native",
	} {
		if got := kernelKind(release); got != want {
			t.Errorf("%s: %s, want %s", release, got, want)
		}
	}
}

func TestProgramName(t *testing.T) {
	for _, c := range []struct{ argv0, short, want string }{
		{"/home/u/.local/bin/claude", "2.1.358", "claude"},
		{"/usr/lib/node_modules/x/bin/claude.exe", "claude.exe", "claude"},
		{"-zsh", "zsh", "zsh"},
		{"rg", "claude", "rg"},
		{"", "make", "make"}, // a zombie
		{"npm exec @scope/server --key=secret", "npm exec @scope", "npm"},
		{"server --key=secret", "server --key=se", "server"},
		{"npm\texec /secret", "node", "node"},
		{"/mnt/c/Program Files/x/claude.exe", "claude.exe", "claude"},
		{" ", "", ""},
	} {
		if got := programName(c.argv0, c.short); got != c.want {
			t.Errorf("%q, %q: %q, want %q", c.argv0, c.short, got, c.want)
		}
	}
}

// Names are stored and shown, so a program that repeats its command line in argv[0] must not put
// it there.
func TestTitleIsNotAName(t *testing.T) {
	cmd := exec.Command(testBinary)
	cmd.Args = []string{"npm exec @scope/server --key=secret"}
	cmd.Env = append(os.Environ(), "MOSAIC_TEST_CHILD=wait")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stdin.Close(); _ = cmd.Wait() })
	child := find(t, newReader(t), cmd.Process.Pid)
	if strings.Contains(child.Name, "secret") || child.Name == "" {
		t.Errorf("name = %q", child.Name)
	}
}
