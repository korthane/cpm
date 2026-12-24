# Design

## Context

See proposal.md for the motivation. What shapes the approach:

- `pinnedGroupColumn` (`internal/ui/app.go`) joins name and version into one string per row, padded to the widest name of all rows. `comparisonTable.render` (`internal/ui/table.go`) then caps the pinned column at half the terminal width and cuts each string at its right end, so the version is lost first. It does not know that a string has two parts.
- The pinned column has three header lines. The first two are blank and exist to align the title with the profile headers.
- `compareVersions` (`internal/model/matrix.go`) splits a version at every dot, build and pre-release parts included. Its users are the outdated flag, the merge of latest versions, the choice of the link and changelog source, and the changelog range.
- Go returns `exec.ErrWaitDelay` only when the process ended with status 0, its context did not end the wait, and the output pipe was still open after `WaitDelay` (5 s). It closes the pipe then, without a guarantee that the child finished its last line. `RunError` unwraps to it.

## Goals / Non-Goals

**Goals:**

- One place that divides the width of the pinned column, with the version as the part that survives.
- Semver precedence without losing versions semver rejects (`1.2`, `1.2.3.4`).

**Non-Goals:**

- A natural order for `rc9` and `rc10`. Semver compares them as text, and a private order would disagree with every other tool.
- Showing an update between builds of one version (`1.0.0+1` to `1.0.0+2`). Semver gives it no direction. When profiles have different builds of the same latest version, the first profile's spelling is shown, as already happens for `1.0` and `v1.0.0`; the link and changelog source rankings stay as they are.
- Accepting build metadata in a marketplace `source.ref`. Such a ref is treated as a branch, so the latest version stays unknown; nothing wrong is shown.
- Stable widths of the profile columns while scrolling. They depend on the rows on the screen today, on both tabs.
- The status line of a single failed action, which puts the command before the reason and is cut at 80 columns. Bulk updates already show the reason first.
- The names of the MCP tab, a shorter `WaitDelay`, and killing child processes that outlive `claude`.

## Decisions

### Divide the width where name and version are still separate

`pinnedGroupColumn` gets the width of the pinned column's cap from the same function `render` uses, and computes over all rows of the view:

1. version width = the widest of `latest` and all latest versions;
2. if name and version do not both fit, the version part is limited to the larger of half the cap and what the plugin rows leave free (the title does not count here);
3. name width = the widest title or plugin row, limited to the rest.

Marketplace rows do not take part in step 3. They are limited to the whole cap, and only their name is cut, so chevron and count stay. Each row is then at most as wide as the cap, and the cut in `render` remains only as a backstop for extremely narrow terminals.

Alternatives: moving the count of hidden plugins to the filter line (loses the warning at the row where `x` acts), and a separate table column for `latest` (marketplace rows could not run across it, and the MCP tab shares the table).

### Keep the column width while scrolling

Today the padding of on-screen rows carries the width of off-screen names. Marketplace rows no longer take part in the padding, so `tableColumn` gets a minimum width, set to the widest row of the view. Trailing spaces in a header cell would do the same but hide the intent.

### Fit the first profile column

`visibleColumns` always takes the first profile column, also when it is wider than the space left. Below about 70 columns the line then becomes wider than the terminal, and Bubble Tea cuts its right end: the version again. `render` limits every profile column to the space left. This applies to the MCP tab too, where the server name was cut the same way.

### `(stale)` goes on the second header line

`(stale)` is one cell wider than `latest`, so it does not take part in the version width: it starts above `latest`, or as far left of it as it must to end inside the column. That line is blank in the pinned column, so nothing moves and the row count (`chromeLines`) does not change. The inline form stays when it fits beside the names, since README documents it.

### Split the version once, then compare by part

`compareVersions` cuts the text at the first `+`, then the core from the pre-release at the first `-`. The core keeps today's segment comparison, including its rule for text joined to a number (`0rc1` is older than `0`, and two such texts compare as text), but its leading numbers use the number comparison below instead of `int`. Doing that only for digits-only segments would mix two orders and create a cycle (`1.0.9` < `1.0.10^19` < `1.0.2rc1` < `1.0.9`). Pre-release identifiers get their own comparison, because the segment rule is wrong for them: it orders `2a` before `10`, and it converts to `int`, which overflows. Digits-only identifiers are compared by length without leading zeros, then as text.

A semver library was rejected again: it refuses `1.2.3.4` and `1.2`.

### Accept `ErrWaitDelay` where the output is thrown away

`internal/claudecli` gets one function that runs a command for its effect: it calls the `Runner`, drops the output, and turns `ErrWaitDelay` into success while the context is still alive. The marketplace refresh and the four mutation sites in `internal/ui/app.go` use it. A context that has ended keeps the error, so the existing "uncertain, reload" path applies. A nil result stays a success even if the limit expired a moment ago: `claude` and its output were complete, and `runner_unix.go` treats that boundary the same way.

Alternatives:

- Success inside the runner for every command: rejected. A child that finishes a line late makes `ParseMCPList` accept a cut target (`/bi` for `/bin/bar`), reproduced during exploration.
- Report the case as uncertain: rejected. It skips the install after an implicit marketplace add and counts a done bulk step as failed.

`auth status` needs no change: it already accepts output that parses as a complete JSON object, whatever the exit status.

## Risks / Trade-offs

- [A child that still runs could write to the profile while cpm reloads it] → The same was possible before, after the reported failure. cpm cannot know what the child does, and `r` reloads.
- [`1.0.0-beta` becomes older than `1.0.0-beta.0`, and `rc10` stays older than `rc9`] → Both follow semver; the second is covered by a scenario so it is not "fixed" by accident.
- [A child that writes after cpm closed the output can get SIGPIPE and die] → Unchanged from today, and Go gives no way to avoid it short of waiting without limit.
- [At widths far below 80 columns the fold mark, one character of the name, `…` and the count do not fit together] → The row is cut at its end, as today.
