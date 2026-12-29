package platform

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

// cpuTimes are totals of all CPUs since the system started. The unit differs between systems.
type cpuTimes struct{ busy, total uint64 }

// busyPercent returns the busy share since an earlier reading, or nil if there is none.
func (t cpuTimes) busyPercent(before cpuTimes) *float64 {
	if before.total == 0 || t.total <= before.total {
		return nil
	}
	return new(100 * float64(t.busy-before.busy) / float64(t.total-before.total))
}
