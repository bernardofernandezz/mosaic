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
