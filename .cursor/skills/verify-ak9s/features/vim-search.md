# Vim-like detail search

On **cluster/release detail**, `/` opens forward search, `?` backward search, `n` / `N` next/prev match. **Ctrl+C while the search prompt is open** only cancels that input (same as Esc). **Ctrl+C on detail with no search prompt** returns to the list. **Ctrl+C in list command mode** (`/` on clusters) cancels command input.

## Sub-features

- `search-slash` — `/` then query + Enter highlights matches (e.g. cluster name).
- `search-ctrlc` — on detail after search, Ctrl+C shows list (`enter: details`) without exiting the app.
- `command-ctrlc` — partial `/h` then Ctrl+C clears command mode.

## How to get to it (user POV)

- Open a cluster with Enter on the list, press `/`, type a substring of visible detail text, press Enter.

## Driving it with ak9s-verify

Preconditions: ≥1 AKS cluster, cluster list ready.

Automated recipe: `ak9s-verify drive --feature vim-search`.

## Gotchas

- On **Clusters** list, `/` opens **command mode** (`/help`), not vim search — search is only on detail/release detail.
- Typing `/` in command mode is not the same as detail search.
