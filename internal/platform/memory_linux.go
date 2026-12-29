package platform

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// Memory measures one process. It returns ErrGone if the process ended or the PID was reused while
// it was read. Any other error comes with the measures that could still be read.
func (r *Reader) Memory(id Identity) (Memory, error) {
	m, err := readRollup(id.PID)
	if err != nil && !errors.Is(err, syscall.ESRCH) {
		// A process can forbid this file (prctl PR_SET_DUMPABLE). Its resident size stays public.
		m = Memory{Resident: residentOf(id.PID)}
		if errors.Is(err, fs.ErrNotExist) {
			err = nil // before Linux 4.14, or gone, which the next check finds out
		}
	}
	if s, statErr := readStat(id.PID); statErr != nil || s.start != id.Start || errors.Is(err, syscall.ESRCH) {
		return Memory{}, ErrGone
	}
	return m, err
}

// GroupMemory returns the memory charged to a cgroup and everything below it, or nil.
func (r *Reader) GroupMemory(group string) *uint64 {
	// A group outside our cgroup namespace is shown as "/../..", which must not become a path.
	relative := strings.TrimPrefix(group, "/")
	if relative == "" || !filepath.IsLocal(relative) {
		return nil
	}
	content, err := os.ReadFile(filepath.Join(cgroupRoot, relative, "memory.current"))
	if err != nil {
		return nil
	}
	value, err := strconv.ParseUint(strings.TrimSpace(string(content)), 10, 64)
	if err != nil {
		return nil
	}
	return &value
}

func readRollup(pid int) (Memory, error) {
	content, err := os.ReadFile(procFile(pid, "smaps_rollup"))
	if err != nil {
		return Memory{}, err
	}
	sizes := parseSizes(string(content))
	private := sizes["Private_Clean"] + sizes["Private_Dirty"]
	return Memory{
		Resident:     new(sizes["Rss"]),
		Proportional: new(sizes["Pss"]),
		Private:      &private,
		Swap:         new(sizes["SwapPss"]),
	}, nil
}

// residentOf reads the resident size from statm, which every process allows.
func residentOf(pid int) *uint64 {
	content, err := os.ReadFile(procFile(pid, "statm"))
	if err != nil {
		return nil
	}
	fields := strings.Fields(string(content))
	if len(fields) < 2 {
		return nil
	}
	pages, err := strconv.ParseUint(fields[1], 10, 64)
	if err != nil {
		return nil
	}
	return new(pages * uint64(os.Getpagesize()))
}

// parseSizes reads lines like "Name:   123 kB" and returns bytes.
func parseSizes(content string) map[string]uint64 {
	sizes := make(map[string]uint64, 32)
	for line := range strings.Lines(content) {
		name, rest, found := strings.Cut(line, ":")
		fields := strings.Fields(rest)
		if !found || len(fields) != 2 || fields[1] != "kB" {
			continue
		}
		if kib, err := strconv.ParseUint(fields[0], 10, 64); err == nil {
			sizes[name] = kib * 1024
		}
	}
	return sizes
}
