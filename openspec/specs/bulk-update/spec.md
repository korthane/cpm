# bulk-update Specification

## Purpose

Lets the user bring plugins and marketplaces up to date in several profiles
with one key, instead of acting on each profile cell separately.

## Requirements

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
- **WHEN** all profiles are loaded with a known marketplace state, the latest version is known, every installed version can be compared with it, no install is outdated, and the user presses `U`
- **THEN** no update runs and the status says the plugin is already up to date in all profiles

#### Scenario: Installed version is unknown
- **WHEN** the latest version is known, no install is outdated, one install reports no version or a commit hash, and the user presses `U`
- **THEN** no update runs and the status says that there is nothing to update and that the installed version is unknown in 1 profile

#### Scenario: Latest version is unknown
- **WHEN** all profiles are loaded with a known marketplace state, no latest version is known for the plugin, and the user presses `U`
- **THEN** no update runs and the status says that the latest version is unknown

### Requirement: Update the selected marketplace in all profiles
On a marketplace row, `U` SHALL update that marketplace in every loaded, idle
profile where it is configured, without confirmation. A profile whose
marketplace state is unknown MUST NOT be touched and counts as skipped.

#### Scenario: Marketplace configured in some profiles
- **WHEN** a marketplace is configured in A and B but not in C and the user presses `U` on its row
- **THEN** the marketplace is updated in A and B only

#### Scenario: Marketplace configured nowhere
- **WHEN** all profiles are loaded with a known marketplace state, none has the marketplace, and the user presses `U`
- **THEN** no update runs and the status says so

#### Scenario: Marketplace state unknown in one profile
- **WHEN** the marketplace is configured in A, the marketplace list of B failed to load, and the user presses `U`
- **THEN** the marketplace is updated in A only and the summary counts 1 skipped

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
- **WHEN** all profiles are loaded with a known marketplace state, no plugin kept by the filters is outdated, and the user presses `A`
- **THEN** no prompt opens and the status says there are no outdated plugins to update

### Requirement: Nothing can be updated
If `U` or `A` finds no update it can run, and an install was skipped, a profile
is not loaded, or its marketplace state is unknown, it SHALL start nothing, open
no prompt, and report those counts at once. It MUST NOT claim that everything
is up to date or that a latest version is unknown.

#### Scenario: Only skipped installs
- **WHEN** the only outdated installs are at project scope or in busy profiles and the user presses `U` or `A`
- **THEN** the status says there is nothing to update and counts them as skipped

#### Scenario: A profile is not loaded
- **WHEN** no loaded profile has an outdated install, one profile is loading or failed to load, and the user presses `U` or `A`
- **THEN** the status says there is nothing to update and that 1 profile is not loaded

#### Scenario: Marketplace state unknown
- **WHEN** no install is outdated, the marketplace list of one loaded profile failed, and the user presses `U` on a plugin row or `A`
- **THEN** the status says there is nothing to update and that the marketplaces of 1 profile are unknown

#### Scenario: The next bulk update is possible
- **WHEN** a bulk key found nothing it can run and the user presses `U` on a plugin that can be updated
- **THEN** that update starts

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
share a name with another plugin the filters keep MUST be shown with their
marketplace.

#### Scenario: More than ten plugins
- **WHEN** 13 plugins would be updated and the terminal is wide enough for 10 names
- **THEN** the prompt lists the first 10 names followed by `+3 more`

#### Scenario: Narrow terminal
- **WHEN** the names do not fit in the rows of the help lines
- **THEN** fewer names are listed, the `+N more` count covers all the others, and no line exceeds the terminal width

#### Scenario: Same name in two marketplaces
- **WHEN** two listed plugins have the same name in different marketplaces
- **THEN** both are listed as `name@marketplace`

#### Scenario: Same name outside the plan
- **WHEN** a listed plugin has the same name as a visible plugin of another marketplace that `A` does not update
- **THEN** it is listed as `name@marketplace`

### Requirement: One write at a time per profile
Bulk updates SHALL run in parallel across profiles and sequentially within one
profile. A profile MUST accept no other change and no plugin reload until its
bulk updates finish, and a second bulk update MUST be refused while one is
running. Reading MCP servers stays possible.

#### Scenario: Two plugins in one profile
- **WHEN** a bulk update covers two plugins in one profile
- **THEN** the second update starts only after the first one ended

#### Scenario: Other action during a bulk update
- **WHEN** a bulk update still has work in a profile and the user starts an action there
- **THEN** the action is refused with a hint that an action is in progress

#### Scenario: Reload during a bulk update
- **WHEN** a bulk update still has work in profile A but not in B and the user presses `r` on the Plugins tab
- **THEN** B reloads and A does not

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
the summary MUST be shown as an error and start with the number failed and the
first failure, so that a narrow terminal cuts off only the other counts.

#### Scenario: Partial failure
- **WHEN** 4 updates succeed and 1 fails
- **THEN** the summary reports 4 updated and 1 failed, and names the plugin, the profile and the error

#### Scenario: Failure in an 80-column terminal
- **WHEN** the update of `alpha-lsp@example-market` in profile `work` fails with the reason `no network` while another profile is not loaded, in an 80-column terminal
- **THEN** the summary starts with `1 failed: alpha-lsp@example-market in work: no network`

#### Scenario: Installs that cannot be updated
- **WHEN** an outdated install is at project or local scope, or its profile has an action in progress
- **THEN** it is not updated and the summary counts it as skipped

#### Scenario: Profile not loaded
- **WHEN** a profile is loading or failed to load when the bulk update starts
- **THEN** it is not touched and the summary reports it as not loaded

### Requirement: The summary is not lost
The summary SHALL stay until it was on screen and the user pressed a key. An
open prompt hides it only until the prompt is answered, and the result of
another action MUST NOT replace it. That result is shown after the summary,
unless the key that dismisses the summary produces its own message.

#### Scenario: Prompt open when the bulk update ends
- **WHEN** a bulk update ends while a prompt for another profile is open and the user answers the prompt, with `y` or with another key
- **THEN** the summary is shown after the answer

#### Scenario: Other action ends after the bulk update
- **WHEN** the summary is on screen and an action in another profile fails
- **THEN** the summary stays, and the failure is shown after a key press that produces no message of its own, such as `j` or `tab`, also from the focused filter input

#### Scenario: Refusal during the bulk update
- **WHEN** `U` was refused because a bulk update is running, that update ends, and the user presses a key
- **THEN** the status line does not say that an update is in progress

#### Scenario: Next key
- **WHEN** the summary is on screen, no other message waits, and the user presses a key
- **THEN** the summary is gone

### Requirement: Progress does not hide other messages
The progress of a bulk update SHALL be shown while it runs whenever no prompt
and no message uses the status line, and MUST NOT replace a message.

#### Scenario: Other action fails during a bulk update
- **WHEN** an action in another profile fails while a bulk update runs
- **THEN** the failure stays on screen until the next key press, and then the progress is shown again

### Requirement: Profile data is current after a bulk update
When the updates of a profile end, its data SHALL reload if any of them
succeeded or timed out. If all of them failed cleanly the data MUST stay as is.

#### Scenario: Update succeeded
- **WHEN** a bulk update of a plugin succeeds in a profile
- **THEN** the profile reloads and the cell shows the version the profile now reports

#### Scenario: The profile's own catalog is older
- **WHEN** an update succeeds but the profile's catalog does not have the latest version yet
- **THEN** after the reload the cell still shows its version with `↑`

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
