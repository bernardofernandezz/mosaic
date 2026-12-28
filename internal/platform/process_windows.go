package platform

import (
	"debug/pe"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// queryAccess is the only right that MOSAIC asks for. PROCESS_VM_READ on many processes makes
// anti-cheat and security software react.
const queryAccess = windows.PROCESS_QUERY_LIMITED_INFORMATION

var (
	kernel32                 = windows.NewLazySystemDLL("kernel32.dll")
	procGetProcessMemoryInfo = kernel32.NewProc("K32GetProcessMemoryInfo")
	procGetPerformanceInfo   = kernel32.NewProc("K32GetPerformanceInfo")
	procGetSystemTimes       = kernel32.NewProc("GetSystemTimes")
	procCreateMemoryNotice   = kernel32.NewProc("CreateMemoryResourceNotification")
	procQueryMemoryNotice    = kernel32.NewProc("QueryMemoryResourceNotification")
)

// Reader reads the system. It remembers the previous reading where a difference is needed, and it
// is not safe for concurrent use.
type Reader struct {
	user *windows.SID
	// known holds what is slow to read and cannot change while a process lives.
	known   map[Identity]knownProcess
	hostCPU cpuReading
	// lowMemory is a system object that says whether memory is short. Zero if it is not available.
	lowMemory windows.Handle
}

type knownProcess struct {
	mine      bool
	inspected bool
	gui       bool
	args      []string
}

// NewReader prepares reading.
func NewReader() (*Reader, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, fmt.Errorf("read the current user: %w", err)
	}
	const lowMemoryResourceNotification = 0
	notice, _, _ := procCreateMemoryNotice.Call(lowMemoryResourceNotification)
	return &Reader{user: user.User.Sid, lowMemory: windows.Handle(notice)}, nil
}

// BootID is empty on Windows, where the creation time is absolute and needs no boot ID.
func (r *Reader) BootID() string { return "" }

// Processes lists the processes of the current user. Command line and program type are slow to
// read, so they are only read for programs whose name inspect accepts.
func (r *Reader) Processes(inspect func(name string) bool) ([]Process, error) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, fmt.Errorf("list processes: %w", err)
	}
	defer windows.CloseHandle(snapshot)

	processes := make([]Process, 0, 128)
	known := make(map[Identity]knownProcess, len(r.known))
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		p, facts, err := r.read(&entry, inspect)
		if errors.Is(err, windows.ERROR_ACCESS_DENIED) || errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
			continue // it belongs to somebody else, or it has just ended
		} else if err != nil {
			// Leaving it out would look like an exit, so an incomplete table is an error.
			return nil, fmt.Errorf("read process %d: %w", entry.ProcessID, err)
		}
		known[p.Identity] = facts
		if facts.mine {
			processes = append(processes, p)
		}
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return nil, fmt.Errorf("list processes: %w", err)
	}
	r.known = known
	return processes, nil
}

func (r *Reader) read(entry *windows.ProcessEntry32, inspect func(string) bool) (Process, knownProcess, error) {
	handle, err := windows.OpenProcess(queryAccess, false, entry.ProcessID)
	if err != nil {
		return Process{}, knownProcess{}, err
	}
	defer windows.CloseHandle(handle)
	times, err := timesOf(handle)
	if err != nil {
		return Process{}, knownProcess{}, err
	}
	p := Process{
		Identity:  Identity{PID: int(entry.ProcessID), Start: times.start},
		Parent:    int(entry.ParentProcessID),
		Name:      programName(windows.UTF16ToString(entry.ExeFile[:])),
		StartedAt: times.startedAt,
		CPU:       times.cpu,
	}
	facts, seen := r.known[p.Identity]
	if !seen {
		facts.mine = r.owns(handle)
	}
	if facts.mine && !facts.inspected && inspect(p.Name) {
		facts.inspected = true
		facts.args = argumentsOf(handle)
		if path, err := imagePath(handle); err == nil {
			facts.gui = isGUI(path)
		}
	}
	p.Args, p.GUI = facts.args, facts.gui
	return p, facts, nil
}

// Memory measures one process. The open handle pins the process, so the PID cannot be reused
// between the check and the measurement.
func (r *Reader) Memory(id Identity) (Memory, error) {
	handle, err := openIdentity(id)
	if err != nil {
		return Memory{}, err
	}
	defer windows.CloseHandle(handle)
	return memoryOf(handle)
}

// Describe reads the facts about a process that do not change. Windows documents no way to read
// the working directory of another process.
func (r *Reader) Describe(id Identity) (Details, error) {
	handle, err := openIdentity(id)
	if err != nil {
		return Details{}, err
	}
	defer windows.CloseHandle(handle)
	path, err := imagePath(handle)
	return Details{Executable: path}, err
}

// GroupMemory is always nil. Only processes started inside a job have group accounting.
func (r *Reader) GroupMemory(string) *uint64 { return nil }

// openIdentity opens a process and checks that it is still the same one.
func openIdentity(id Identity) (windows.Handle, error) {
	handle, err := windows.OpenProcess(queryAccess, false, uint32(id.PID))
	if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return 0, ErrGone // no process has this PID
	} else if err != nil {
		return 0, fmt.Errorf("open process %d: %w", id.PID, err)
	}
	times, err := timesOf(handle)
	if err != nil || times.start != id.Start || hasEnded(handle) {
		windows.CloseHandle(handle)
		return 0, ErrGone
	}
	return handle, nil
}

