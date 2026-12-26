# Command help overlay

Slash-command `/help` opens an in-TUI cheat sheet of available operations without changing Azure resources.

## Sub-features

- `help-open` opens the overlay from the cluster list.
- `help-content` lists start/stop/delete, bulk variants, `/switch`, and tab completion hint.
- `help-readonly` does not enqueue Azure mutations.

## How to get to it (user POV)

- From the cluster list (or empty list), press `/`, type `help`, press Enter (executes `/help`).
- Alternatively type `/help` in one go from command mode: press `/` then `help` then Enter.

## Driving it with ak9s-verify

Preconditions:

- `ak9s-verify doctor` reports `doctor: ok`.
- `ak9s-verify build` has produced `.cursor/skills/verify-ak9s/.bin/ak9s`.

- **Automated recipe.** Run `ak9s-verify drive --feature help --artifact help.txt`. Harness waits for `AKS Clusters` or `No AKS clusters found` (selects subscription if `Select Subscription` appears), sends `/help`, waits for `Available Commands`.
- **Proof.** File `.cursor/skills/verify-ak9s/artifacts/<AK9S_VERIFY_RUN_ID>/help.txt` contains `Available Commands` and `/start NAME/RG`.
- **Teardown.** Run `ak9s-verify cleanup`. Confirm `help.txt` still exists.

## Gotchas

- Azure auth errors show `Error:` with `r: retry | q: quit` — fix credentials before re-running.
- Loading can take minutes on cold token fetch; harness timeout is 180s to reach the main view.
- Help text says "Press any key to close" but the overlay clears mainly when another command runs; quitting with `q` is fine for verification.
- ANSI color sequences appear in transcripts; assert on plain substrings, not lipgloss width.
