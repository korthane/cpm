# Design

## Context

Constraints from the current code that shape the approach (motivation is in
proposal.md, behavior in the specs):

- `Model.columns[i].busy` gates every write to a profile. A finished action
  arrives as `actionDoneMsg`, which clears `busy`, sets the status text and
  reloads the column.
- A column that loads or failed to load contributes no rows and no cells, so
  its outdated installs are unknown.
- `pluginGroups` is the one place where filtered rows are produced; views,
  selection and actions read it. `activeFolds` is `nil` while a filter is on.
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
`bulkStepMsg{index, step, err, uncertain}`; the handler updates the counters
and either fires the column's next step or finishes the column. When all queues
are empty it writes the summary and drops `bulk`.
- Alternative: one command per column that loops over its plugins. Less code,
  but no progress until a whole profile is done, and `A` can take minutes.
- Alternative: reuse `actionDoneMsg`. Each result would clear `busy` and reload
  the column between steps, and overwrite the status text.

**Steps carry their own timeout.** Each step is one CLI call built by the same
code as the single action, so `--scope user`, `cmdTimeout` and the uncertain
rule stay in one place. The bulk step wraps `runPluginAction` /
`runMarketplaceAction` and converts the resulting `actionDoneMsg`.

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
but would need two progress texts in one status slot.

**Skipped and not loaded are separate counts.** Skipped means a known outdated
install that cpm did not touch: not at user scope, busy profile, or a flag-like
name; for marketplaces, a configured cell in a busy profile or with a flag-like
name. A profile that is not loaded, or whose marketplace list is unknown for a
marketplace update, is reported as not loaded, because nothing is known about
its installs.

**The outdated view is a second pure filter in `internal/model`.**
`FilterOutdatedGroups` runs after `FilterPluginGroups` inside `pluginGroups`,
drops plugins without an outdated cell and adds them to `HiddenPlugins`. Groups
without a remaining plugin are dropped, plugin-less marketplaces included.
`activeFolds`, `toggleFold`, the fold hint and `filterVisible` ask one
`pluginsNarrowed` helper instead of testing the query.
- Alternative: query syntax in `/`. Rejected: the query is documented as
  literal text.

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
  Accepted in the exploration: that row is outdated too. While the first run is
  active the second `U` is refused.
- [A key press clears the progress text] → The next finished step writes it
  again, and the summary always appears.
- [One table row less on the Plugins tab] → Accepted in the exploration.
