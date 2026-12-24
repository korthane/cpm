# plugin-table Specification

## Purpose

Defines how the Plugins tab shares the width of its name column between marketplace rows, plugin names and the latest version, so the latest version stays readable in a narrow terminal.

## Requirements

### Requirement: Marketplace rows do not hide the latest version
A marketplace row SHALL NOT reduce the space of the latest versions in other rows. A marketplace row has no latest version, so its text SHALL be able to continue across the `latest` column of its own row.

#### Scenario: Outdated view in 80 columns
- **WHEN** the terminal is 80 columns wide and the table shows the row `claude-plugins-official (+2 hidden)` above the plugin `gopls-lsp` with latest version 2.0.0
- **THEN** the marketplace row is shown in full and the plugin row shows `v2.0.0`

#### Scenario: Folded group in 80 columns
- **WHEN** the terminal is 80 columns wide and the group of `claude-plugins-official` is folded to `(3 plugins)` while another group is open
- **THEN** the `latest` header and the latest versions of the open group are shown

### Requirement: Long plugin names are cut before the version
When a plugin name and its latest version do not both fit, the table SHALL cut the name, mark the cut with `…`, and show the version in full, unless the version is extremely long (see the next requirement). The versions SHALL stay aligned under the `latest` header.

#### Scenario: Name longer than the space
- **WHEN** the terminal is 80 columns wide and a plugin with a 53-character name has latest version 1.2.3
- **THEN** its row shows the start of the name, `…`, and `v1.2.3` under `latest`

### Requirement: An extremely long version leaves space for names
A latest version SHALL be cut, with `…` as the mark, only when it needs more than half of the name column and the plugin names need the rest. The column title counts as neither.

#### Scenario: Short names and long version
- **WHEN** the terminal is 80 columns wide, no plugin name has more than 10 characters and one plugin has the latest version 1.4.0-beta.2+20261223
- **THEN** that version and all plugin names are shown in full

#### Scenario: Short name and extremely long version
- **WHEN** the terminal is 80 columns wide and the only plugin has a 10-character name and a latest version of 60 characters
- **THEN** the name is shown in full and the version is cut with `…` at the end of the name column, with no unused space between them except the normal gap

#### Scenario: Long name and long version
- **WHEN** the terminal is 80 columns wide and a plugin with a 36-character name has a latest version of 60 characters
- **THEN** its row shows the start of the name with `…` and the start of the version with `…`, and the version has half of the name column

### Requirement: A cut marketplace row keeps its count
When a marketplace row does not fit, the table SHALL cut the marketplace name and keep the count after it, because the actions of the row also affect the plugins that are not shown. Only when the fold mark, one character of the name, `…` and the count do not fit together SHALL the row be cut at its end.

#### Scenario: Long marketplace name with hidden plugins
- **WHEN** the terminal is 80 columns wide and the row of a marketplace with a 50-character name and 2 hidden plugins is shown
- **THEN** the row shows the start of the name, `…`, and `(+2 hidden)`

#### Scenario: Long marketplace name, folded
- **WHEN** the terminal is 80 columns wide and the group of a marketplace with a 50-character name and 3 plugins is folded
- **THEN** the row shows the start of the name, `…`, and `(3 plugins)`

### Requirement: The stale mark does not take space from names
When a catalog refresh failed, the header SHALL read `latest (stale)` if that fits without cutting more of the names. Otherwise `(stale)` SHALL be shown on the line above `latest`. The stale mark SHALL NOT change how names and versions are cut or where the versions start in the name column.

#### Scenario: Wide enough
- **WHEN** a catalog refresh failed and the names leave space for `latest (stale)`
- **THEN** the header reads `latest (stale)`

#### Scenario: Not wide enough
- **WHEN** a catalog refresh failed, the terminal is 80 columns wide, a plugin has a 30-character name and all latest versions are as short as 1.2.3
- **THEN** the header shows `latest`, `(stale)` is on the line above it, and the name and the version are shown as they are without the stale mark

#### Scenario: Stale mark beside a long version
- **WHEN** a catalog refresh failed, the terminal is 80 columns wide and a latest version is at least as wide as `latest (stale)`
- **THEN** the header reads `latest (stale)`

#### Scenario: Stale mark beside a cut version
- **WHEN** a catalog refresh failed, the terminal is 40 columns wide, and the only plugin has a 10-character name and the latest version 1.4.0-beta.2+20261223
- **THEN** the header shows `latest`, and `(stale)` is on the line above it

### Requirement: Scrolling does not resize the name column
The width of the name column and the place of `latest` inside it SHALL depend on all rows of the current view, not only on the rows that are on the screen.

#### Scenario: Widest row scrolls away
- **WHEN** the user scrolls until the widest marketplace row is no longer on the screen
- **THEN** the name column keeps its width and `latest` keeps its place in it

#### Scenario: Widest version scrolls away
- **WHEN** the terminal is 80 columns wide, all names are short, and the user scrolls until the only long version, 1.4.0-beta.2+20261223, is no longer on the screen
- **THEN** `latest` keeps its place in the name column

#### Scenario: Longest name scrolls away
- **WHEN** the terminal is 80 columns wide and the user scrolls until the only 30-character plugin name is no longer on the screen
- **THEN** `latest` keeps its place in the name column

### Requirement: A wide profile column does not push out the name column
When only one profile column fits beside the name column, that profile column SHALL be cut to the space that is left, so no line of the table is wider than the terminal. This SHALL hold for terminals of 40 columns or more.

#### Scenario: Long profile path in 60 columns
- **WHEN** the terminal is 60 columns wide and the selected profile has a path longer than 28 characters, and all latest versions are as short as 1.2.3
- **THEN** the profile column is cut and the latest versions are shown in full

#### Scenario: Long server name on the MCP tab
- **WHEN** the MCP tab is shown in a terminal of 60 columns, the selected profile has a path longer than 28 characters and a server is named `plugin:playwright:playwright`
- **THEN** the profile column is cut and the server name is shown in full
