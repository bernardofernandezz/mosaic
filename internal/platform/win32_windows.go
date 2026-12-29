package platform

import "golang.org/x/sys/windows"

// The functions that golang.org/x/sys does not have.
var (
	kernel32                 = windows.NewLazySystemDLL("kernel32.dll")
	procGetProcessMemoryInfo = kernel32.NewProc("K32GetProcessMemoryInfo")
	procGetPerformanceInfo   = kernel32.NewProc("K32GetPerformanceInfo")
	procGetSystemTimes       = kernel32.NewProc("GetSystemTimes")
	procCreateMemoryNotice   = kernel32.NewProc("CreateMemoryResourceNotification")
	procQueryMemoryNotice    = kernel32.NewProc("QueryMemoryResourceNotification")
)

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

// performanceInformation is PERFORMANCE_INFORMATION. Sizes are in pages.
type performanceInformation struct {
	size              uint32
	commitTotal       uintptr
	commitLimit       uintptr
	commitPeak        uintptr
	physicalTotal     uintptr
	physicalAvailable uintptr
	systemCache       uintptr
	kernelTotal       uintptr
	kernelPaged       uintptr
	kernelNonpaged    uintptr
	pageSize          uintptr
	handleCount       uint32
	processCount      uint32
	threadCount       uint32
}
