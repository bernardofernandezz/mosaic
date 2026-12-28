// Package platform reads the operating system: processes, memory, pressure and capabilities.
//
// It is the only package that does, it never changes anything, and it knows nothing about agents.
// Each supported system has its own files behind the same names.
package platform

import (
	"errors"
	"time"
)

// ErrGone means that the process ended, or that its PID now belongs to another process.
var ErrGone = errors.New("the process has ended")

// Identity names one process. A PID alone does not, because the system reuses it.
type Identity struct {
	PID int `json:"pid"`
	// Start is in clock ticks since boot on Linux, so it is only unique together with the boot ID.
	// On Windows it is the creation time in units of 100 ns.
	Start uint64 `json:"start"`
}

// Process is one entry of the process table, limited to processes of the current user.
type Process struct {
	Identity
	// Parent is the PID the system reports. It is a real parent only if that process started no
	// later than this one.
	Parent int
	// Name is the program name as a person would type it: without a directory and without ".exe".
	Name string
	// Args are the arguments after the program name. They can hold prompts and secrets. Use them
	// to recognise a program, and never store, log or return them.
	Args []string
	// Group is the cgroup path. Empty on Windows.
	Group     string
	StartedAt time.Time
	CPU       time.Duration
	// ReapedCPU is the CPU time of finished children that this process waited for, including their
	// own finished children. Always zero on Windows.
	ReapedCPU time.Duration
	// Zombie marks a process that ended and that its parent has not collected.
	Zombie bool
	// GUI marks a Windows program without a console.
	GUI bool
}

// Details are facts about one process that are only worth reading once.
type Details struct {
	Executable string
	// Directory is the working directory. Empty where the system does not tell.
	Directory string
}

// Memory holds one value per way of counting. A nil field was not measured, which is not zero.
// Values of different fields must never be added together. See docs/adr/0005.
type Memory struct {
	Resident     *uint64 `json:"resident_bytes"`
	Proportional *uint64 `json:"proportional_bytes"`
	Private      *uint64 `json:"private_bytes"`
	Commit       *uint64 `json:"commit_bytes"`
	Swap         *uint64 `json:"swap_bytes"`
	Cgroup       *uint64 `json:"cgroup_bytes"`
}

// Add sums each field separately. Cgroup is left alone, because it already covers a whole group.
func (m *Memory) Add(other Memory) {
	add := func(total **uint64, value *uint64) {
		if value == nil {
			return
		}
		if *total == nil {
			*total = new(uint64)
		}
		**total += *value
	}
	add(&m.Resident, other.Resident)
	add(&m.Proportional, other.Proportional)
	add(&m.Private, other.Private)
	add(&m.Commit, other.Commit)
	add(&m.Swap, other.Swap)
}

// Main returns the best measure for "how much would ending this return", and its name. It is the
// one that tables show.
func (m Memory) Main() (measure string, bytes *uint64) {
	switch {
	case m.Proportional != nil:
		return "proportional", m.Proportional
	case m.Private != nil:
		return "private", m.Private
	default:
		return "resident", m.Resident
	}
}

// Host describes the whole machine, or the virtual machine under WSL2.
type Host struct {
	CPUs int `json:"cpus"`
	// CPUPercent is the busy share of all CPUs since the previous reading. Nil on the first one.
	CPUPercent      *float64 `json:"cpu_percent"`
	MemoryTotal     uint64   `json:"memory_total_bytes"`
	MemoryAvailable uint64   `json:"memory_available_bytes"`
	// Swap exists on Linux, commit on Windows. They are not the same thing.
	SwapTotal   *uint64 `json:"swap_total_bytes"`
	SwapUsed    *uint64 `json:"swap_used_bytes"`
	CommitLimit *uint64 `json:"commit_limit_bytes"`
	CommitUsed  *uint64 `json:"commit_used_bytes"`
	// Pressure is nil where the system has no such averages.
	Pressure *Pressure `json:"pressure"`
	// MemoryLow is the only pressure signal that Windows documents. Nil on Linux.
	MemoryLow *bool `json:"memory_low"`
}

// Pressure is the share of the last ten seconds, in percent, in which some or all tasks waited for
// a resource (Linux PSI, avg10).
type Pressure struct {
	CPUSome    float64 `json:"cpu_some_percent"`
	MemorySome float64 `json:"memory_some_percent"`
	MemoryFull float64 `json:"memory_full_percent"`
	IOSome     float64 `json:"io_some_percent"`
	IOFull     float64 `json:"io_full_percent"`
}

// Environment says where MOSAIC runs.
type Environment struct {
	OS   string `json:"os"`
	Arch string `json:"arch"`
	// Kind is "native", "wsl1" or "wsl2".
	Kind    string `json:"environment"`
	Version string `json:"version"`
	// Elevated is true for root and for an elevated administrator. MOSAIC needs neither.
	Elevated bool `json:"elevated"`
	// Notes are limitations of this environment, one sentence each.
	Notes []string `json:"notes"`
}

// Support is what a system offers for one capability.
type Support string

// The three possible answers.
const (
	Supported   Support = "supported"
	Partial     Support = "partial"
	Unsupported Support = "unsupported"
)

// Capability is one operation, with what it really does on this machine. See docs/adr/0004.
type Capability struct {
	Name string `json:"name"`
	// Platform says what this machine offers. It is probed, not derived from the system's name.
	Platform Support `json:"platform"`
	// InUse says whether this version of MOSAIC uses it.
	InUse bool `json:"in_use"`
	// Detail states the exact effect, or why it is missing.
	Detail string `json:"detail"`
}

// capabilityNames is the order in which every system reports, so that no system can omit one.
var capabilityNames = []string{
	"process.discovery", "process.scripts", "process.project",
	"memory.resident", "memory.proportional", "memory.private", "memory.commit", "memory.swap", "memory.group",
	"cpu.usage", "pressure", "storage.usage",
	"limit.memory.soft", "limit.memory.hard", "limit.cpu", "limit.processes",
	"freeze", "reclaim", "terminate.group",
}

// inOrder puts the answers of one system into the common order. A missing answer is reported as
// unsupported instead of being left out.
func inOrder(answers map[string]Capability) []Capability {
	list := make([]Capability, 0, len(capabilityNames))
	for _, name := range capabilityNames {
		c, ok := answers[name]
		if !ok {
			c = Capability{Platform: Unsupported, Detail: "MOSAIC has no answer for this system"}
		}
		c.Name = name
		list = append(list, c)
	}
	return list
}

func used(detail string) Capability {
	return Capability{Platform: Supported, InUse: true, Detail: detail}
}

func available(detail string) Capability {
	return Capability{Platform: Supported, Detail: detail}
}

func unsupported(reason string) Capability {
	return Capability{Platform: Unsupported, Detail: reason}
}
