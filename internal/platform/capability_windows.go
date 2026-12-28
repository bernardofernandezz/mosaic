package platform

import "golang.org/x/sys/windows"

// Capabilities probes what this machine offers.
func Capabilities() []Capability {
	answers := map[string]Capability{
		"process.discovery":   used("processes of your user, from the system's process snapshot"),
		"process.scripts":     {Platform: Partial, InUse: true, Detail: "the script name comes from a query that Microsoft does not document. Without it, only the program name is matched"},
		"process.project":     unsupported("Windows documents no way to read the working directory of another process"),
		"memory.resident":     used("working set. Shared pages are counted once per process"),
		"memory.proportional": unsupported("Windows does not divide shared pages between processes"),
		"memory.private":      unsupported("needs Windows 10 22H2 or later, with the update of September 2023"),
		"memory.commit":       used("private commit, which is what a job limit counts. Can be far above resident memory"),
		"memory.swap":         unsupported("Windows does not report paged-out memory per process"),
		"memory.group":        {Platform: Partial, Detail: "a job counts memory, but only for processes started inside it"},
		"cpu.usage":           {Platform: Partial, InUse: true, Detail: "time of running processes. Children that end between two scans are missed"},
		"pressure":            {Platform: Partial, InUse: true, Detail: "a low-memory signal from the system. There are no averages"},
		"storage.usage":       used("size of directories and free disk space"),

		"limit.memory.soft": unsupported("a job has no limit that slows a group down. It can only cap the working set of each process"),
		"limit.memory.hard": available("job memory limit: an allocation that would cross the limit fails. The system kills nothing"),
		"limit.cpu":         available("job CPU rate: the group is held to a share of CPU time"),
		"limit.processes":   available("job process limit: a process beyond the limit is ended as it starts"),
		"freeze":            unsupported("Windows documents no way to suspend a group of processes"),
		"reclaim":           {Platform: Partial, Detail: "EmptyWorkingSet: moves pages out of memory. Commit stays the same"},
		"terminate.group":   available("TerminateJobObject: ends every process of the job at once"),
	}
	if m, err := memoryOf(windows.CurrentProcess()); err == nil && m.Private != nil {
		answers["memory.private"] = used("private working set: pages in memory that only this process uses")
	}
	return inOrder(answers)
}
