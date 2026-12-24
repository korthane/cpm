# Tasks

## 1. Version comparison

- [x] 1.1 Compare build metadata and pre-releases by the semver rules in `compareVersions` (`internal/model/matrix.go`); verify with a table test that covers every scenario of the `version-comparison` spec in both directions and the existing cases, where the cases of the old defects fail on the old code
- [x] 1.2 Test `MergeLatestVersions`, `LatestSource` and `ChangelogSource` with latest versions that differ only in build metadata, in both profile orders; verify that the first profile's spelling is kept and the source ranking is unchanged
- [x] 1.3 Accept build metadata in changelog headings (`internal/model/changelog.go`); verify with tests for a plain, a scoped and a bracketed heading, for a heading with both a pre-release and build metadata, and for a section outside the range
- [x] 1.4 Update the version rules in CLAUDE.md and the changelog heading rules in README.md and CLAUDE.md; verify that the texts match the spec

## 2. Results of claude commands

- [x] 2.1 Add the function that runs a command for its effect in `internal/claudecli`; verify with the real runner and stub scripts: exit 0 with the output held open succeeds and the child keeps running, exit 1 with the output held open fails with the printed message, `exec.ErrWaitDelay` with an ended context stays an error, and a nil result with an ended context stays a success
- [x] 2.2 Use it for the marketplace refresh; verify that a load is not stale and `cpm refresh` succeeds when the update returns `exec.ErrWaitDelay`
- [x] 2.3 Use it at the four mutation sites in `internal/ui/app.go`; verify with tests that a plugin update, a marketplace action, an MCP remove, a bulk step and an install after an implicit marketplace add all succeed on `exec.ErrWaitDelay`, that `exec.ErrWaitDelay` with an ended context stays uncertain, and that a nil result with an ended context still starts the install after an implicit marketplace add
- [x] 2.4 Test that the plugin, marketplace and MCP lists still fail on `exec.ErrWaitDelay`; verify that no server with a cut target appears
- [x] 2.5 Document the rule in CLAUDE.md; verify that no other caller discards the output of `Runner.Run`

## 3. Width of the latest column

- [x] 3.1 Divide the pinned column between names and versions, let marketplace rows run across the `latest` column, and keep their count when they are cut; verify at 80 columns with tests for the hidden, folded, long-name, long-version and long-marketplace scenarios that fail on the old code
- [x] 3.2 Keep the width of the name column independent of the scroll position; verify that its width and the position of `latest` in it do not change when the widest marketplace row, the widest version or the widest plugin name scrolls away
- [x] 3.3 Show `(stale)` above `latest` when the inline form does not fit; verify both forms, and that the same tight rows are cut identically with and without the mark
- [x] 3.4 Limit profile columns to the space beside the name column in `internal/ui/table.go`; verify on both tabs with a long profile path at 40, 60 and 80 columns that no table line is wider than the terminal, and at 60 columns that the path is cut while `latest`, a short version and the server name `plugin:playwright:playwright` are shown in full; the width check fails on the old code at 60 on both tabs
- [x] 3.5 Update README.md and CLAUDE.md for the cut rules and the stale mark; verify that the texts match the spec

## 4. Integration

- [x] 4.1 Run `make lint`, `make test` and `make build`; verify that all pass and that non-UI packages keep at least 80% coverage
