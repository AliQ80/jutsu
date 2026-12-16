## ADDED Requirements

### Requirement: Windows installation guidance

The installation page SHALL provide a Windows PowerShell quick-install command alongside Linux/macOS guidance, describe the per-user install location and PATH behavior, and explain upgrading by rerunning the installer. It SHALL document downloading and invoking the script file with version and destination overrides, Windows-native manual ZIP setup, Windows source-build commands, Go installation PATH requirements, and the `jj` prerequisite. It SHALL distinguish PowerShell commands from Unix shell commands and explain how to recover from an executable-in-use or PATH setup failure.

#### Scenario: Windows user chooses quick installation
- **WHEN** a Windows user reads the installation page
- **THEN** they can find a copyable PowerShell quick-install command, prerequisites, install location, PATH behavior, and upgrade instructions

#### Scenario: Windows user chooses an alternative
- **WHEN** a Windows user chooses manual ZIP installation, a pinned version, a custom destination, Go installation, or a source build
- **THEN** the page supplies Windows-appropriate commands and PATH instructions without requiring Unix utilities or binmy

#### Scenario: Windows user encounters a setup failure
- **WHEN** a user reads troubleshooting after an executable-in-use or PATH update error
- **THEN** the page explains closing Jutsu before retrying or manually adding the installation directory to their user PATH
