package boardhealth

import (
	"syscall"
	"unsafe"
)

var memoryInfo = syscall.NewLazyDLL("kernel32.dll").NewProc("K32GetProcessMemoryInfo")

func ResidentBytes() uint64 {
	var counters struct {
		Size, Faults     uint32
		Peak, WorkingSet uintptr
		QuotaAndPagefile [6]uintptr
	}
	if memoryInfo.Find() != nil {
		return 0
	}
	counters.Size = uint32(unsafe.Sizeof(counters))
	// GetCurrentProcess() pseudo handle.
	ok, _, _ := memoryInfo.Call(^uintptr(0), uintptr(unsafe.Pointer(&counters)), uintptr(counters.Size))
	if ok == 0 {
		return 0
	}
	return uint64(counters.WorkingSet)
}
