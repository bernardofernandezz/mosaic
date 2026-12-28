package platform

import (
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

type cpuReading struct{ busy, total uint64 }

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

// Host reads the state of the machine.
func (r *Reader) Host() (Host, error) {
	info := performanceInformation{size: uint32(unsafe.Sizeof(performanceInformation{}))}
	ok, _, err := procGetPerformanceInfo.Call(uintptr(unsafe.Pointer(&info)), uintptr(info.size))
	if ok == 0 {
		return Host{}, fmt.Errorf("read host memory: %w", err)
	}
	page := uint64(info.pageSize)
	host := Host{
		CPUs:            runtime.NumCPU(),
		MemoryTotal:     uint64(info.physicalTotal) * page,
		MemoryAvailable: uint64(info.physicalAvailable) * page,
		CommitLimit:     new(uint64(info.commitLimit) * page),
		CommitUsed:      new(uint64(info.commitTotal) * page),
		MemoryLow:       r.memoryLow(),
	}
	if now, ok := readHostCPU(); ok {
		if before := r.hostCPU; before.total != 0 && now.total > before.total {
			host.CPUPercent = new(100 * float64(now.busy-before.busy) / float64(now.total-before.total))
		}
		r.hostCPU = now
	}
	return host, nil
}

func (r *Reader) memoryLow() *bool {
	if r.lowMemory == 0 {
		return nil
	}
	var low int32
	if ok, _, _ := procQueryMemoryNotice.Call(uintptr(r.lowMemory), uintptr(unsafe.Pointer(&low))); ok == 0 {
		return nil
	}
	return new(low != 0)
}

func readHostCPU() (cpuReading, bool) {
	var idle, kernel, user windows.Filetime
	ok, _, _ := procGetSystemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user)))
	if ok == 0 {
		return cpuReading{}, false
	}
	// Kernel time includes idle time.
	total := ticksOf(kernel) + ticksOf(user)
	return cpuReading{busy: total - ticksOf(idle), total: total}, true
}

// ReadEnvironment says where MOSAIC runs and what that limits.
func ReadEnvironment() Environment {
	v := windows.RtlGetVersion()
	return Environment{
		OS:       runtime.GOOS,
		Arch:     runtime.GOARCH,
		Kind:     "native",
		Version:  fmt.Sprintf("%d.%d.%d", v.MajorVersion, v.MinorVersion, v.BuildNumber),
		Elevated: windows.GetCurrentProcessToken().IsElevated(),
		Notes:    []string{"agents inside WSL are not visible here. Run MOSAIC inside WSL to see them"},
	}
}

// FreeSpace returns what the current user can still write to the disk that holds a path.
func FreeSpace(path string) (uint64, error) {
	directory, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, fmt.Errorf("read free disk space: %w", err)
	}
	var free uint64
	if err := windows.GetDiskFreeSpaceEx(directory, &free, nil, nil); err != nil {
		return 0, fmt.Errorf("read free disk space: %w", err)
	}
	return free, nil
}
