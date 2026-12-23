# Spec Delta

## Purpose

Defines how cpm judges the result of a `claude` command it ran, in particular when `claude` ended but one of its child processes keeps the output open.

## ADDED Requirements

### Requirement: A completed change is a success
When `claude` ended successfully within the time limit, a command that changes a profile SHALL count as done, also when a child process keeps the output open. This covers every install, update, enable, disable and remove of a plugin, every change of a marketplace, the removal of an MCP server, and the marketplace refresh.

#### Scenario: Single update
- **WHEN** the user updates a plugin, `claude` ends successfully, and a child process keeps the output open
- **THEN** cpm reports the update as done and reloads the profile

#### Scenario: Bulk update
- **WHEN** this happens during one step of a bulk update
- **THEN** the step counts as updated and the bulk update continues

#### Scenario: Install that adds the marketplace first
- **WHEN** this happens while cpm adds the marketplace that a plugin needs
- **THEN** cpm continues with the install of the plugin

#### Scenario: Marketplace refresh
- **WHEN** this happens during the marketplace refresh of a load or of `cpm refresh`
- **THEN** the catalog is not marked as stale and `cpm refresh` reports success for the profile

### Requirement: Failures of a change stay failures
A change SHALL be reported as failed when `claude` ended with an error, also when a child process keeps the output open.

#### Scenario: Error and open output
- **WHEN** `claude` ends with exit status 1 while a child process keeps the output open
- **THEN** cpm reports the failure with the message that `claude` printed

### Requirement: An expired time limit stays uncertain
When the time limit of a change expired before cpm had its result, the result SHALL be uncertain: cpm reports a failure and reloads the profile, because the change can be partly done.

#### Scenario: Time limit expires while the output is open
- **WHEN** `claude` ended successfully, a child process keeps the output open, and the time limit expires before cpm stops waiting for the output
- **THEN** cpm reports a failure and reloads the profile

### Requirement: Output that can be incomplete is not trusted
A command whose output cpm shows as a list (plugins, marketplaces, MCP servers) SHALL fail when a child process keeps the output open, because the output can end in the middle of a line.

#### Scenario: MCP list with an unfinished line
- **WHEN** `claude mcp list` ends successfully while a child process still writes the last line
- **THEN** the MCP tab shows an error for the profile and not a server with a cut target

### Requirement: Child processes continue
cpm SHALL NOT stop a child process that is still running after `claude` ended successfully within the time limit, because it can be legitimate background work.

#### Scenario: Background process
- **WHEN** `claude` ended successfully and its child process is still running
- **THEN** cpm goes on and the child process keeps running
