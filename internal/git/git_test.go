package git

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestRepoRootFromCommonGitDirHandlesForwardSlashPath(t *testing.T) {
	root, ok := repoRootFromCommonGitDir("C:/Users/runner/AppData/Local/Temp/repo/.git")
	if !ok {
		t.Fatal("expected .git common dir to resolve to a repo root")
	}

	want := filepath.Clean(filepath.FromSlash("C:/Users/runner/AppData/Local/Temp/repo"))
	if root != want {
		t.Fatalf("expected repo root %q, got %q", want, root)
	}
}

func TestGetDefaultBranchFromDetachedLinkedWorktreeUsesMainRepoHead(t *testing.T) {
	base := t.TempDir()
	repoDir := filepath.Join(base, "repo")
	wtPath := filepath.Join(base, "worktree")

	mustGit(t, "", "init", "--initial-branch=main", repoDir)
	mustGit(t, repoDir, "config", "user.email", "test@test.com")
	mustGit(t, repoDir, "config", "user.name", "Test")
	mustGit(t, repoDir, "config", "init.defaultBranch", "wrong")
	if err := os.WriteFile(filepath.Join(repoDir, "README.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, repoDir, "add", ".")
	mustGit(t, repoDir, "commit", "-m", "initial")
	mustGit(t, repoDir, "worktree", "add", "--detach", wtPath, "main")

	branch, err := GetDefaultBranch(wtPath)
	if err != nil {
		t.Fatalf("GetDefaultBranch failed: %v", err)
	}
	if branch != "main" {
		t.Fatalf("expected default branch main from main repo HEAD, got %q", branch)
	}
}

func TestFindMainRepoRootFromLinkedWorktree(t *testing.T) {
	base := t.TempDir()
	base, err := filepath.EvalSymlinks(base)
	if err != nil {
		t.Fatal(err)
	}
	repoDir := filepath.Join(base, "repo")
	wtPath := filepath.Join(base, "worktree")

	mustGit(t, "", "init", "--initial-branch=main", repoDir)
	mustGit(t, repoDir, "config", "user.email", "test@test.com")
	mustGit(t, repoDir, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(repoDir, "README.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, repoDir, "add", ".")
	mustGit(t, repoDir, "commit", "-m", "initial")
	mustGit(t, repoDir, "worktree", "add", "--detach", wtPath, "main")

	mainRoot, err := FindMainRepoRootFrom(wtPath)
	if err != nil {
		t.Fatalf("FindMainRepoRootFrom failed: %v", err)
	}
	if mainRoot != repoDir {
		t.Fatalf("expected main repo root %s, got %s", repoDir, mainRoot)
	}
}

func TestRemoveCleanWorktreeRejectsDirtyWorktree(t *testing.T) {
	base := t.TempDir()
	repoDir := filepath.Join(base, "repo")
	wtPath := filepath.Join(base, "worktree")

	mustGit(t, "", "init", "--initial-branch=main", repoDir)
	mustGit(t, repoDir, "config", "user.email", "test@test.com")
	mustGit(t, repoDir, "config", "user.name", "Test")
	if err := os.WriteFile(filepath.Join(repoDir, "README.md"), []byte("hello\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit(t, repoDir, "add", ".")
	mustGit(t, repoDir, "commit", "-m", "initial")
	mustGit(t, repoDir, "worktree", "add", "--detach", wtPath, "main")

	dirtyPath := filepath.Join(wtPath, "uncommitted.txt")
	if err := os.WriteFile(dirtyPath, []byte("keep me\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := RemoveCleanWorktree(repoDir, wtPath); err == nil {
		t.Fatal("expected clean worktree removal to reject dirty worktree")
	}
	if _, err := os.Stat(dirtyPath); err != nil {
		t.Fatalf("expected dirty worktree to remain: %v", err)
	}
}

// shimSlowGit puts a fake `git` on PATH that stalls for a few seconds,
// simulating a stuck git subprocess.
func shimSlowGit(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("PATH shim script requires a POSIX shell")
	}
	shimDir := t.TempDir()
	script := "#!/bin/sh\nexec >/dev/null 2>&1\nPATH=/usr/bin:/bin\nsleep 3\n"
	if err := os.WriteFile(filepath.Join(shimDir, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", shimDir)
}

// setTestTimeouts overrides the package timeout tiers for one test.
func setTestTimeouts(t *testing.T, network, local time.Duration) {
	t.Helper()
	oldNetwork, oldLocal := networkTimeout, localTimeout
	t.Cleanup(func() {
		networkTimeout, localTimeout = oldNetwork, oldLocal
	})
	SetTimeouts(network, local)
}

func TestRunGitTimesOutAndPrintsHeartbeat(t *testing.T) {
	shimSlowGit(t)
	setTestTimeouts(t, time.Minute, 250*time.Millisecond)

	var heartbeats bytes.Buffer
	oldInterval, oldOutput := heartbeatInterval, heartbeatOutput
	heartbeatInterval, heartbeatOutput = 20*time.Millisecond, &heartbeats
	t.Cleanup(func() {
		heartbeatInterval, heartbeatOutput = oldInterval, oldOutput
	})

	_, err := runGit(t.TempDir(), "status")
	if err == nil {
		t.Fatal("expected stalled git to time out")
	}
	if !strings.Contains(err.Error(), "git status timed out after") {
		t.Fatalf("expected timeout error naming the command, got: %v", err)
	}
	if !strings.Contains(heartbeats.String(), "🌳 still running 'git status' (") {
		t.Fatalf("expected heartbeat output, got: %q", heartbeats.String())
	}
}

func TestRunGitNetworkUsesNetworkTimeout(t *testing.T) {
	shimSlowGit(t)
	setTestTimeouts(t, 250*time.Millisecond, time.Minute)

	_, err := runGitNetwork(t.TempDir(), "fetch", "origin")
	if err == nil {
		t.Fatal("expected stalled fetch to time out")
	}
	if !strings.Contains(err.Error(), "git fetch origin timed out after") {
		t.Fatalf("expected timeout error naming the command, got: %v", err)
	}
}

func TestRunGitTimeoutHintsAtStaleIndexLock(t *testing.T) {
	shimSlowGit(t)
	setTestTimeouts(t, time.Minute, 250*time.Millisecond)

	repoDir := t.TempDir()
	mainLock := filepath.Join(repoDir, ".git", "index.lock")
	worktreeLock := filepath.Join(repoDir, ".git", "worktrees", "wt", "index.lock")
	for _, lock := range []string{mainLock, worktreeLock} {
		if err := os.MkdirAll(filepath.Dir(lock), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(lock, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	_, err := runGit(repoDir, "checkout", "--detach")
	if err == nil {
		t.Fatal("expected stalled git to time out")
	}
	if !strings.Contains(err.Error(), "check for a stale index.lock under") {
		t.Fatalf("expected stale index.lock hint, got: %v", err)
	}
	for _, lock := range []string{mainLock, worktreeLock} {
		if !strings.Contains(err.Error(), lock) {
			t.Fatalf("expected hint to name %s, got: %v", lock, err)
		}
	}
}

func mustGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s failed: %v\n%s", strings.Join(args, " "), err, out)
	}
}
