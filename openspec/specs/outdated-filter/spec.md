# outdated-filter Specification

## Purpose

Lets the user narrow the Plugins tab to the plugins that need an update, so the
remaining work is visible without scanning the whole table.

## Requirements

### Requirement: Toggle the outdated view
On the Plugins tab, `f` SHALL toggle a view that keeps only plugins outdated in
at least one profile, with the cells of all profiles, in table order. Toggling
moves the selection to the first row. The view stays on across reloads and tab
switches until `f` is pressed again.

#### Scenario: Turn on
- **WHEN** the user presses `f`
- **THEN** only plugins with at least one `↑` cell remain, each with all its profile cells

#### Scenario: Turn off
- **WHEN** the outdated view is on and the user presses `f`
- **THEN** all rows return

#### Scenario: MCP tab
- **WHEN** the user presses `f` on the MCP tab
- **THEN** nothing happens

#### Scenario: Typing a filter
- **WHEN** the filter input is focused on any tab and the user types `f`
- **THEN** the letter is added to the query and the outdated view does not change

### Requirement: Marketplace rows in the outdated view
A marketplace row SHALL remain only if its group has a plugin that is kept, and
it MUST show how many plugins of the group are hidden. Only in a terminal that is too narrow for the count can the row be cut before it, as the `plugin-table` capability defines.

#### Scenario: Group partly outdated
- **WHEN** the terminal is 80 columns wide, a marketplace has 3 plugins, 1 of them outdated, and only the outdated view is on
- **THEN** its row stays and shows `(+2 hidden)`

#### Scenario: Group fully current
- **WHEN** no plugin of a marketplace is outdated and the outdated view is on
- **THEN** its row is not shown

### Requirement: Combination with the name filter
With both filters active, a plugin SHALL be shown only if it passes both. `esc`
MUST clear only the name filter.

#### Scenario: Both active
- **WHEN** the outdated view is on and the user filters by a name
- **THEN** only outdated plugins that match the name filter remain

#### Scenario: Escape
- **WHEN** both filters are active and the user presses `esc`
- **THEN** the name filter is cleared and the outdated view stays on

### Requirement: Folds are suspended
Folded groups SHALL unfold while the outdated view is on, and their fold state
SHALL return when no filter is active. The fold key does nothing meanwhile.

#### Scenario: Outdated plugin in a folded group
- **WHEN** a folded group contains an outdated plugin and the user presses `f`
- **THEN** the plugin row is visible, and the group is folded again after the next `f`

### Requirement: The active view is visible
While the outdated view is on, a line above the table SHALL say so, with the
number of plugins kept and in total. The numbers MUST be left out while a
profile is loading. The line MUST also name the active name filter, and the
focused filter input MUST still say that the outdated view is on.

#### Scenario: Only the outdated view
- **WHEN** 2 of 45 plugins are outdated and the view is on
- **THEN** the line reads `outdated only (2/45)`

#### Scenario: With a name filter
- **WHEN** the name filter `gam` is also active and keeps 1 plugin
- **THEN** the line reads `outdated only, filter: gam (1/45)`

#### Scenario: Focused filter input
- **WHEN** the outdated view is on and the filter input is open on the Plugins tab
- **THEN** the line starts with `outdated only, filter: ` followed by the input, and the cursor stays visible for a query longer than the line

#### Scenario: Filter input on the MCP tab
- **WHEN** the outdated view is on and the filter input is open on the MCP tab
- **THEN** the line starts with `filter: `

#### Scenario: While loading
- **WHEN** a profile is loading
- **THEN** the line has no numbers

### Requirement: Empty outdated view
If the view leaves no rows while all profiles have settled and there are rows
to exclude, a line below the table SHALL say that no plugins are outdated, or
that no outdated plugins match the name filter. If the marketplace state of a
loaded profile is unknown, the line MUST say so.

#### Scenario: Everything is current
- **WHEN** no plugin is outdated and the view is on
- **THEN** the table header stays and the line `no outdated plugins` is shown

#### Scenario: With a name filter
- **WHEN** the name filter `gam` is also active and no plugin passes both filters
- **THEN** the line is `no outdated plugins match "gam"`

#### Scenario: Marketplace state unknown
- **WHEN** the view is empty and the marketplace list of one loaded profile failed
- **THEN** the line, with or without a name filter, ends with `(marketplaces of 1 profile unknown)`

#### Scenario: Still loading
- **WHEN** a profile is still loading
- **THEN** the line is not shown

### Requirement: Updated plugins leave the view
A plugin SHALL leave the outdated view as soon as reloaded data shows that no
install of it is outdated.

#### Scenario: Last outdated install updated
- **WHEN** the outdated view is on and the only outdated install of a plugin is updated
- **THEN** its row disappears after the profile reloads
