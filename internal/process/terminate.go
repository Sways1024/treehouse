package process

import (
	"fmt"
	"os"
	"time"

	gopsutilprocess "github.com/shirou/gopsutil/v4/process"
)

// TerminateWorktreeProcesses finds every process whose cwd is within the given
// worktree path (other than this process and its ancestors) and terminates
// them.
//
// On unix it sends SIGTERM, waits up to gracePeriod for processes to exit,
// SIGKILLs any survivors, then waits a bounded period for the killed
// processes to actually exit (a zombie awaiting its parent's reap counts as
// exited: it no longer holds a cwd or file descriptors). On windows it uses
// TerminateProcess and waits on each process handle up to gracePeriod.
//
// Returns the processes that were targeted and any of them still running when
// the final wait timed out, so callers can refuse to reuse the worktree.
// Errors if the initial scan or the protected-process filter fails; individual
// kill failures (e.g. process already gone) are swallowed.
func TerminateWorktreeProcesses(worktreePath string, gracePeriod time.Duration) (targeted, survivors []ProcessInfo, err error) {
	procs, err := FindTerminableProcesses(worktreePath)
	if err != nil {
		return nil, nil, err
	}
	if len(procs) == 0 {
		return nil, nil, nil
	}

	pids := make([]int32, len(procs))
	for i, p := range procs {
		pids[i] = p.PID
	}

	surviving := terminate(pids, gracePeriod)
	if len(surviving) > 0 {
		alive := make(map[int32]struct{}, len(surviving))
		for _, pid := range surviving {
			alive[pid] = struct{}{}
		}
		for _, p := range procs {
			if _, ok := alive[p.PID]; ok {
				survivors = append(survivors, p)
			}
		}
	}
	return procs, survivors, nil
}

// FindTerminableProcesses returns the processes TerminateWorktreeProcesses
// would target: every process whose cwd is inside the worktree except the
// current process and its ancestors, so a caller running from inside the
// worktree never counts itself.
func FindTerminableProcesses(worktreePath string) ([]ProcessInfo, error) {
	procs, err := FindProcessesInWorktree(worktreePath)
	if err != nil {
		return nil, err
	}
	return filterProtectedProcesses(procs, int32(os.Getpid()), parentPID)
}

func filterProtectedProcesses(procs []ProcessInfo, currentPID int32, lookupParent func(int32) (int32, error)) ([]ProcessInfo, error) {
	protected := map[int32]struct{}{
		currentPID: {},
	}

	for pid := currentPID; pid > 0; {
		parent, err := lookupParent(pid)
		if err != nil {
			// Without the full ancestor chain we cannot tell the caller's own
			// shell from a termination candidate, so nothing may be killed —
			// but the caller must be able to distinguish "nothing to kill"
			// from "the filter gave up".
			return nil, fmt.Errorf("could not resolve ancestry of process %d: %w", pid, err)
		}
		if parent <= 0 {
			break
		}
		if _, seen := protected[parent]; seen {
			break
		}
		protected[parent] = struct{}{}
		pid = parent
	}

	filtered := procs[:0]
	for _, proc := range procs {
		if _, skip := protected[proc.PID]; skip {
			continue
		}
		filtered = append(filtered, proc)
	}
	return filtered, nil
}

func parentPID(pid int32) (int32, error) {
	proc, err := gopsutilprocess.NewProcess(pid)
	if err != nil {
		return 0, err
	}
	return proc.Ppid()
}
