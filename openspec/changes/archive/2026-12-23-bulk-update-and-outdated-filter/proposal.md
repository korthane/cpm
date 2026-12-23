# Proposal

## Why

cpm shows which plugins are behind in which profiles, but updating them is one
key press per cell: a plugin installed in four profiles takes `u`, `→`, `u`,
`→`, and so on, and the outdated rows have to be found by eye in a long table.

## What Changes

- `U` on a plugin row updates that plugin in every profile where it is
  installed and outdated. On a marketplace row it updates that marketplace in
  every profile that has it configured. No confirmation, like `u`.
- `f` toggles a view with only the outdated plugins. It combines with the `/`
  name filter; `esc` still clears only the name filter.
- `A` updates every outdated plugin among the filtered rows, in all profiles,
  after a `y/n` prompt that names up to 10 of the plugins. It works with or
  without a filter.
- Bulk updates run in parallel across profiles and one after the other inside
  a profile, continue after a failure, show progress, and end with one summary.
- The Plugins tab help grows from two lines to three, grouped by purpose, and
  fits in 80 columns. `esc: clear filter` becomes `/: filter (esc: clear)`.
- `U` and `A` are the first actions that reach beyond the selected cell; the
  README statement that actions edit only the selected profile changes.

Out of scope: a `cpm update` command, bulk install/uninstall/enable/disable,
and bulk actions on the MCP tab.

## Capabilities

### New Capabilities

- `bulk-update`: updating a plugin or marketplace across profiles (`U`) and all
  outdated plugins at once (`A`), including confirmation, progress and result.
- `outdated-filter`: narrowing the Plugins tab to outdated plugins (`f`).
- `key-help`: which keys the help lines advertise, how they are grouped, and
  the width they must fit.

### Modified Capabilities

None: the project has no specs yet.

## Impact

- `internal/ui`: key handling, confirmation prompt, help lines, filter
  indicator, row window size, and a new bulk-run state.
- `internal/model`: a pure filter for outdated plugins next to the name filter.
- `README.md` and `CLAUDE.md`: keybindings and constraints.
- `internal/claudecli`: `RunError.Reason`, the error without the command line,
  for the summary of a bulk update.
- No new dependency; no change to `internal/cli` or `internal/config`.
