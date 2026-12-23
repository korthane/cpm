# Tasks

## 1. Three-line help

- [x] 1.1 Regroup the Plugins tab help into the three lines of the key-help spec without the not yet working `f`, `U` and `A` hints, keep two lines on the MCP tab, and verify with tests on plugin, marketplace and MCP rows
- [x] 1.2 Make `chromeLines` count the help lines of the active tab and mode, and verify with a test over tabs, name filter, focused input and open prompt that the view is never taller than the terminal, down to the lowest height that has room for one row
- [x] 1.3 Extend the narrow-terminal help test to all three lines with the change-link hint shown, in a terminal narrow enough to cut each line, and verify that it fails without the width cap on the second line
- [x] 1.4 Update the README and CLAUDE.md passages about the help lines, `esc: clear filter` and `chromeLines`, and verify with a search that no old text is left

## 2. Bulk run and `U`

- [x] 2.1 Extract the column reload from the `actionDoneMsg` handler into a helper and verify that the existing action tests pass unchanged
- [x] 2.2 Add the bulk-run state (per-column queues, counters, step message, progress, summary) and verify with tests: order within a profile, parallel start across profiles, continue after failure and timeout, reload only after success or timeout, busy gating, first failure in the summary, summary kept behind an open prompt (answered with `y` and with another key) and in front of another action's result, that result shown after `j` and after `tab` from the focused filter input, no leftover refusal after the run, progress never replacing a message
- [x] 2.3 Add `U` on plugin rows and verify with tests: only outdated user-scope installs, disabled installs, up to date, unknown latest, skipped and not-loaded counts, flag-like names, refusal during a run, nothing that can run (only skipped, only not loaded, marketplace state unknown) followed by a run that starts
- [x] 2.4 Add `U` on marketplace rows and verify with tests: only configured profiles, unknown marketplace state counted as skipped, busy profile, flag-like name, configured nowhere, stale flag cleared for an only marketplace
- [x] 2.5 Show the `(U: all profiles)` hint and verify that `U` does nothing on the MCP tab and is typed as text in the filter input
- [x] 2.6 Document `U` in the README keybinding tables, correct the README text that says actions edit only the selected profile, add the bulk-run constraints to CLAUDE.md, and verify the texts against the specs

## 3. Outdated view

- [x] 3.1 Add the outdated filter to `internal/model` and verify with unit tests: any-profile rule, order, hidden count together with the name filter, dropped empty groups, input groups not modified
- [x] 3.2 Add the `f` toggle and verify with tests: on and off, selection to the top, the highlighted plugin is the one an action targets, MCP tab, typed as text in the filter input on both tabs, `esc` keeps the view, folds suspended and restored, survives reload and tab switch, row leaves after an update
- [x] 3.3 Add the indicator, the input prompt and the empty-view line, and verify with tests: exact texts from the spec including unknown marketplaces in the empty-view line, input prefix per tab, cursor visible in a narrow terminal, no numbers while loading, row window height on both tabs; correct the `filterLine` comment that says errored columns suppress the counts
- [x] 3.4 Show the `f: outdated` / `f: show all` hint and hide the fold hint in the view, and verify with help tests
- [x] 3.5 Document `f` in README.md and CLAUDE.md, including the CLAUDE.md passages about `pluginGroups` as choke point and about the stored query as the only sign of an active filter, and verify the texts against the spec

## 4. Update all with `A`

- [x] 4.1 Add the plan for all outdated installs among the filtered rows and verify with tests: no filter, name filter, outdated view, folded group, nothing to update, only skipped installs, profile not loaded, marketplace state unknown, refusal during a run, MCP tab, typed as text in the filter input
- [x] 4.2 Add the confirmation prompt with the name list and verify with tests: counts, `y`, cancel, `ctrl+c`, 10-name limit, `+N more`, narrow width, same name in two marketplaces, unchanged view height
- [x] 4.3 Show the `A: all outdated` hint and verify that every help line fits in 80 columns with all conditional hints shown
- [x] 4.4 Document `A` in README.md and CLAUDE.md and verify the texts against the spec

## 5. Integration

- [x] 5.1 Run `make build`, `make test` and `make lint` and verify that all pass
