# Cluster list

After subscription selection, AK9S shows the **AKS Clusters** table (or an empty-state message) with power state, version, and location columns.

## Sub-features

- `list-load` populates rows from Azure for the active subscription.
- `list-empty` shows `No AKS clusters found` when the subscription has no clusters.
- `list-nav` moves selection with `↑/k` and `↓/j`.

## How to get to it (user POV)

- Launch `ak9s` and wait past `Loading AKS clusters...`.
- If prompted, choose a subscription with Enter.
- Land on the list with section header `AKS Clusters`.

## Driving it with ak9s-verify

Preconditions:

- Same as [help.md](./help.md) baseline (doctor + build + Azure login).

- **Manual PTY (not yet a `drive` recipe).** After main view appears, capture the screen buffer; require either column header `CLUSTER` (see list header row) or `No AKS clusters found`.
- **Proof.** Transcript shows `AKS Clusters` and at least one data row **or** the empty-state line.
- **Optional cross-check.** `az aks list -o table` in the same subscription should align row counts (not required for empty list).

## Gotchas

- Auto-refresh every 30s can rewrite the list during manual capture; prefer a fresh PTY or pause briefly after load stabilizes.
- Multi-subscription tenants: wrong subscription shows a different cluster set — note subscription name in the header strip.
