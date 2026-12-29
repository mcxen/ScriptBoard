//go:build !ios

package boardhealth

import (
	"os"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var readUsage = sync.OnceValue(func() func(int32, int32, unsafe.Pointer) int32 {
	var call func(int32, int32, unsafe.Pointer) int32
	if sym, err := purego.Dlsym(purego.RTLD_DEFAULT, "proc_pid_rusage"); err == nil {
		purego.RegisterFunc(&call, sym)
	}
	return call
})

func ResidentBytes() uint64 {
	// rusage_info_v0 starts with a UUID, five counters, wired and resident bytes.
	var usage struct {
		UUID                                                                                     [16]byte
		User, System, Wakeups, PlatformWakeups, PageIns, Wired, Resident, Footprint, Start, Exit uint64
	}
	if call := readUsage(); call != nil && call(int32(os.Getpid()), 0, unsafe.Pointer(&usage)) == 0 {
		return usage.Resident
	}
	return 0
}
