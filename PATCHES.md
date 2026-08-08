# Local patches (Sways1024 fork)

This branch (`patched`) is upstream `v2.1.1` (commit `939cb59`) plus six bug fixes on
three branches:

| Branch | Upstream issues | Fix |
| --- | --- | --- |
| `fix/lease-lifecycle` | [#79](https://github.com/kunchenguid/treehouse/issues/79), [#66](https://github.com/kunchenguid/treehouse/issues/66) | `get` never resets a reclaimed slot whose HEAD carries unlanded commits (fail-closed ancestry check against the reset target). Leases now record holder process identity; `status` shows "holder gone", and `prune` (only) may reclaim a dead-holder lease that is clean, merged, and idle. |
| `fix/return-termination` | [#81](https://github.com/kunchenguid/treehouse/issues/81), [#82](https://github.com/kunchenguid/treehouse/issues/82) | Termination waits (zombie-aware) for killed processes before git runs, on Unix and Windows. `return` re-scans after killing and refuses to reset while filtered survivors remain — the slot stays held instead of being contaminated. |
| `fix/git-timeouts-shell` | [#64](https://github.com/kunchenguid/treehouse/issues/64), [#61](https://github.com/kunchenguid/treehouse/issues/61) | Every git call is bounded (network 120s — `git_network_timeout_secs` in treehouse.toml — local 60s), SIGTERM-first so git cleans its lock files, with a stderr heartbeat after 10s and a stale `index.lock` hint on timeout. Subshells spawn as login shells (`$SHELL -l`) so Homebrew/Nix PATH, starship, and compinit work. |

Known semantics note: a lease taken by a short-lived CLI call (`path=$(treehouse get --lease)`)
records the CLI process as holder, so it shows "holder gone" immediately. The tree stays
protected while any process runs inside it, or while it is dirty or carries unlanded commits;
only a clean, merged, idle leased tree can be pruned, which loses the reservation, never work.

## Setup on a new Mac

```sh
brew install go
git clone https://github.com/Sways1024/treehouse.git
cd treehouse
git checkout patched
make build                       # or: go build -o bin/treehouse .
cp bin/treehouse /opt/homebrew/bin/

cd /path/to/your/repo && treehouse   # pooled worktree + subshell
```

Verify with `go test ./...` (green as of this branch's creation).

## Keeping up with upstream

Fork is canonical (same policy as no-mistakes): rebase onto upstream only if needed.

```sh
git fetch origin && git checkout patched && git rebase origin/main && go test ./...
```
