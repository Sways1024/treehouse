//go:build !windows

package process

import (
	"syscall"
	"time"

	gopsutilprocess "github.com/shirou/gopsutil/v4/process"
)

// killReapWait bounds how long terminate waits after SIGKILL for its targets
// to actually exit. SIGKILL cannot be resisted, so this only covers scheduler
// delay; a process that somehow persists degrades to being reported as a
// survivor instead of hanging the caller.
const killReapWait = 2 * time.Second

func terminate(pids []int32, gracePeriod time.Duration) []int32 {
	for _, pid := range pids {
		_ = syscall.Kill(int(pid), syscall.SIGTERM)
	}

	deadline := time.Now().Add(gracePeriod)
	for time.Now().Before(deadline) {
		if !anyAlive(pids) {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}

	for _, pid := range pids {
		if isAlive(pid) {
			_ = syscall.Kill(int(pid), syscall.SIGKILL)
		}
	}

	// SIGKILL delivery is asynchronous: the kernel ends the process some time
	// after the signal is sent. Wait until every target is dead or a zombie
	// before returning, so callers can run git in the worktree without racing
	// a dying process. A zombie counts as dead here: it has already released
	// its cwd and file descriptors, and reaping it is its parent's job —
	// waiting for that would deadlock when the targets are children of the
	// calling process.
	reapDeadline := time.Now().Add(killReapWait)
	for time.Now().Before(reapDeadline) {
		if len(runningPIDs(pids)) == 0 {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return runningPIDs(pids)
}

// isAlive uses signal 0 which validates process existence without signaling it.
func isAlive(pid int32) bool {
	return syscall.Kill(int(pid), 0) == nil
}

func anyAlive(pids []int32) bool {
	for _, pid := range pids {
		if isAlive(pid) {
			return true
		}
	}
	return false
}

// isRunning reports whether pid refers to a process that has not yet exited.
// Signal 0 succeeds for zombies (killed but not yet reaped by their parent),
// so isAlive alone would count them; a zombie holds no cwd or descriptors and
// cannot interfere with the worktree, so it is treated as exited.
func isRunning(pid int32) bool {
	if !isAlive(pid) {
		return false
	}
	proc, err := gopsutilprocess.NewProcess(pid)
	if err != nil {
		return false
	}
	statuses, err := proc.Status()
	if err != nil {
		// Signalable but status unreadable: assume it is still running.
		return true
	}
	for _, status := range statuses {
		if status == gopsutilprocess.Zombie {
			return false
		}
	}
	return true
}

func runningPIDs(pids []int32) []int32 {
	var running []int32
	for _, pid := range pids {
		if isRunning(pid) {
			running = append(running, pid)
		}
	}
	return running
}
