## MODIFIED Requirements

### Requirement: The about modal displays the Jutsu title, version, and GitHub link

While the about modal is open, the system SHALL display the centered title "Jutsu", the value of the build-stamped `jutsuVersion` (rendered verbatim — goreleaser stamps the tag with its `v` prefix, so a release build reads `jutsu v<release-tag>` while a dev build reads `jutsu dev`), and the published documentation URL `https://aliq80.github.io/jutsu/`. When a newer Jutsu release has been detected during the current session, the modal SHALL also display that release version and its published release URL. When a newer release is available, the modal SHALL additionally provide the keyboard-accessible Update and restart action and display update progress, cancellation availability, and actionable errors. Update controls SHALL fit the available terminal size without wrapping outside the modal. The modal SHALL NOT introduce unrelated icons, lists, checkboxes, or controls; update key hints are permitted within the modal.

#### Scenario: Release build shows the stamped version

- **WHEN** a release build (built with `-ldflags -X main.jutsuVersion=<tag>`) opens the about modal
- **THEN** the modal shows `jutsu <release-tag>` (e.g. `jutsu v1.2.3`) and `https://aliq80.github.io/jutsu/`

#### Scenario: Dev build without ldflag stamp, inside a jj repo with tags, shows the latest tag

- **WHEN** a development build (run via `go run .` or `go build` without the ldflag) starts inside a jj repository that has at least one tag, and the user opens the about modal
- **THEN** the runtime version-fallback has replaced the "dev" default with the latest tag rendered verbatim (e.g. `jutsu 0.5.0`) and the modal shows that value and `https://aliq80.github.io/jutsu/`

#### Scenario: Dev build without ldflag stamp, no jj repo or no tags, shows "dev"

- **WHEN** a development build starts and either jj is not on PATH or the current working directory is not a jj repository or the repository has no tags, and the user opens the about modal
- **THEN** `jutsuVersion` remains `"dev"` and the modal shows `jutsu dev` and `https://aliq80.github.io/jutsu/`

#### Scenario: Update details appear after a newer release is detected

- **WHEN** the startup release check has detected a newer Jutsu release and the user opens the about modal
- **THEN** the modal displays the newer release version and its published release URL alongside the running-version information

#### Scenario: No update details appear when no newer release is detected

- **WHEN** the startup release check did not detect a newer Jutsu release
- **THEN** the modal displays no update version or release URL


#### Scenario: Update action appears with a newer release

- **WHEN** a newer release is detected and About is opened
- **THEN** the modal offers Update and restart with a visible keyboard binding while retaining the version, documentation URL, and release URL

#### Scenario: Update controls fit a small terminal

- **WHEN** update controls or status text exceed the modal width
- **THEN** the modal uses a bounded presentation and preserves access to the action and dismissal keys

### Requirement: User can close the about modal with `esc`

When the about modal is open, no update commit is in progress, and the user presses `esc`, the system SHALL close the modal and return focus to the same pane that was focused before it opened.

#### Scenario: `esc` closes the about modal

- **WHEN** the about modal is open, no update commit is in progress, and the user presses `esc`
- **THEN** the modal disappears, the dimmed backdrop is replaced by the live app frame, and the previously focused pane regains focus

#### Scenario: `esc` while the about modal is closed does nothing

- **WHEN** the about modal is not open and the user presses `esc`
- **THEN** the system behaves exactly as it does today (returns focus from the command bar / output / docs pane to the last composer pane, or no-ops if focus is already in a composer pane)

Before commit, an active update SHALL be cancelled and cleaned up before this action completes. During commit, this binding SHALL NOT interrupt installation or restart.

#### Scenario: Binding during update commit

- **WHEN** the user presses `esc` while update commit is in progress
- **THEN** the app continues the update handoff and indicates that restart is underway

### Requirement: `q` inside the about modal quits the app

When the about modal is open, no update commit is in progress, and the user presses `q`, the system SHALL quit the application. `q` SHALL NOT close the about modal; it always quits, matching `q`'s behavior in every other non-input pane.

#### Scenario: `q` while the about modal is open

- **WHEN** the about modal is open, no update commit is in progress, and the user presses `q`
- **THEN** the application exits

Before commit, an active update SHALL be cancelled and cleaned up before this action completes. During commit, this binding SHALL NOT interrupt installation or restart.

#### Scenario: Binding during update commit

- **WHEN** the user presses `q` while update commit is in progress
- **THEN** the app continues the update handoff and indicates that restart is underway
