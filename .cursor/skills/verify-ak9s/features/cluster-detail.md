# Cluster detail

Press **Enter** on a highlighted cluster to open scrollable detail sections starting with **General** (name, resource group, Kubernetes version, power state).

## Sub-features

- `detail-open` from list via Enter.
- `detail-general` shows name, RG, subscription, location.
- `detail-back` returns to list with `q` or Esc/backspace per view state.

## How to get to it (user POV)

- On the cluster list, move with `↑/↓` and press `enter` on a cluster.

## Driving it with ak9s-verify

Preconditions:

- Active subscription contains **at least one** AKS cluster.
- Cluster list is visible (`AKS Clusters` with rows).

- **Manual PTY.** From list, press `enter`. Wait for section title `General` and cluster name matching the selected row.
- **Proof.** Transcript includes `General` and the cluster `Name` field value.
- **Return.** Press `q` to quit app or navigate back per on-screen hints.

## Gotchas

- **Unreachable** when the account has zero clusters — report failure reason `No AKS clusters found`; do not skip by faking Enter.
- Detail fetches extra Azure metadata asynchronously for errors; `Operation Error` may appear later — wait before asserting success fields only.
