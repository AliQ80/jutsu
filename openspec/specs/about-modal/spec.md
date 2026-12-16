## Purpose

Lets users confirm which build of Jutsu they are running without leaving the TUI, by surfacing the build-stamped version and GitHub repository link through a keyboard-triggered popup.

## Requirements

### Requirement: User can open the about modal with `?`

When the user presses `?` from any pane except the inputs pane, the system SHALL display the about modal. The modal SHALL remain open until dismissed.

#### Scenario: `?` opens the about modal from a composer pane

- **WHEN** the user is focused on the Categories, Commands, Sub-commands, or Flags pane and presses `?`
- **THEN** the about modal becomes visible and covers the composer, output, and help-bar area with a dimmed backdrop of the current app frame

#### Scenario: `?` opens the about modal from the output, docs, or command bar pane

- **WHEN** the user is focused on the output viewport, docs viewport, or command bar and presses `?`
- **THEN** the about modal becomes visible with a dimmed backdrop of the current app frame

#### Scenario: `?` does not open the about modal while typing in the inputs pane

- **WHEN** the user is focused on the inputs pane and presses `?`
- **THEN** the about modal does NOT appear and `?` is handled as a literal character by the focused text input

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

### Requirement: The about modal freezes the application backdrop while open

When the user opens the about modal, the system SHALL capture the current application frame as the modal backdrop. The displayed backdrop SHALL remain unchanged for the lifetime of that modal, even if asynchronous command results, spinner updates, focus changes, or other state updates occur behind it. Closing the modal SHALL discard the snapshot so the live application frame is shown again.

#### Scenario: Opening the about modal captures the current frame

- **WHEN** the user presses `?` from any pane where the about modal is allowed
- **THEN** the about modal appears over a dimmed snapshot of the application frame that existed immediately before the modal opened

#### Scenario: Background state changes do not alter the open modal backdrop

- **WHEN** the about modal is open and the application receives an update that would change the underlying frame
- **THEN** the modal continues to display the original dimmed snapshot while the modal remains open

#### Scenario: Closing the about modal restores the live frame

- **WHEN** the user presses `esc` to close the about modal
- **THEN** the snapshot is released and the next frame reflects the current live application state rather than the stale modal backdrop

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

### Requirement: The about modal shares the modal mutex with other modals

When another modal is already open (the global-options modal, the SSH host-key approval modal, or the auth modal), pressing `?` SHALL NOT open the about modal. Conversely, while the about modal is open, the other modals' key handlers SHALL remain blocked, matching the existing modal-mutex behavior.

#### Scenario: Pressing `?` while the global-options modal is open

- **WHEN** the global-options modal is open and the user presses `?`
- **THEN** the global-options modal keeps focus and the about modal does NOT appear

#### Scenario: A remote-prompt modal that wants to open while the about modal is open

- **WHEN** the about modal is open and a command finishes that would normally trigger the auth or SSH host-key approval modal
- **THEN** the remote-prompt modal waits to open until the user closes the about modal (the existing modal-mutex behavior; not changed by this capability)

### Requirement: The help bar advertises the `?` binding

The help bar SHALL include an entry for `?` with the description `about` in every pane where `?` opens the about modal — composer panes (Categories / Commands / Sub-commands / Flags), the output pane, the docs pane, and the command bar. The entry SHALL be positioned immediately before the `q quit` entry (or at the end of the entry list in panes that have no `q`, such as the docs pane). The inputs pane SHALL NOT advertise `?` because `?` is a literal character there.

#### Scenario: `?` appears in the help bar on a composer pane, before `q`

- **WHEN** focus is on the Categories, Commands, Sub-commands, or Flags pane
- **THEN** the help bar contains an entry rendered as `?` followed by `about`, positioned immediately before the `q quit` entry

#### Scenario: `?` does not appear in the help bar on the inputs pane

- **WHEN** focus is on the inputs pane
- **THEN** the help bar does NOT contain an entry for `?`
