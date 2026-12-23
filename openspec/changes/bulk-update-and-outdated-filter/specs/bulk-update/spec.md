# Spec Delta

## Purpose

Lets the user bring plugins and marketplaces up to date in several profiles
with one key, instead of acting on each profile cell separately.

## ADDED Requirements

### Requirement: Update the selected plugin in all profiles
On a plugin row, `U` SHALL update that plugin in every loaded, idle profile
where it is installed at user scope and outdated, without confirmation.
Disabled installs count as installed. Profiles where the plugin is absent or
not outdated MUST NOT be touched.

#### Scenario: Several profiles are behind
- **WHEN** a plugin is outdated in profiles A and B, current in C and absent in D, and the user presses `U` on its row
- **THEN** the plugin is updated in A and B only, whichever column is selected

#### Scenario: Outdated install is disabled
- **WHEN** the plugin is disabled and outdated in a profile and the user presses `U`
- **THEN** it is updated in that profile

#### Scenario: Nothing is behind
- **WHEN** the latest version is known, no install is outdated, and the user presses `U`
- **THEN** no update runs and the status says the plugin is already up to date in all profiles

#### Scenario: Latest version is unknown
- **WHEN** no latest version is known for the plugin and the user presses `U`
- **THEN** no update runs and the status says that the latest version is unknown

### Requirement: Update the selected marketplace in all profiles
On a marketplace row, `U` SHALL update that marketplace in every loaded, idle
profile where it is configured, without confirmation. Profiles whose
marketplace state is unknown MUST be skipped.

#### Scenario: Marketplace configured in some profiles
- **WHEN** a marketplace is configured in A and B but not in C and the user presses `U` on its row
- **THEN** the marketplace is updated in A and B only

#### Scenario: Marketplace configured nowhere
- **WHEN** the marketplace is not configured in any profile and the user presses `U`
- **THEN** no update runs and the status says so

### Requirement: Update all outdated plugins
`A` SHALL select, on any row of the Plugins tab, every install that is outdated
at user scope in a loaded, idle profile, among the plugins the active filters
keep. Plugins in folded groups and rows outside the scroll window count;
plugins hidden by a filter MUST NOT be updated.

#### Scenario: No filter is active
- **WHEN** the user presses `A` and confirms
- **THEN** every outdated plugin is updated in every profile where it is outdated

#### Scenario: Name filter is active
- **WHEN** a name filter hides an outdated plugin and the user presses `A` and confirms
- **THEN** the visible outdated plugins are updated and the hidden one is not

#### Scenario: Outdated plugin in a folded group
- **WHEN** an outdated plugin is in a folded group, no filter is active, and the user presses `A`
- **THEN** the plugin is part of the update

#### Scenario: Nothing to update
- **WHEN** no plugin kept by the filters is outdated and the user presses `A`
- **THEN** no prompt opens and the status says there are no outdated plugins to update

### Requirement: Updating all plugins needs confirmation
`A` SHALL start updates only after a `y` answer to a prompt that states the
number of plugins, profiles and updates. Any other key cancels, except
`ctrl+c`, which quits.

#### Scenario: Confirmed
- **WHEN** the prompt is open and the user presses `y`
- **THEN** exactly the updates counted in the prompt start

#### Scenario: Cancelled
- **WHEN** the prompt is open and the user presses a key other than `y` or `ctrl+c`
- **THEN** no update runs and the status says the update was cancelled

### Requirement: The prompt names the plugins
The prompt SHALL list the plugin names below the question, at most 10, in table
order, using only the rows the help lines occupy so the table does not move.
Names that do not fit or exceed 10 MUST be counted as `+N more`. Plugins that
share a name MUST be shown with their marketplace.

#### Scenario: More than ten plugins
- **WHEN** 13 plugins would be updated and the terminal is wide enough for 10 names
- **THEN** the prompt lists the first 10 names followed by `+3 more`

#### Scenario: Narrow terminal
- **WHEN** the names do not fit in the rows of the help lines
- **THEN** fewer names are listed, the `+N more` count covers all the others, and no line exceeds the terminal width

#### Scenario: Same name in two marketplaces
- **WHEN** two listed plugins have the same name in different marketplaces
- **THEN** both are listed as `name@marketplace`

### Requirement: One write at a time per profile
Bulk updates SHALL run in parallel across profiles and sequentially within one
profile. A profile MUST accept no other action or reload until its bulk updates
finish, and a second bulk update MUST be refused while one is running.

#### Scenario: Two plugins in one profile
- **WHEN** a bulk update covers two plugins in one profile
- **THEN** the second update starts only after the first one ended

#### Scenario: Other action during a bulk update
- **WHEN** a bulk update still has work in a profile and the user starts an action there
- **THEN** the action is refused with a hint that an action is in progress

#### Scenario: Second bulk update
- **WHEN** a bulk update is running and the user presses `U` or `A`
- **THEN** nothing new starts and the status says that an update is in progress

### Requirement: Failures do not stop a bulk update
A failed or timed-out update SHALL NOT stop the remaining updates, in the same
profile or in others.

#### Scenario: First of two updates fails
- **WHEN** the first update in a profile fails
- **THEN** the second update in that profile still runs

### Requirement: Progress and summary
A bulk update SHALL show finished and total updates while it runs and one
summary when it ends, with the number done and, when not zero, the numbers
failed and skipped and the number of profiles not loaded. If an update failed,
the summary MUST be shown as an error and include the first failure.

#### Scenario: Partial failure
- **WHEN** 4 updates succeed and 1 fails
- **THEN** the summary reports 4 updated and 1 failed, and names the plugin, the profile and the error

#### Scenario: Installs that cannot be updated
- **WHEN** an outdated install is at project or local scope, or its profile has an action in progress
- **THEN** it is not updated and the summary counts it as skipped

#### Scenario: Profile not loaded
- **WHEN** a profile is loading or failed to load when the bulk update starts
- **THEN** it is not touched and the summary reports it as not loaded

### Requirement: Profile data is current after a bulk update
When the updates of a profile end, its data SHALL reload if any of them
succeeded or timed out. If all of them failed cleanly the data MUST stay as is.

#### Scenario: Update succeeded
- **WHEN** a bulk update of a plugin succeeds in a profile
- **THEN** the profile reloads and the cell shows the new version

#### Scenario: All updates failed
- **WHEN** every update in a profile fails without a timeout
- **THEN** the profile does not reload and accepts actions again

### Requirement: Names that look like flags are refused
A plugin or marketplace whose name starts with `-` MUST NOT be passed to the
`claude` CLI by a bulk update.

#### Scenario: Flag-like plugin name
- **WHEN** an outdated plugin name starts with `-` and the user runs a bulk update that covers it
- **THEN** it is not updated and is counted as skipped

### Requirement: Bulk keys act only where they are advertised
`U` and `A` SHALL do nothing on the MCP tab, and SHALL be typed as text while
the filter input is focused.

#### Scenario: MCP tab
- **WHEN** the user presses `U` or `A` on the MCP tab
- **THEN** nothing happens

#### Scenario: Typing a filter
- **WHEN** the filter input is focused and the user types `U` or `A`
- **THEN** the letter is added to the query and no update starts
