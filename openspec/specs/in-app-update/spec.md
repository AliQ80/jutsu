# in-app-update Specification

## Purpose

Allows users to explicitly install a verified Jutsu release from the About dialog and restart safely on Linux, macOS, and Windows.

## Requirements

### Requirement: Updates require an explicit action

The system SHALL offer Update and restart in About only when a newer published release is recorded. Merely launching Jutsu or opening About SHALL NOT install an update. Activating the action SHALL identify and pin the target version for the entire attempt. At most one attempt per installation SHALL proceed at a time. Updating SHALL be blocked while a composed command or interactive handoff is running, with an explanation.

#### Scenario: User starts an update
- **WHEN** the user activates Update and restart with a newer release available and no command running
- **THEN** the system begins one attempt for that version and displays its progress

#### Scenario: Command is still running
- **WHEN** the user activates the update action while a command or handoff is running
- **THEN** the system explains that the command must finish and does not start installation

#### Scenario: Another update owns the installation
- **WHEN** an attempt is already active for the same installation
- **THEN** a second attempt does not modify the executable and reports the conflict

### Requirement: Release downloads are verified before installation

The system SHALL select the project's release asset for the running OS and architecture, supporting Linux, macOS, and Windows on amd64 and arm64. It SHALL download over HTTPS and verify the archive SHA-256 against exactly one matching entry in that release's checksums.txt before extracting the expected executable. Unsupported platforms, unavailable assets, failed downloads, invalid archives, and checksum failures SHALL produce an actionable error without modifying the installed executable. Extraction SHALL NOT write archive paths outside its staging area.

#### Scenario: Matching release is verified
- **WHEN** the archive matches the selected platform and checksum
- **THEN** the expected executable is staged for installation

#### Scenario: Verification or download fails
- **WHEN** the manifest is missing, ambiguous, or mismatched, or downloading or extraction fails
- **THEN** installation stops, the existing binary remains usable, and About shows an error with retry available

#### Scenario: Platform asset is unavailable
- **WHEN** no supported matching asset exists
- **THEN** the system explains the limitation and retains the release link for manual installation

### Requirement: Installation preserves the executable path and supports recovery

The system SHALL update the resolved executable at its actual installation location, including custom directories, while preserving an invocation symlink. It SHALL check destination permissions before committing and SHALL NOT automatically request elevated privileges. It SHALL stage a complete executable before replacement, preserve required executable permissions, and retain the previous executable until replacement and restart launch succeed. A replacement failure SHALL preserve or restore the previous executable. Windows SHALL complete replacement only after the original process exits. Errors after that exit SHALL be shown in the terminal with recovery instructions.

#### Scenario: Custom path or symlink installation
- **WHEN** Jutsu was launched from a custom location or through a symlink
- **THEN** the resolved executable is updated without changing that location or replacing the symlink

#### Scenario: Destination is unwritable
- **WHEN** the destination cannot be updated by the current user
- **THEN** the app remains open and explains how to use the existing installer or a writable installation

#### Scenario: Replacement fails
- **WHEN** the new executable cannot be installed
- **THEN** the previous executable is preserved or restored and the failure is reported

#### Scenario: Windows executable is running
- **WHEN** a verified Windows update reaches installation
- **THEN** replacement waits for the original Jutsu process to exit before modifying its executable

### Requirement: Update progress and cancellation are explicit

About SHALL display downloading, verifying, preparing, and installing/restarting phases without blocking rendering. During archive downloading, About SHALL show a progress bar and received byte count. When the response supplies a positive total size, it SHALL also show the total size and a bounded completion percentage; otherwise it SHALL show an indeterminate indicator without inventing a percentage. Progress rendering SHALL fit the available modal width and SHALL NOT block downloading or cancellation. Before installation commits, Esc SHALL cancel the update, clean up its staging resources, close About, and restore the previous pane. Quitting before commit SHALL cancel and clean up the attempt. Once commit begins, cancellation SHALL be unavailable and its controls SHALL say so. Errors before commit SHALL leave Jutsu usable with retry available. Closing About without an active attempt SHALL retain its existing Esc and q behavior.

#### Scenario: User cancels a download
- **WHEN** the user presses Esc before commit
- **THEN** the attempt is cancelled, temporary resources are released, the previous pane regains focus, and the installed executable is unchanged

#### Scenario: Commit has started
- **WHEN** installation has committed and the user presses Esc or q
- **THEN** the update handoff continues without interruption and the UI or terminal identifies that restart is underway

#### Scenario: Download size is known
- **WHEN** archive bytes arrive with a positive response content length
- **THEN** About updates its progress bar, percentage, and received/total size before the download finishes

#### Scenario: Download size is unknown
- **WHEN** archive bytes arrive without a positive response content length
- **THEN** About shows an indeterminate indicator and received byte count without a completion percentage

### Requirement: Successful updates restart in the original context

After installation, the system SHALL launch the updated executable in the original working directory with the original application arguments and inherited environment. The terminal SHALL be restored before handoff, and the new TUI SHALL own normal input and output. Transient composer and viewport state SHALL NOT be restored. If launching the new process fails, the system SHALL attempt to restore the previous executable and report the error and a manual relaunch command; it SHALL retain a recovery copy if restoration fails.

#### Scenario: Restart succeeds
- **WHEN** installation and restart launch succeed
- **THEN** the updated app starts in the same working directory with the original arguments and environment and the old process terminates

#### Scenario: Restart launch fails
- **WHEN** the replacement process cannot be launched
- **THEN** the previous binary is restored when possible and the user receives recovery instructions
