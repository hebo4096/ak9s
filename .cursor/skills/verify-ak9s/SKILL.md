---
name: verify-ak9s
description: Drive the AK9S Bubble Tea TUI against live Azure credentials to prove user-visible behavior. Use when verifying AK9S changes, TUI commands, or Azure list/detail flows locally.
---

# Verify AK9S

AK9S is a **terminal TUI** (not a web app). Verification builds the repo binary, opens a **disposable PTY session** per recipe, talks to **real Azure** via `DefaultAzureCredential` / `az login`, and saves terminal transcripts as proof.

**Secondary surfaces:** none in-repo (CLI binary only).

## Launch

From the repository root:

```sh
export PATH="$(pwd)/.cursor/skills/verify-ak9s/bin:$PATH"
export AK9S_VERIFY_RUN_ID="verify-$(date +%Y%m%d-%H%M%S)-$$"
ak9s-verify build
```

**Ready:** `ak9s-verify build` prints the path to `.cursor/skills/verify-ak9s/.bin/ak9s`.

There is no long-lived server. Each `ak9s-verify drive` starts AK9S in its own PTY (**120×40**, via `TIOCSWINSZ`), waits until the main view is usable, runs keys, then terminates the process.

**Azure:** first screen may show `Loading AKS clusters... (authenticating with Azure)` for up to a few minutes. With multiple subscriptions, the harness auto-selects the highlighted subscription with Enter.

**Teardown:** always run `ak9s-verify cleanup` after a drive (success or failure). It stops only PIDs recorded under `.cursor/skills/verify-ak9s/state/`.

## Doctor

```sh
ak9s-verify doctor
```

Passes when:

- `go version` works
- `az account show` succeeds (active login)
- `.cursor/skills/verify-ak9s/.bin/ak9s` exists
- no recorded verify PID is still running

Run doctor before every drive if auth, build, or a prior run might be stale.

## Drive

Harness: **`ak9s-verify`** (PTY via Python 3 `pty`).

Put the helper on `PATH` as in Launch. Read `.cursor/skills/verify-ak9s/features/README.md` and the feature file for the journey.

**Stable screen anchors** (plain text in the TUI):

| Anchor | Meaning |
|--------|---------|
| `Manage your AKS Clusters` | Logo / branding |
| `Select Subscription` | Multi-subscription picker |
| `AKS Clusters` | Cluster list loaded |
| `No AKS clusters found` | Empty list (still valid for read-only checks) |
| `Available Commands` | `/help` overlay open |
| `General` | Cluster detail view (after Enter on a row) |

**List keys:** `↑/k`, `↓/j`, `enter` (detail), `/` (command mode), `q` (quit from list), `r` (refresh).

**Command mode:** `/` opens with buffer `/`; type `help` + Enter → `/help`. Command line shows `tab: complete | enter: execute | esc: cancel`. Automated drives type `help` **one key at a time** so list bindings like `p` (page) do not fire mid-command.

Example — prove `/help` (read-only):

```sh
ak9s-verify drive --feature help --artifact help.txt
```

Do **not** run `/start`, `/stop`, or `/delete` in automated verification unless a feature file names a dedicated disposable cluster and explicit approval. Those paths mutate Azure.

## Evidence

Artifacts: `.cursor/skills/verify-ak9s/artifacts/<AK9S_VERIFY_RUN_ID>/`

**Proof standards:**

- Follow a **user** path (keys and slash-commands), not Go test hooks.
- Save the **transcript after the action**, including both the command effect and resulting view text.
- Read-only recipes (`help`, list, detail) are the default automation target.
- Mutation recipes must show **Azure-side effect** (portal, `az aks show`, etc.), not only TUI status text.

For `help`, the transcript must include `Available Commands` and `/start NAME/RG`.

## Cleanup

```sh
ak9s-verify cleanup
```

Removes recorded PTY sessions and `state/*/ak9s.pid`. **Does not** delete `artifacts/`. After cleanup, confirm proof files still exist:

```sh
ls -la ".cursor/skills/verify-ak9s/artifacts/${AK9S_VERIFY_RUN_ID}/"
```

Never `pkill ak9s` — only `ak9s-verify cleanup` or the PID files under `state/`.

## Helpers

| Command | Purpose |
|---------|---------|
| `ak9s-verify build` | `go build -o .cursor/skills/verify-ak9s/.bin/ak9s ./main.go` |
| `ak9s-verify doctor` | Toolchain + Azure login + binary + stale PID check |
| `ak9s-verify drive --feature <id>` | PTY recipe (`help` today) |
| `ak9s-verify cleanup` | Stop harness-started processes |

```sh
export PATH="$(pwd)/.cursor/skills/verify-ak9s/bin:$PATH"
```
