## MODIFIED Requirements

### Requirement: The about modal displays the Jutsu title, version, and GitHub link

While the about modal is open, the system SHALL display the centered title "Jutsu", the value of the build-stamped `jutsuVersion` (rendered verbatim — goreleaser stamps the tag with its `v` prefix, so a release build reads `jutsu v<release-tag>` while a dev build reads `jutsu dev`), and the published documentation URL `https://aliq80.github.io/jutsu/`. The modal SHALL NOT include any other UI affordances: no icon, no scrollable list, no checkbox, no selection cursor, and no in-modal help footer (the close binding is documented in the global help bar).

#### Scenario: Release build shows the stamped version

- **WHEN** a release build (built with `-ldflags -X main.jutsuVersion=<tag>`) opens the about modal
- **THEN** the modal shows `jutsu <release-tag>` (e.g. `jutsu v1.2.3`) and `https://aliq80.github.io/jutsu/`

#### Scenario: Dev build without ldflag stamp, inside a jj repo with tags, shows the latest tag

- **WHEN** a development build (run via `go run .` or `go build` without the ldflag) starts inside a jj repository that has at least one tag, and the user opens the about modal
- **THEN** the runtime version-fallback has replaced the "dev" default with the latest tag rendered verbatim (e.g. `jutsu 0.5.0`) and the modal shows that value and `https://aliq80.github.io/jutsu/`

#### Scenario: Dev build without ldflag stamp, no jj repo or no tags, shows "dev"

- **WHEN** a development build starts and either jj is not on PATH or the current working directory is not a jj repository or the repository has no tags, and the user opens the about modal
- **THEN** `jutsuVersion` remains `"dev"` and the modal shows `jutsu dev` and `https://aliq80.github.io/jutsu/`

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
