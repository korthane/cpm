# Design

## Context

Constraints from the current code that shape the approach (motivation is in
proposal.md, behavior in the specs):

- `Model.columns[i].busy` gates every write to a profile. A finished action
  arrives as `actionDoneMsg`, which clears `busy`, sets the status text and
  reloads the column.
- A column that loads or failed to load contributes no rows and no cells, so
  its outdated installs are unknown.
- `pluginGroups` feeds selection, row count and actions, but `viewPlugins`
  filters inline because it also needs the unfiltered groups for its counts.
  `activeFolds` is `nil` while a filter is on.
- `chromeLines` must match the number of non-body lines; an undercount scrolls
  the headers away without an error.
- `PluginCell.Outdated` compares with the latest version merged over all
  profiles. `model.IsOutdated` treats unknown versions as not outdated.

## Goals / Non-Goals

**Goals:**
- One bulk-run mechanism for `U` on plugins, `U` on marketplaces and `A`.
- Keep the one-writer-per-profile rule through the existing `busy` flag.

**Non-Goals:**
- Cancelling a running bulk update. `q` quits as it does during any action.
- Checking that an update reached the merged latest version. If a profile's own
  catalog is older, the CLI succeeds and the cell keeps its `↑` after the
  reload, which shows the truth.
- Coordinating with other processes that write to the same profile.

## Decisions

**A bulk run is a set of per-column queues, advanced by messages.** The model
holds `bulk *bulkRun` with one queue of steps per column and the counters. Start
marks each column with work `busy` and fires its first step. Every step returns
`bulkStepMsg`, the step's `actionDoneMsg` under its own type; the handler updates the counters
and either fires the column's next step or finishes the column. When all queues
are empty it writes the summary and drops `bulk`.
- Alternative: one command per column that loops over its plugins. Less code,
  but no progress until a whole profile is done, and `A` can take minutes.
- Alternative: reuse `actionDoneMsg`. Each result would clear `busy` and reload
  the column between steps, and report a result per step.

**Steps carry their own timeout.** Each step is one CLI call built by the same
code as the single action, so `--scope user`, `cmdTimeout` and the uncertain
rule stay in one place. The bulk step wraps `runPluginAction` /
`runMarketplaceAction` and converts the resulting `actionDoneMsg`.

**Progress and summary do not live in the shared status text.** Every action,
prompt answer and key press writes or clears `m.status`, so a summary there can
vanish unread. The status line picks the first of: open prompt, bulk summary,
`m.status`, progress of the running `bulk`, change link. Progress is derived
from the counters, so nothing has to write it. A key that is not an answer to a
prompt clears the summary if there is one, else `m.status`; so a result that
arrived behind the summary is shown next. If that key writes its own status, it
replaces the waiting result, as one action result replaces another today.
One key press clears one message: `handleFilterKey` passes `tab` on to
`handleKey`, and the second call must not clear again. A refusal caused by the
run ("in progress") is marked as such and dropped when the run ends, or it would
appear after the summary; results of other actions are kept.
- Alternative: write both through `setStatus`. Less code, but a failure report
  can be lost.

**The summary starts with the failure.** The status line is cut at the terminal
width and the reason is shown nowhere else, so it comes before the counts. The
command line that starts a CLI error is left out (`RunError.Reason`), and so is
the exit code when the CLI gives a reason of its own.
- Alternative: counts first. Rejected: every further count pushes the failure
  off the line.

**Column finish shares code with `actionDoneMsg`.** The reload part of that
handler (loading state, generation bump, `refreshProfile`, MCP reload) becomes
a helper used by both. The bulk path calls it if any step in the column
succeeded or was uncertain. The rule that clears the stale flag after updating
a profile's only marketplace applies to both.

**The plan is fixed when the key is pressed.** For `A`, `pendingAction` holds
the complete `bulkRun`, so the prompt counts exactly what `y` starts. No recheck
is needed on `y`: a column in the plan was loaded and idle, and only keys can
start work in such a column, while the prompt consumes every key.

**Only one bulk run at a time.** Two runs on different columns would be safe,
but would need two progress texts in one status line.

**Skipped and not loaded are separate counts.** Skipped means a known outdated
install that cpm did not touch: not at user scope, busy profile, or a flag-like
name. For marketplaces it means a configured cell in a busy profile or with a
flag-like name, or a loaded profile whose marketplace list is unknown. Not
loaded means the column is loading or in error, so nothing is known about its
installs.

**An empty plan never becomes a run.** A run ends in the step handler, so a run
without steps would never end and would block every later `U` and `A`. Building
the plan returns the steps and the counts; without steps the key handler only
writes the status. The "up to date", "no outdated plugins to update", "latest
version is unknown" and "configured nowhere" texts of `U` and `A` need zero skipped, zero not loaded, and
no profile with `MarketplacesUnknown`: its own catalogs went unread, and
`cpm outdated` makes no such claim for it either. The line of the empty outdated
view is still drawn in that case, so the table is never silently empty, but it
names the unknown marketplaces. For an errored profile it stays as it is: the
column shows its own `error:`.

The same applies to an install whose version cannot be compared (none reported,
or a commit hash): `U` names it instead of the "up to date" text. `A` keeps "no
outdated plugins to update", which does not say that all installs are current.

**The outdated view is a second pure filter in `internal/model`.**
`FilterOutdatedGroups` runs after `FilterPluginGroups` in one UI helper that
takes the unfiltered groups. `pluginGroups` and `viewPlugins` both call it, so
the drawn rows and the rows that keys act on cannot differ. The filter drops plugins without an outdated cell and adds them to `HiddenPlugins`. Groups
without a remaining plugin are dropped, plugin-less marketplaces included.
`activeFolds`, `toggleFold` and the fold hint ask one `pluginsNarrowed` helper
instead of testing the query. `filterVisible` stays per tab: a focused input or
the active tab's query, plus the outdated view on the Plugins tab only.
- Alternative: query syntax in `/`. Rejected: the query is documented as
  literal text.

**The input prompt is set when the input opens.** One `filterInput` serves both
tabs, so its prefix is chosen from the tab and the view each time it opens. Its
scroll width is computed from the actual prefix, on open and on resize; a width
for the shorter prefix would cut off the cursor.

**Counts in the outdated view are plugins only.** The name filter counts
marketplaces as entries because their names can match. A marketplace is never
outdated, so with the view on both numbers count plugins.

**The prompt list replaces the help lines.** While a prompt is open only `y`
and `ctrl+c` have their own meaning, so the three help rows are free. Rendering
the names there keeps `chromeLines` unchanged. Only the `A` prompt does this;
the one-target prompts keep the help as it is today. A pure function packs the
names into three rows of the terminal width and reserves space for `+N more`.

**`chromeLines` depends on the tab.** The Plugins tab has three help lines, the
MCP tab two, and the focused filter input one in both.

## Risks / Trade-offs

- [Up to one `claude` process per profile runs at the same time] → Same load as
  the start of cpm, which already starts one per profile.
- [A second quick `U` in the outdated view hits the row that moved up] →
  Accepted in the exploration. While the first run is active the second `U` is
  refused. Later it can hit another outdated plugin, or a marketplace row, where
  it refreshes that marketplace's clones and changes no plugin.
- [One table row less on the Plugins tab] → Accepted in the exploration.
