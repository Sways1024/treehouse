//go:build !windows

package git

import (
	"os/exec"
	"syscall"
	"time"
)

// setupCancel makes context cancellation deliver SIGTERM so git can remove
// its lock files on the way out (the default context kill is SIGKILL, which
// would itself strand index.lock). WaitDelay is the hard-kill backstop if
// git ignores the signal.
func setupCancel(cmd *exec.Cmd) {
	cmd.Cancel = func() error {
		return cmd.Process.Signal(syscall.SIGTERM)
	}
	cmd.WaitDelay = 5 * time.Second
}
