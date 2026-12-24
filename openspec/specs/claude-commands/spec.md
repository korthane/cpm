# claude-commands Specification

## Purpose

Defines how cpm judges the result of a `claude` command it ran, in particular when `claude` ended but one of its child processes keeps the output open.

## Requirements

### Requirement: A completed change is a success
When `claude` ended successfully, a command that changes a profile SHALL count as done, also when a child process keeps the output open. The one exception is an expired time limit, see below. This covers every install, update, enable, disable and remove of a plugin, every change of a marketplace, the removal of an MCP server, and the marketplace refresh.

#### Scenario: Single update
- **WHEN** the user updates a plugin, `claude` ends successfully, and a child process keeps the output open
- **THEN** cpm reports the update as done and reloads the profile

#### Scenario: Bulk update
- **WHEN** this happens during one step of a bulk update
- **THEN** the step counts as updated and the bulk update continues

#### Scenario: Install that adds the marketplace first
- **WHEN** this happens while cpm adds the marketplace that a plugin needs
- **THEN** cpm continues with the install of the plugin

#### Scenario: Output closes just after the time limit
- **WHEN** `claude` ended successfully within the time limit, and its child process closes the output after the limit but before cpm gives up on it
- **THEN** the change counts as done

#### Scenario: Marketplace refresh
- **WHEN** this happens during the marketplace refresh of a load or of `cpm refresh`
- **THEN** the catalog is not marked as stale and `cpm refresh` reports success for the profile

### Requirement: Failures of a change stay failures
A change SHALL be reported as failed when `claude` ended with an error, also when a child process keeps the output open.

#### Scenario: Error and open output
- **WHEN** the user started a change and `claude` ends with exit status 1 while a child process keeps the output open
- **THEN** cpm reports the change as failed, and the reported error contains the message that `claude` printed

#### Scenario: Refresh that fails during a load
- **WHEN** the marketplace refresh of a load ends with exit status 1 while a child process keeps the output open
- **THEN** the load continues with the cached catalog, which is marked as stale

### Requirement: An expired time limit stays uncertain
A change SHALL NOT count as done when cpm stopped `claude` because the time limit expired, or when the limit has expired by the time cpm gives up on output that stayed open. Output that closed by itself before that is no such case. For a change that the user started in the TUI, cpm reports a failure and reloads the profile, because the profile can be changed.

#### Scenario: Refresh during a load
- **WHEN** the time limit of the marketplace refresh expires during a load and cpm stops `claude`
- **THEN** the load continues with the cached catalog, which is marked as stale

#### Scenario: Time limit expires while the output is open
- **WHEN** the user started a change, `claude` ended successfully, a child process keeps the output open until cpm gives up on it, and the time limit has expired by then
- **THEN** cpm reports a failure and reloads the profile

### Requirement: Output that can be incomplete is not trusted
A command whose output cpm shows as a list (plugins, marketplaces, MCP servers) SHALL fail when a child process keeps the output open longer than cpm waits for it, because the output can end in the middle of a line.

#### Scenario: MCP list with an unfinished line
- **WHEN** `claude mcp list` ends successfully while a child process keeps the output open longer than cpm waits, with the last line unfinished
- **THEN** the MCP tab shows an error for the profile and not a server with a cut target

### Requirement: Child processes continue
cpm SHALL NOT send a stop signal to a child process that is still running after `claude` ended successfully within the time limit, because it can be legitimate background work. cpm closes only its own end of the output, so a later write of the child can fail.

#### Scenario: Background process
- **WHEN** `claude` ended successfully and its child process is still running without writing output
- **THEN** cpm goes on and the child process keeps running
