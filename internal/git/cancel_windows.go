//go:build windows

package git

import (
	"os/exec"
	"time"
)

// setupCancel keeps the default hard kill on Windows, where SIGTERM is not
// deliverable, but still bounds Wait after context cancellation.
func setupCancel(cmd *exec.Cmd) {
	cmd.WaitDelay = 5 * time.Second
}
