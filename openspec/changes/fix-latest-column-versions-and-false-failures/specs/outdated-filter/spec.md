# Spec Delta

## MODIFIED Requirements

### Requirement: Marketplace rows in the outdated view
A marketplace row SHALL remain only if its group has a plugin that is kept, and
it MUST show how many plugins of the group are hidden. Only in a terminal that is too narrow for the count can the row be cut before it, as the `plugin-table` capability defines.

#### Scenario: Group partly outdated
- **WHEN** the terminal is 80 columns wide, a marketplace has 3 plugins, 1 of them outdated, and only the outdated view is on
- **THEN** its row stays and shows `(+2 hidden)`

#### Scenario: Group fully current
- **WHEN** no plugin of a marketplace is outdated and the outdated view is on
- **THEN** its row is not shown
