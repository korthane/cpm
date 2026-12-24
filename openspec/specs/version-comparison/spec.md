# version-comparison Specification

## Purpose

Defines how cpm recognizes and orders plugin versions, which decides what counts as outdated, which latest version wins between profiles, and which changelog sections are shown.

## Requirements

### Requirement: Build metadata has no order
Everything from the first `+` in a version SHALL be ignored when two versions are compared. Two versions that differ only there are equal, so neither is outdated.

#### Scenario: Installed version has build metadata
- **WHEN** version 1.0.0+build.7 is installed and the latest version is 1.0.0
- **THEN** the plugin is not outdated

#### Scenario: Only build metadata differs
- **WHEN** version 1.0.0+1 is installed and the latest version is 1.0.0+2
- **THEN** the plugin is not outdated

#### Scenario: Build metadata that contains a hyphen
- **WHEN** one of the versions 1.0.0+build-7 and 1.0.0 is installed and the other one is the latest version
- **THEN** the plugin is not outdated

#### Scenario: Build metadata after a pre-release
- **WHEN** version 1.0.0-9+build.7 is installed
- **THEN** the plugin is outdated when the latest version is 1.0.0-10, and not outdated when it is 1.0.0-9

#### Scenario: Build metadata on a newer version
- **WHEN** version 1.0.0+9 is installed and the latest version is 1.0.1+1
- **THEN** the plugin is outdated

### Requirement: Pre-releases are ordered by semver
The part after the first `-` SHALL be compared by the semver precedence rules: its dot-separated identifiers one by one, digits-only ones as numbers of any size, others as text, a number before text, and fewer identifiers before more. A pre-release is older than its release.

#### Scenario: Numeric identifiers
- **WHEN** version 1.0.0-9 is installed and the latest version is 1.0.0-10
- **THEN** the plugin is outdated

#### Scenario: Numeric identifier after a word
- **WHEN** version 1.0.0-rc.9 is installed and the latest version is 1.0.0-rc.10
- **THEN** the plugin is outdated

#### Scenario: Digits joined to a word
- **WHEN** version 1.0.0-rc9 is installed and the latest version is 1.0.0-rc10
- **THEN** the plugin is not outdated, because semver compares `rc9` and `rc10` as text

#### Scenario: Number before text that starts with a digit
- **WHEN** version 1.0.0-2 is installed and the latest version is 1.0.0-1a
- **THEN** the plugin is outdated

#### Scenario: Two texts that start with digits
- **WHEN** version 1.0.0-rc.10a is installed and the latest version is 1.0.0-rc.2a
- **THEN** the plugin is outdated, because both identifiers are text

#### Scenario: Additional identifier is zero
- **WHEN** version 1.0.0-beta is installed and the latest version is 1.0.0-beta.0
- **THEN** the plugin is outdated

#### Scenario: Semver example order
- **WHEN** the versions 0.9.0, 1.0.0-alpha, 1.0.0-alpha.1, 1.0.0-alpha.beta, 1.0.0-beta, 1.0.0-beta.2, 1.0.0-beta.11, 1.0.0-rc.1 and 1.0.0 are compared
- **THEN** each one is older than the next

#### Scenario: Hyphen inside the pre-release
- **WHEN** version 1.0.0-pre-x.9 is installed and the latest version is 1.0.0-pre-x.10
- **THEN** the plugin is outdated

#### Scenario: Numbers larger than a machine integer
- **WHEN** version 1.0.0-99999999999999999999 is installed and the latest version is 1.0.0-100000000000000000000
- **THEN** the plugin is outdated

### Requirement: Any count of version numbers
Versions with fewer or more than three numbers SHALL be compared number by number, a missing number counts as 0, and a leading `v` is ignored. This SHALL also hold when a pre-release or build part follows.

#### Scenario: Missing number
- **WHEN** version 1.2 is installed and the latest version is v1.2.0
- **THEN** the plugin is not outdated

#### Scenario: Missing number before a pre-release
- **WHEN** version 1.0-rc1 is installed and the latest version is v1.0.0-rc1
- **THEN** the plugin is not outdated

#### Scenario: Leading zeros
- **WHEN** version 1.2.03 is installed
- **THEN** the plugin is outdated when the latest version is 1.2.4, and not outdated when it is 1.2.3

#### Scenario: Text joined to a number
- **WHEN** the versions 1.0.0rc1, 1.0.0rc2 and 1.0.0 are compared
- **THEN** each one is older than the next, as before this change

#### Scenario: Four numbers
- **WHEN** version 1.2.3.4 is installed and the latest version is 1.2.3.10
- **THEN** the plugin is outdated

#### Scenario: Number larger than a machine integer
- **WHEN** version 1.0.9 is installed and the latest version is 1.0.10000000000000000000
- **THEN** the plugin is outdated

#### Scenario: Profiles in any order
- **WHEN** three profiles have the latest versions 1.0.9, 1.0.10000000000000000000 and 1.0.2rc1 of one plugin
- **THEN** the latest version shown is 1.0.10000000000000000000 for every order of the profiles

### Requirement: Changelog headings can carry build metadata
A changelog heading whose version has build metadata SHALL count as a version heading: it ends the section above it, and its own section is shown only when its version is in the requested range.

#### Scenario: Old section with build metadata
- **WHEN** a changelog has the sections `## 1.0.0` and `## 0.9.0+1`, version 0.9.0 is installed and the latest version is 1.0.0
- **THEN** only the section of 1.0.0 is shown

#### Scenario: Old section with pre-release and build metadata
- **WHEN** a changelog has the sections `## 1.0.0` and `## 1.0.0-rc.1+build.7`, version 1.0.0-rc.1 is installed and the latest version is 1.0.0
- **THEN** only the section of 1.0.0 is shown

#### Scenario: Latest section with build metadata
- **WHEN** the latest version is 1.0.0 and the changelog heading is `## [1.0.0+5]`
- **THEN** the section of that heading is shown
