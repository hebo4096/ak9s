# AK9S verification map

Maintained recipes for user-visible AK9S behavior. Read this index before driving the TUI, then open the feature file for the journey.

## Baseline preconditions

- Repository builds with `ak9s-verify build`.
- `az login` (or equivalent) so `az account show` succeeds.
- `export PATH="$(pwd)/.cursor/skills/verify-ak9s/bin:$PATH"`.
- `export AK9S_VERIFY_RUN_ID="verify-$(date +%Y%m%d-%H%M%S)-$$"` for an isolated artifact directory.
- Run `ak9s-verify doctor` and require `doctor: ok`.
- Drive only instances started by `ak9s-verify drive` in this run (one PTY per recipe).

## Driving conventions

- Terminal size: harness sets `COLUMNS=120`, `LINES=40`, `TERM=xterm-256color`.
- Wait for text anchors (`AKS Clusters`, `Select Subscription`, etc.), not fixed sleeps, except the short post-command pause inside the harness.
- Slash-commands are literal (`/help`, not `help` without `/`).
- After mutations (when explicitly approved), prefer `az` read-back to confirm Azure state.
- Run `ak9s-verify cleanup` after each attempt; keep artifacts under `artifacts/<AK9S_VERIFY_RUN_ID>/`.

## Proof and skip reporting

- TUI proof is a **terminal transcript** (and optional screenshot from the operator's terminal emulator if needed).
- Include the feature id and entry point in the artifact name or a sidecar `run.json` note.
- If Azure auth fails, report `az account show` stderr — do not mark features verified.
- If the account has **zero** clusters, skip `cluster-detail` and document `No AKS clusters found` in Gotchas; do not fake data.
- If multiple subscriptions exist and auto-select is wrong, fail and record which subscription name was required.

## Feature entry contract

Each feature file: H1 title, one overview paragraph, then H2 sections `Sub-features`, `How to get to it (user POV)`, `Driving it with ak9s-verify`, `Gotchas`.

## Features

- [Command help overlay](./help.md) — `/help` lists commands (read-only, automated).
- [Cluster list](./cluster-list.md) — view loaded clusters or empty state (read-only).
- [Cluster detail](./cluster-detail.md) — Enter on a row, General section (read-only; needs ≥1 cluster).
- [Subscription selection](./subscription-select.md) — multi-subscription picker (manual or extend harness).
- [Refresh list](./refresh-list.md) — `r` reloads from Azure (read-only).
- [Vim-like detail search](./vim-search.md) — `/` search on detail + Ctrl+C during prompt (automated).
