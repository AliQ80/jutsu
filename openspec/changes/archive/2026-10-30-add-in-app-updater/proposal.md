## Why

Jutsu already announces newer releases, but users must leave the app and run an installer to upgrade. An explicit update action in About will let users download, verify, install, and restart into a release on Linux, macOS, and Windows.

## What Changes

- Add an “Update and restart” action to About when a newer release is available, with keyboard access and visible progress and errors.
- Download the selected release archive for the current OS and architecture and verify its SHA-256 against the release checksum manifest before installation.
- Safely replace the executable, preserving the previous binary on installation failure; use a helper on Windows to complete replacement after the app exits.
- Restart in the same working directory with the original invocation arguments and inherited environment.
- Handle custom installation paths, symlinks, unwritable destinations, cancellation, and concurrent update attempts.
- Keep package-manager integration, unattended updates, a standalone update CLI, and preservation of transient TUI state out of scope.

## Capabilities

### New Capabilities

- `in-app-update`: User-initiated, verified release installation and restart across supported platforms.

### Modified Capabilities

- `about-modal`: Permit the update action and its progress, cancellation, and error UI while retaining existing About information and backdrop behavior.

## Impact

- About rendering and input routing in `view.go` and `model.go`; asynchronous release/download commands alongside `commands_exec.go`.
- Platform-specific installation/restart code and the application entry point for a private Windows helper mode.
- Existing GitHub release archives and `checksums.txt`; no new hosted service or package-manager publishing.
- Unit tests, Windows integration checks, and installation documentation.
