package platform

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
)

const (
	cgroupRoot = "/sys/fs/cgroup"
	// tick is USER_HZ, the unit of times in /proc. It is 100 per second on every architecture
	// that MOSAIC ships for, and reading it from the system would need cgo.
	tick = 10 * time.Millisecond
	// Only the program name and the script name are needed, and a command line can hold megabytes.
	maxCommandLine = 4096
)

// Reader reads the system. It remembers the previous reading where a difference is needed, and it
// is not safe for concurrent use.
type Reader struct {
	bootID  string
	user    uint32
	hostCPU cpuReading
}

// NewReader prepares reading and fails if /proc is not usable.
func NewReader() (*Reader, error) {
	id, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil {
		return nil, fmt.Errorf("read the boot ID: %w", err)
	}
	return &Reader{bootID: strings.TrimSpace(string(id)), user: uint32(os.Geteuid())}, nil
}

// BootID completes an Identity. It changes when the system restarts.
func (r *Reader) BootID() string { return r.bootID }

// Processes lists the processes of the current user. The argument exists for Windows, where some
// facts are slow to read; Linux always returns all of them.
func (r *Reader) Processes(func(name string) bool) ([]Process, error) {
	dir, err := os.Open("/proc")
	if err != nil {
		return nil, fmt.Errorf("list processes: %w", err)
	}
	defer dir.Close()
	names, err := dir.Readdirnames(-1)
	if err != nil {
		return nil, fmt.Errorf("list processes: %w", err)
	}
	boot, err := bootTime()
	if err != nil {
		return nil, err
	}
	processes := make([]Process, 0, 128)
	for _, name := range names {
		pid, err := strconv.Atoi(name)
		if err != nil {
			continue
		}
		var info syscall.Stat_t
		if syscall.Stat("/proc/"+name, &info) != nil || info.Uid != r.user {
			continue
		}
		s, err := readStat(pid)
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ESRCH) {
			continue // it ended between two reads, which is normal
		} else if err != nil {
			// Leaving it out would look like an exit, so an incomplete table is an error.
			return nil, fmt.Errorf("read process %d: %w", pid, err)
		}
		program, args := commandLine(pid)
		processes = append(processes, Process{
			Identity:  Identity{PID: pid, Start: s.start},
			Parent:    s.parent,
			Name:      programName(program, s.name),
			Args:      args,
			Group:     groupOf(pid),
			StartedAt: boot.Add(time.Duration(s.start) * tick),
			CPU:       s.cpu,
			ReapedCPU: s.reaped,
			Zombie:    s.state == 'Z' || s.state == 'X',
		})
	}
	return processes, nil
}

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

// Describe reads the facts about a process that do not change often enough to be read twice.
func (r *Reader) Describe(id Identity) (Details, error) {
	executable, err := os.Readlink(procFile(id.PID, "exe"))
	directory, dirErr := os.Readlink(procFile(id.PID, "cwd"))
	if s, statErr := readStat(id.PID); statErr != nil || s.start != id.Start {
		return Details{}, ErrGone
	}
	// The kernel appends this when a program was updated while it runs.
	executable = strings.TrimSuffix(executable, " (deleted)")
	return Details{Executable: executable, Directory: directory}, errors.Join(err, dirErr)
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

// stat holds the fields of /proc/PID/stat that MOSAIC uses.
type stat struct {
	name        string
	state       byte
	parent      int
	cpu, reaped time.Duration
	start       uint64
}

func readStat(pid int) (stat, error) {
	content, err := os.ReadFile(procFile(pid, "stat"))
	if err != nil {
		return stat{}, err
	}
	return parseStat(content)
}

func parseStat(content []byte) (stat, error) {
	// The name is in parentheses and can contain spaces and parentheses, so the last one ends it.
	open, end := bytes.IndexByte(content, '('), bytes.LastIndexByte(content, ')')
	if open < 0 || end < open {
		return stat{}, errors.New("unexpected format of /proc/PID/stat: no program name")
	}
	// The first field after the name is number 3 in proc(5).
	fields := strings.Fields(string(content[end+1:]))
	if len(fields) < 20 {
		return stat{}, fmt.Errorf("unexpected format of /proc/PID/stat: %d fields after the name", len(fields))
	}
	numbers := make([]int64, 20)
	for _, i := range []int{1, 11, 12, 13, 14, 19} {
		n, err := strconv.ParseInt(fields[i], 10, 64)
		if err != nil {
			return stat{}, fmt.Errorf("unexpected format of /proc/PID/stat: field %d: %w", i+3, err)
		}
		numbers[i] = n
	}
	return stat{
		name:   string(content[open+1 : end]),
		state:  fields[0][0],
		parent: int(numbers[1]),
		cpu:    time.Duration(numbers[11]+numbers[12]) * tick,
		reaped: time.Duration(numbers[13]+numbers[14]) * tick,
		start:  uint64(numbers[19]),
	}, nil
}

// commandLine returns the program and its first arguments. Both are empty for a zombie.
func commandLine(pid int) (program string, args []string) {
	file, err := os.Open(procFile(pid, "cmdline"))
	if err != nil {
		return "", nil
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, maxCommandLine))
	content = bytes.TrimRight(content, "\x00")
	if err != nil || len(content) == 0 {
		return "", nil
	}
	parts := strings.Split(string(content), "\x00")
	return parts[0], parts[1:]
}

// programName reduces argv[0] to what a person would type. Packages on npm install files called
// "claude.exe" on Linux too, and a login shell starts with a dash.
//
// Some programs replace argv[0] with a title that repeats their whole command line, secrets
// included: "npm exec server --key=...". A name is stored and shown, so it must never contain
// that. A title has spaces. Then, and for a zombie, the short name from the kernel is used. It
// can be the beginning of the same title, so only its first word counts.
func programName(argv0, short string) string {
	name := filepath.Base(argv0)
	if argv0 == "" || strings.ContainsFunc(argv0, unicode.IsSpace) {
		name = ""
		if words := strings.Fields(short); len(words) > 0 {
			name = words[0]
		}
	}
	return strings.TrimSuffix(strings.TrimPrefix(name, "-"), ".exe")
}

func groupOf(pid int) string {
	content, err := os.ReadFile(procFile(pid, "cgroup"))
	if err != nil {
		return ""
	}
	for line := range strings.Lines(string(content)) {
		// Version 2 is the entry with number 0 and no controller list.
		if path, ok := strings.CutPrefix(line, "0::"); ok {
			return strings.TrimSuffix(path, "\n")
		}
	}
	return ""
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

func procFile(pid int, name string) string {
	return "/proc/" + strconv.Itoa(pid) + "/" + name
}
