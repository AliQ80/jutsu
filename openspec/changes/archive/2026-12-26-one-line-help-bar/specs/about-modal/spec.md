# Spec Delta

## ADDED Requirements

### Requirement: The about modal shows the working folder

The about modal SHALL show the name of the folder Jutsu runs in, complete whenever it fits inside the modal at the current terminal width.

#### Scenario: Name is shortened in the help bar

- **WHEN** the help bar shortens or hides the folder name and the user opens the about modal in an 80-column terminal
- **THEN** the modal shows the complete name of a folder of up to 60 columns

### Requirement: The about modal shows the Jutsu update status

The about modal SHALL state the result of the startup release check beside the running Jutsu version. A check that failed or did not apply SHALL NOT be reported as up to date.

#### Scenario: Running release is current

- **WHEN** the release check succeeds and finds no newer release for a release build
- **THEN** the modal says that Jutsu is up to date

#### Scenario: Newer release exists

- **WHEN** the release check finds a newer release
- **THEN** the modal says that an update is available and keeps the existing update details and action

#### Scenario: Check failed

- **WHEN** the release check fails, such as when offline
- **THEN** the modal says that it could not check for updates

#### Scenario: Check still running

- **WHEN** the release check has not finished
- **THEN** the modal says that it is checking

#### Scenario: Build from source

- **WHEN** the running build has no release version to compare
- **THEN** the modal says that it is a source build and does not claim that it is up to date

### Requirement: The about modal explains the jj status

The about modal SHALL show the installed jj version and state in words whether it works with Jutsu. When it does not match, the modal SHALL name the supported version and say whether the installed one is older or newer.

#### Scenario: jj matches

- **WHEN** the installed version is 0.46.0 or 0.46.1
- **THEN** the modal shows that version and says that it works with Jutsu

#### Scenario: jj is newer

- **WHEN** the installed version is 0.47.1
- **THEN** the modal shows `0.47.1` and says that it is newer than the supported 0.46.0

#### Scenario: jj is older

- **WHEN** the installed version is 0.45.0
- **THEN** the modal shows `0.45.0` and says that it is older than the supported 0.46.0

#### Scenario: jj version is unknown

- **WHEN** the installed version is unknown
- **THEN** the modal says that the jj version was not found and names the supported version
