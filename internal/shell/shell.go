package shell

import (
	"os"
	"os/exec"
	"runtime"
)

func Spawn(dir string, env []string) (int, error) {
	cmd := buildCommand(dir, env)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode(), nil
		}
		return 1, err
	}
	return 0, nil
}

// buildCommand constructs the subshell command. On Unix the shell runs as a
// login shell (-l) so the user's profile chain (/etc/zprofile, ~/.zprofile,
// ~/.profile — where PATH extensions live) is sourced, matching how terminal
// emulators spawn shells. Interactivity is left to the shell's own tty
// detection. Windows %COMSPEC% has no equivalent flag and is spawned bare.
func buildCommand(dir string, env []string) *exec.Cmd {
	shellPath := os.Getenv("SHELL")
	if shellPath == "" {
		if runtime.GOOS == "windows" {
			shellPath = os.Getenv("COMSPEC")
			if shellPath == "" {
				shellPath = "cmd.exe"
			}
		} else {
			shellPath = "/bin/sh"
		}
	}

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command(shellPath)
	} else {
		cmd = exec.Command(shellPath, "-l")
	}
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	return cmd
}
