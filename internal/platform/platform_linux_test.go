package platform

import (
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
	for argv0, want := range map[string]string{
		"/home/u/.local/bin/claude":              "claude",
		"/usr/lib/node_modules/x/bin/claude.exe": "claude",
		"-zsh":                                   "zsh",
		"rg":                                     "rg",
	} {
		if got := programName(argv0); got != want {
			t.Errorf("%q: %q, want %q", argv0, got, want)
		}
	}
}
