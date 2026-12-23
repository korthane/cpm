# key-help Specification

## Purpose

Defines which keys the lines below the table advertise and how they are
grouped, so every hint is truthful and readable in an 80-column terminal.

## Requirements

### Requirement: Plugins tab help has three lines
On the Plugins tab the help SHALL have three lines: general keys; outdated view
and update keys; other actions of the selected row. This holds unless the
filter input is focused or the prompt of `A` is open.

#### Scenario: Plugin row
- **WHEN** a plugin row is selected, no filter is active and the cell has no change link
- **THEN** the lines are `←/→/h/l ↑/↓/j/k: select  tab: switch  /: filter  r: reload  q: quit`, `f: outdated  u: update (U: all profiles, A: all outdated)` and `e: enable  d: disable  x: uninstall  i: install`

#### Scenario: Marketplace row
- **WHEN** a marketplace row is selected and no filter is active
- **THEN** the third line is `i: add  x: remove  enter: fold` and the second line is the same as on a plugin row

### Requirement: Conditional hints
Hints for keys that work only in some states SHALL appear only in those states:
`(esc: clear)` after `/: filter` with a name filter, `o: open changes` with a
change link and no open prompt, `enter: fold` on a marketplace row with no
filter and no outdated view.

#### Scenario: Name filter active
- **WHEN** a name filter is applied and the input is closed
- **THEN** the first line contains `/: filter (esc: clear)`

#### Scenario: Outdated view on
- **WHEN** the outdated view is on
- **THEN** the second line contains `f: show all` instead of `f: outdated`, and `enter: fold` is not shown

#### Scenario: Change link available
- **WHEN** the selected cell has a change link and no prompt is open
- **THEN** the second line ends with `o: open changes`

### Requirement: Help while another mode reads the keys
While the filter input is focused, the help SHALL be the one line
`enter: apply  esc: clear` on both tabs. While the prompt of `A` is open, the
plugin names SHALL take the place of all help lines.

#### Scenario: Input focused
- **WHEN** the user presses `/` on either tab
- **THEN** the only help line is `enter: apply  esc: clear`

#### Scenario: Prompt of A open
- **WHEN** the prompt of `A` is open
- **THEN** no key hint is shown below the question

### Requirement: Help fits in 80 columns
Every help line SHALL be at most 80 columns wide with all its conditional hints
shown, and MUST be cut at the terminal width in a narrower terminal.

#### Scenario: All hints shown
- **WHEN** the terminal is 80 columns wide, a name filter is active and the cell has a change link
- **THEN** all three lines are shown in full

### Requirement: MCP tab help
The MCP tab SHALL keep two help lines: the general keys and `x: remove`. It
MUST NOT advertise keys that do nothing there.

#### Scenario: MCP tab
- **WHEN** the MCP tab is active
- **THEN** the help has two lines and contains none of the `f`, `u`, `U`, `A` and `o` hints

### Requirement: The table keeps its headers on screen
The number of table rows SHALL account for the help lines actually shown, so
that the tab bar and column headers stay on screen in every terminal that has
room for the other lines and one table row. In a lower terminal one table row
is still shown.

#### Scenario: Short terminal
- **WHEN** the table has more rows than fit, the terminal has room for the other lines and at least one row, in any combination of tab, filters, focused filter input and open prompt
- **THEN** the whole view is no taller than the terminal
