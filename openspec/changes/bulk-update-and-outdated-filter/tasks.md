# Tasks

## 1. Three-line help

- [ ] 1.1 Regroup the Plugins tab help into the three lines of the key-help spec without the not yet working `f`, `U` and `A` hints, keep two lines on the MCP tab, and verify with tests on plugin, marketplace and MCP rows
- [ ] 1.2 Make `chromeLines` count the help lines of the active tab and mode, and verify with a test that the view is never taller than the terminal over tabs, name filter, focused input and open prompt

## 2. Bulk run and `U`

- [ ] 2.1 Extract the column reload from the `actionDoneMsg` handler into a helper and verify that the existing action tests pass unchanged
- [ ] 2.2 Add the bulk-run state (per-column queues, counters, step message, progress, summary) and verify with tests: order within a profile, parallel start across profiles, continue after failure and timeout, reload only after success or timeout, busy gating, first failure in the summary
- [ ] 2.3 Add `U` on plugin rows and verify with tests: only outdated user-scope installs, disabled installs, up to date, unknown latest, skipped and not-loaded counts, flag-like names, refusal during a run
- [ ] 2.4 Add `U` on marketplace rows and verify with tests: only configured profiles, unknown marketplace state, configured nowhere, stale flag cleared for an only marketplace
- [ ] 2.5 Show the `(U: all profiles)` hint and verify that `U` does nothing on the MCP tab and is typed as text in the filter input
- [ ] 2.6 Document `U` in the README keybinding tables, correct the README text that says actions edit only the selected profile, add the bulk-run constraints to CLAUDE.md, and verify the texts against the specs

## 3. Outdated view

- [ ] 3.1 Add the outdated filter to `internal/model` and verify with unit tests: any-profile rule, order, hidden count together with the name filter, dropped empty groups, input groups not modified
- [ ] 3.2 Add the `f` toggle and verify with tests: on and off, selection to the top, MCP tab, `esc` keeps the view, folds suspended and restored, survives reload and tab switch, row leaves after an update
- [ ] 3.3 Add the indicator, the input prompt and the empty-view line, and verify with tests: exact texts from the spec, no numbers while loading, row window height
- [ ] 3.4 Show the `f: outdated` / `f: show all` hint and hide the fold hint in the view, and verify with help tests
- [ ] 3.5 Document `f` in README.md and CLAUDE.md and verify the texts against the spec

## 4. Update all with `A`

- [ ] 4.1 Add the plan for all outdated installs among the filtered rows and verify with tests: no filter, name filter, outdated view, folded group, nothing to update
- [ ] 4.2 Add the confirmation prompt with the name list and verify with tests: counts, `y`, cancel, `ctrl+c`, 10-name limit, `+N more`, narrow width, same name in two marketplaces, unchanged view height
- [ ] 4.3 Show the `A: all outdated` hint and verify that every help line fits in 80 columns with all conditional hints shown
- [ ] 4.4 Document `A` in README.md and CLAUDE.md and verify the texts against the spec

## 5. Integration

- [ ] 5.1 Run `make build`, `make test` and `make lint` and verify that all pass
