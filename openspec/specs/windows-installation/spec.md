# windows-installation Specification

## Purpose

Provide Windows users with a native, repeatable installation path using verified Jutsu release binaries without requiring administrator privileges or Go.

## Requirements

### Requirement: Native PowerShell installation

The project SHALL provide `install.ps1`, compatible with Windows PowerShell 5.1 and PowerShell 7 on Windows. It SHALL select the release ZIP for the native operating-system architecture (amd64 or arm64), install the latest release by default, and accept `-Version` and `-InstallDir` overrides when invoked as a script file. Unsupported platforms or architectures SHALL fail with a clear error before installation.

#### Scenario: Default installation
- **WHEN** a Windows user runs the installer on a supported architecture without overrides
- **THEN** the latest matching release's `jutsu.exe` is installed to `%LOCALAPPDATA%\Programs\jutsu` without elevation

#### Scenario: Pinned installation to a custom directory
- **WHEN** a user invokes the script with `-Version v1.2.3` and a writable `-InstallDir`
- **THEN** that release is installed to the specified directory, including when its path contains spaces

#### Scenario: Native ARM64 system
- **WHEN** the installer runs on ARM64 Windows through an emulated x64 PowerShell process
- **THEN** it selects the arm64 release rather than using the process architecture

#### Scenario: Unsupported platform
- **WHEN** the host platform or native architecture is unsupported
- **THEN** the installer reports the unsupported target and does not modify the installation or PATH

### Requirement: Verified release installation

The installer SHALL verify the downloaded archive's SHA-256 against the exact matching entry in the same release's `checksums.txt` before extraction and replacement. Failed downloads, absent or ambiguous checksum entries, mismatches, or missing executables SHALL fail without replacing an existing installation or changing PATH. Temporary downloads SHALL be cleaned up on success and failure.

#### Scenario: Invalid checksum
- **WHEN** the archive checksum differs from its release checksum
- **THEN** installation fails clearly and any existing executable and PATH remain unchanged

#### Scenario: Incomplete release
- **WHEN** the selected release cannot be downloaded or lacks a unique matching checksum or `jutsu.exe`
- **THEN** installation fails clearly without replacing an existing executable or changing PATH

### Requirement: Per-user command availability

After successful installation, the installer SHALL add its destination to the user's persistent PATH and the current PowerShell process PATH, preserving existing entries and avoiding duplicate destination entries. It SHALL report the installed version and location. If `jj` is unavailable, it SHALL show prerequisite guidance without treating Jutsu installation as a failure.

#### Scenario: New PATH entry
- **WHEN** installation succeeds and the destination is absent from PATH
- **THEN** the destination is added for the current shell and future user sessions without changing the machine PATH

#### Scenario: Missing jj
- **WHEN** installation succeeds but `jj` cannot be found
- **THEN** the installer reports success and displays a warning with the official jj installation link

### Requirement: Repeatable installation and upgrades

Rerunning the installer SHALL replace the destination executable with the selected verified release without duplicating PATH entries. If replacement fails, including because the executable is in use, it SHALL preserve the existing executable and report an actionable error. It SHALL report a PATH update failure separately from a successful executable installation.

#### Scenario: Upgrade by rerunning
- **WHEN** a user reruns the installer after a newer release becomes available
- **THEN** the new verified executable replaces the old one and the destination appears at most once in each PATH scope updated by the installer

#### Scenario: Executable is locked
- **WHEN** Windows prevents replacing a running Jutsu executable
- **THEN** the installer preserves the old executable and asks the user to close Jutsu and retry

#### Scenario: Persistent PATH update fails
- **WHEN** the executable is installed but the user PATH cannot be persisted
- **THEN** the installer identifies the installed location and provides manual PATH setup guidance instead of claiming full setup succeeded
