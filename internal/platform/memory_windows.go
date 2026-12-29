package platform

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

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

// GroupMemory is always nil. Only processes started inside a job have group accounting.
func (r *Reader) GroupMemory(string) *uint64 { return nil }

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
