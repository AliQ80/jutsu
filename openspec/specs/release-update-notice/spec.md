## Purpose

Surfaces a newer published Jutsu release inside the TUI without disrupting command composition or the existing help-bar layout.

## Requirements

### Requirement: The app checks for a newer Jutsu release at startup

On startup, the system SHALL asynchronously retrieve the latest published Jutsu release from the project's GitHub Releases endpoint. The system SHALL compare that release with the running Jutsu version when the running version is a parseable release version. Lookup failures, malformed release data, development versions without a comparable version, and non-newer releases SHALL not interrupt startup or display a notification.

#### Scenario: A newer release is available

- **WHEN** the running Jutsu version is a parseable release version and GitHub reports a later published release
- **THEN** the system records the newer release version and its release URL for presentation in the current session

#### Scenario: The running release is current

- **WHEN** GitHub reports the same release version as the running Jutsu version
- **THEN** the system does not display an update notification

#### Scenario: Release lookup fails

- **WHEN** the GitHub release lookup cannot complete or returns unusable release data
- **THEN** the TUI remains usable and the system does not display an update notification

#### Scenario: A development build has no comparable release version

- **WHEN** the running Jutsu version is not a parseable release version
- **THEN** the system does not display an update notification

### Requirement: A newer release is shown in a persistent responsive status row

When a newer Jutsu release is recorded, the system SHALL display an update status row for the remainder of the current application session. The row SHALL be separate from the help bar and SHALL NOT remove, wrap, or overlap help-bar hints, the working-directory badge, or the jj compatibility badge. The row SHALL use a concise representation that fits the available terminal width and SHALL be omitted when no safe representation fits.

#### Scenario: Wide terminal shows the full update message

- **WHEN** a newer Jutsu release is available and the terminal has room for the full message
- **THEN** the status row identifies the available Jutsu version and directs the user to `?` for details

#### Scenario: Narrow terminal shows a compact update message

- **WHEN** a newer Jutsu release is available but the full update message does not fit
- **THEN** the status row displays a shorter message that identifies the available Jutsu version without wrapping or altering the help bar

#### Scenario: Terminal is too narrow for an update row

- **WHEN** a newer Jutsu release is available but no update message can fit safely in the terminal width
- **THEN** the system omits the status row and preserves the existing frame layout

#### Scenario: No newer release exists

- **WHEN** no newer Jutsu release is recorded
- **THEN** the application renders its existing frame without an update status row