// hasEnded reports whether a process is over. As long as anybody holds a handle to it, Windows
// still opens it and still answers questions about its memory.
func hasEnded(handle windows.Handle) bool {
	const stillActive = 259
	var code uint32
	return windows.GetExitCodeProcess(handle, &code) == nil && code != stillActive
}

func (r *Reader) owns(handle windows.Handle) bool {
	var token windows.Token
	if windows.OpenProcessToken(handle, windows.TOKEN_QUERY, &token) != nil {
		return false
	}
	defer token.Close()
	user, err := token.GetTokenUser()
	return err == nil && user.User.Sid.Equals(r.user)
}

type processTimes struct {
	start     uint64
	startedAt time.Time
	cpu       time.Duration
}

func timesOf(handle windows.Handle) (processTimes, error) {
	var created, exited, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(handle, &created, &exited, &kernel, &user); err != nil {
		return processTimes{}, err
	}
	return processTimes{
		start:     ticksOf(created),
		startedAt: time.Unix(0, created.Nanoseconds()).UTC(),
		cpu:       time.Duration(ticksOf(kernel)+ticksOf(user)) * 100,
	}, nil
}

func ticksOf(t windows.Filetime) uint64 {
	return uint64(t.HighDateTime)<<32 | uint64(t.LowDateTime)
}

// programName reduces a file name to what a person would type. Windows ignores case in names.
func programName(file string) string {
	return strings.TrimSuffix(strings.ToLower(filepath.Base(file)), ".exe")
}

func imagePath(handle windows.Handle) (string, error) {
	buffer := make([]uint16, windows.MAX_LONG_PATH)
	size := uint32(len(buffer))
	if err := windows.QueryFullProcessImageName(handle, 0, &buffer[0], &size); err != nil {
		return "", fmt.Errorf("read the path of the executable: %w", err)
	}
	return windows.UTF16ToString(buffer[:size]), nil
}

// isGUI reads the program type from the executable. Desktop apps share names with the CLIs: the
// Claude app and Claude Code are both "claude.exe". An unreadable file counts as not GUI, so that a
// real agent is never hidden by a failed read.
//
// debug/pe would also read the symbol table. For a program written in Go that takes 30 ms and more,
// and it would be repeated for each of its processes.
func isGUI(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	// The PE format fixes these places. The header starts where the number at 0x3C says, and the
	// program type is at the same place for 32 and 64 bits.
	var start [4]byte
	if _, err := file.ReadAt(start[:], 0x3C); err != nil {
		return false
	}
	var header [94]byte
	if _, err := file.ReadAt(header[:], int64(binary.LittleEndian.Uint32(start[:]))); err != nil {
		return false
	}
	return string(header[:4]) == "PE\x00\x00" && binary.LittleEndian.Uint16(header[92:]) == pe.IMAGE_SUBSYSTEM_WINDOWS_GUI
}

// argumentsOf reads the arguments of a process, or nil. This is the one query that Microsoft does
// not document. The documented alternative is WMI. See docs/adr/0008.
func argumentsOf(handle windows.Handle) []string {
	buffer := make([]byte, 4096)
	for range 3 {
		var needed uint32
		err := windows.NtQueryInformationProcess(handle, windows.ProcessCommandLineInformation,
			unsafe.Pointer(&buffer[0]), uint32(len(buffer)), &needed)
		if errors.Is(err, windows.STATUS_INFO_LENGTH_MISMATCH) && int(needed) > len(buffer) {
			buffer = make([]byte, needed)
			continue
		}
		if err != nil {
			return nil
		}
		line := (*windows.NTUnicodeString)(unsafe.Pointer(&buffer[0])).String()
		args, err := windows.DecomposeCommandLine(line)
		if err != nil || len(args) == 0 {
			return nil
		}
		return args[1:]
	}
	return nil
}

// memoryCounters is PROCESS_MEMORY_COUNTERS_EX2. The last two fields exist since Windows 10 22H2
// with the update of September 2023.
type memoryCounters struct {
	size                  uint32
	pageFaults            uint32
	peakWorkingSet        uintptr
	workingSet            uintptr
	quotaPeakPagedPool    uintptr
	quotaPagedPool        uintptr
	quotaPeakNonPagedPool uintptr
	quotaNonPagedPool     uintptr
	pagefileUsage         uintptr
	peakPagefileUsage     uintptr
	privateUsage          uintptr
	privateWorkingSet     uintptr
	sharedCommit          uint64
}

func memoryOf(handle windows.Handle) (Memory, error) {
	var counters memoryCounters
	full := uint32(unsafe.Sizeof(counters))
	short := uint32(unsafe.Offsetof(counters.privateWorkingSet))
	private := true
	err := queryMemory(handle, &counters, full)
	if err != nil {
		// Older systems reject the long structure.
		private = false
		counters = memoryCounters{}
		err = queryMemory(handle, &counters, short)
	}
	if err != nil {
		return Memory{}, fmt.Errorf("read process memory: %w", err)
	}
	m := Memory{
		Resident: new(uint64(counters.workingSet)),
		Commit:   new(uint64(counters.privateUsage)),
	}
	if private {
		m.Private = new(uint64(counters.privateWorkingSet))
	}
	return m, nil
}

func queryMemory(handle windows.Handle, counters *memoryCounters, size uint32) error {
	counters.size = size
	ok, _, err := procGetProcessMemoryInfo.Call(uintptr(handle), uintptr(unsafe.Pointer(counters)), uintptr(size))
	if ok == 0 {
		return err
	}
	return nil
}
