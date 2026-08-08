package process

import (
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
// Errors only if the initial scan fails; individual kill failures (e.g.
// process already gone) are swallowed.
func TerminateWorktreeProcesses(worktreePath string, gracePeriod time.Duration) (targeted, survivors []ProcessInfo, err error) {
	procs, err := FindProcessesInWorktree(worktreePath)
	if err != nil {
		return nil, nil, err
	}
	procs = filterProtectedProcesses(procs, int32(os.Getpid()), parentPID)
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

func filterProtectedProcesses(procs []ProcessInfo, currentPID int32, lookupParent func(int32) (int32, error)) []ProcessInfo {
	protected := map[int32]struct{}{
		currentPID: {},
	}

	for pid := currentPID; pid > 0; {
		parent, err := lookupParent(pid)
		if err != nil {
			return nil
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
	return filtered
}

func parentPID(pid int32) (int32, error) {
	proc, err := gopsutilprocess.NewProcess(pid)
	if err != nil {
		return 0, err
	}
	return proc.Ppid()
}
