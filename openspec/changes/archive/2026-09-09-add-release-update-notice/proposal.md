## Why

Users have no in-app indication that a newer Jutsu release is available. They must discover upgrades outside the TUI, even though release information is published on GitHub.

## What Changes

- Check GitHub asynchronously at startup for Jutsu's latest published release.
- Compare the latest release against the running Jutsu version and show a persistent in-app update notice only when a newer release exists.
- Keep the notice out of the crowded help bar by rendering it as its own responsive status row.
- Extend the About modal with the available release version and release URL when an update is detected.
- Keep startup usable when offline or when release lookup fails by failing silently.

## Capabilities

### New Capabilities
- `release-update-notice`: Detects newer Jutsu GitHub releases and presents a persistent, responsive in-app update notification.

### Modified Capabilities
- `about-modal`: Displays update details when a newer Jutsu release has been detected.

## Impact

- Affects startup commands and Bubble Tea update state in `commands_exec.go` and `model.go`.
- Affects frame, status-row, help-bar, and About-modal rendering in `view.go`.
- Adds GitHub Releases API access using the Go standard library; no new runtime dependency is expected.
- Requires focused tests for version comparison, lookup failures, responsive presentation, and About-modal details.
