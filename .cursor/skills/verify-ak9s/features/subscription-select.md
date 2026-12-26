# Subscription selection

Tenants with **multiple** Azure subscriptions see `Select Subscription` before the cluster list. Single-subscription accounts skip this screen automatically.

## Sub-features

- `sub-prompt` lists subscription display names and IDs.
- `sub-select` commits highlighted row with Enter or Space.
- `sub-switch` later via `/switch` command returns to this picker.

## How to get to it (user POV)

- Launch `ak9s` with multiple subscriptions on the account.
- Or from the list, type `/switch` + Enter.

## Driving it with ak9s-verify

Preconditions:

- Azure identity can list more than one subscription (`az account list` length > 1).

- **Harness behavior.** `ak9s-verify drive` presses Enter on the default cursor row when `Select Subscription` appears.
- **Manual proof.** Transcript shows `Select Subscription` before list, then `AKS Clusters` after Enter.
- **`/switch` recipe.** Not automated; manual PTY only until a dedicated `drive --feature subscription-switch` exists.

## Gotchas

- Auto-select may not match the subscription you use for manual testing — specify target subscription name in run notes when it matters.
- Wrong subscription invalidates cluster-list and detail proofs for that run.
