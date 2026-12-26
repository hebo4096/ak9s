# Refresh list

Press **`r`** on the cluster list to reload clusters from Azure (shows loading state briefly).

## Sub-features

- `refresh-trigger` sets loading and re-fetches clusters.
- `refresh-status` clears loading when `clustersLoadedMsg` completes.

## How to get to it (user POV)

- Focus the cluster list (not command mode, not detail) and press `r`.

## Driving it with ak9s-verify

Preconditions:

- Cluster list or empty state visible.

- **Manual PTY.** Press `r` once; observe `Loading AKS clusters...` or loading flag in header, then return to `AKS Clusters` section.
- **Proof.** Transcript shows list header again after loading; optional compare row count before/after if clusters changed in Azure.

## Gotchas

- Refresh during `runningOps > 0` is suppressed by tick logic — wait for operations to finish before testing.
- Concurrent auto-refresh (30s tick) can overlap manual `r`; either is acceptable if list ends consistent.
