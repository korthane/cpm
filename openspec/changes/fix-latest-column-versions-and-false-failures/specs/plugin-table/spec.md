# Spec Delta

## Purpose

Defines how the Plugins tab shares the width of its name column between marketplace rows, plugin names and the latest version, so the latest version stays readable in a narrow terminal.

## ADDED Requirements

### Requirement: Marketplace rows do not hide the latest version
A marketplace row SHALL NOT reduce the space of the latest versions in other rows. A marketplace row has no latest version, so its text SHALL be able to continue across the `latest` column of its own row.

#### Scenario: Outdated view in 80 columns
- **WHEN** the terminal is 80 columns wide and the table shows the row `claude-plugins-official (+2 hidden)` above the plugin `gopls-lsp` with latest version 2.0.0
- **THEN** the marketplace row is shown in full and the plugin row shows `v2.0.0`

#### Scenario: Folded group in 80 columns
- **WHEN** the terminal is 80 columns wide and the group of `claude-plugins-official` is folded to `(3 plugins)` while another group is open
- **THEN** the `latest` header and the latest versions of the open group are shown

### Requirement: Long plugin names are cut before the version
When a plugin name and its latest version do not both fit, the table SHALL cut the name, mark the cut with `…`, and show the version in full. The versions SHALL stay aligned under the `latest` header.

#### Scenario: Name longer than the space
- **WHEN** the terminal is 80 columns wide and a plugin with a 53-character name has latest version 1.2.3
- **THEN** its row shows the start of the name, `…`, and `v1.2.3` under `latest`

### Requirement: An extremely long version leaves space for names
A latest version SHALL be cut, with `…` as the mark, only when it needs more than half of the name column and the names need the rest.

#### Scenario: Version of 60 characters
- **WHEN** the terminal is 80 columns wide and one plugin has a latest version of 60 characters
- **THEN** that version is cut with `…` and the start of every plugin name is still shown

### Requirement: A cut marketplace row keeps its count
When a marketplace row does not fit, the table SHALL cut the marketplace name and keep the count after it, because the actions of the row also affect the plugins that are not shown.

#### Scenario: Long marketplace name with hidden plugins
- **WHEN** a marketplace row with 2 hidden plugins is wider than the name column
- **THEN** the row shows the start of the name, `…`, and `(+2 hidden)`

#### Scenario: Long marketplace name, folded
- **WHEN** a folded marketplace row with 3 plugins is wider than the name column
- **THEN** the row shows the start of the name, `…`, and `(3 plugins)`

### Requirement: The stale mark does not take space from names
When a catalog refresh failed, the header SHALL read `latest (stale)` if that fits without cutting more of the names. Otherwise `latest` SHALL stay in its place and `(stale)` SHALL be shown on the line above it.

#### Scenario: Wide enough
- **WHEN** a catalog refresh failed and the names leave space for `latest (stale)`
- **THEN** the header reads `latest (stale)`

#### Scenario: Not wide enough
- **WHEN** a catalog refresh failed, the terminal is 80 columns wide and a plugin name needs all the space beside the version
- **THEN** the header shows `latest`, and `(stale)` is on the line above it

### Requirement: Scrolling does not move the columns
The widths of the columns SHALL depend on all rows of the current view, not only on the rows that are on the screen.

#### Scenario: Widest row scrolls away
- **WHEN** the user scrolls until the widest marketplace row is no longer on the screen
- **THEN** the same profile columns are shown and the `latest` header stays in the same place
