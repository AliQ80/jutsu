## MODIFIED Requirements

### Requirement: The about modal displays the Jutsu title, version, and GitHub link

While the about modal is open, the system SHALL display the centered title "Jutsu", the value of the build-stamped `jutsuVersion` (rendered verbatim — goreleaser stamps the tag with its `v` prefix, so a release build reads `jutsu v<release-tag>` while a dev build reads `jutsu dev`), and the published documentation URL `https://aliq80.github.io/jutsu/`. When a newer Jutsu release has been detected during the current session, the modal SHALL also display that release version and its published release URL. The modal SHALL NOT include any other UI affordances: no icon, no scrollable list, no checkbox, no selection cursor, and no in-modal help footer (the close binding is documented in the global help bar).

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
