package shell

import (
	"runtime"
	"slices"
	"testing"
)

func TestBuildCommandSpawnsLoginShell(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("login shell flag applies to Unix shells only")
	}
	t.Setenv("SHELL", "/bin/zsh")

	cmd := buildCommand("/some/dir", []string{"TREEHOUSE_DIR=/some/dir"})

	wantArgs := []string{"/bin/zsh", "-l"}
	if !slices.Equal(cmd.Args, wantArgs) {
		t.Fatalf("expected argv %v, got %v", wantArgs, cmd.Args)
	}
	if cmd.Dir != "/some/dir" {
		t.Fatalf("expected dir /some/dir, got %q", cmd.Dir)
	}
	if !slices.Contains(cmd.Env, "TREEHOUSE_DIR=/some/dir") {
		t.Fatalf("expected env to contain TREEHOUSE_DIR, got %v", cmd.Env)
	}
}

func TestBuildCommandFallsBackToShAsLoginShell(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("login shell flag applies to Unix shells only")
	}
	t.Setenv("SHELL", "")

	cmd := buildCommand("/some/dir", nil)

	wantArgs := []string{"/bin/sh", "-l"}
	if !slices.Equal(cmd.Args, wantArgs) {
		t.Fatalf("expected argv %v, got %v", wantArgs, cmd.Args)
	}
}
