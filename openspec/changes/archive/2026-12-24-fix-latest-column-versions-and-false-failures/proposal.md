# Proposal

## Why

Three old defects make cpm show wrong or missing information. In an 80-column terminal a long marketplace row hides the latest version of every plugin, and the outdated view (`f`) now makes that easy to hit. Versions with a pre-release or build part are ordered wrongly, and a change that `claude` completed can be reported as failed without reloading the profile.

## What Changes

- The Plugins tab keeps the `latest` column readable: marketplace rows no longer push it off the screen, long plugin names are cut instead of the version, and a cut marketplace row keeps its count (`(+2 hidden)`, `(3 plugins)`).
- In terminals narrower than about 70 columns a long profile path no longer pushes the name column off the screen.
- `(stale)` moves to the line above `latest` when `latest (stale)` does not fit beside the names.
- Versions are ordered by the semver precedence rules: build metadata (`+…`) is ignored and pre-release identifiers are compared one by one. Versions with fewer or more than three numbers keep working, and very large numbers are ordered correctly.
- `cpm outdated --changelog` recognizes headings with build metadata, such as `## 0.9.0+1`.
- A change (install, update, remove, marketplace refresh) whose `claude` process ended successfully counts as done even when a child process keeps the output open. Commands whose output cpm reads keep reporting an error, because that output can be incomplete.

## Capabilities

### New Capabilities

- `plugin-table`: how the Plugins tab shares its width between names and the latest version.
- `version-comparison`: how cpm recognizes and orders plugin versions.
- `claude-commands`: how cpm judges the result of a `claude` command it ran.

### Modified Capabilities

- `outdated-filter`: the count of hidden plugins on a marketplace row gets an exception for terminals that are too narrow to show it.

## Impact

- `internal/ui/app.go` and `internal/ui/table.go` (pinned column of the Plugins tab, and the first profile column on both tabs), and the four places in `app.go` that run a change.
- `internal/model/matrix.go` (version order, also used by `cpm outdated`, change links and changelog excerpts) and `internal/model/changelog.go` (heading pattern).
- `internal/claudecli` (a way to run a command for its effect only, used by the marketplace refresh too).
- README.md and CLAUDE.md. No new dependency, no change to flags, keys or JSON output.
