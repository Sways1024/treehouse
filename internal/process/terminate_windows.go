//go:build windows

package process

import (
	"time"

	"golang.org/x/sys/windows"
)

func terminate(pids []int32, gracePeriod time.Duration) []int32 {
	// Windows has no graceful SIGTERM equivalent for arbitrary processes;
	// TerminateProcess is the standard way to end a process from outside it.
	// It only initiates termination, so wait on each process handle — bounded
	// overall by gracePeriod — before reporting the process gone.
	var survivors []int32
	deadline := time.Now().Add(gracePeriod)
	for _, pid := range pids {
		h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_TERMINATE, false, uint32(pid))
		if err != nil {
			continue
		}
		_ = windows.TerminateProcess(h, 1)
		wait := time.Until(deadline)
		if wait < 0 {
			wait = 0
		}
		event, err := windows.WaitForSingleObject(h, uint32(wait.Milliseconds()))
		if err != nil || event != windows.WAIT_OBJECT_0 {
			survivors = append(survivors, pid)
		}
		_ = windows.CloseHandle(h)
	}
	return survivors
}
