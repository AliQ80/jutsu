## ADDED Requirements

### Requirement: The about modal groups its details into labelled rows

The about modal SHALL show the rows `folder`, `jutsu`, `jj` and `docs` in that order, each with a blue label and with values starting in the same column. An empty line SHALL separate the title from the folder, the folder from the versions, and the versions from the docs link. When both versions are shown, their statuses SHALL start in the same column. When the terminal is too short for the full layout, the modal SHALL leave out empty lines before it hides any row or control.

#### Scenario: Normal terminal

- **WHEN** the user opens the about modal in an 80×24 terminal
- **THEN** the title, the folder row, the two version rows and the docs row appear as four groups separated by empty lines

#### Scenario: Versions of different lengths

- **WHEN** Jutsu is `v0.9.0`, jj is `v0.47.1`, and both are fine
- **THEN** the two `✓` marks are in the same column

#### Scenario: Short terminal

- **WHEN** the full layout is taller than the terminal
- **THEN** the empty lines between the groups are left out and the update controls stay visible

## MODIFIED Requirements

### Requirement: The about modal displays the Jutsu title, version, and GitHub link

While the about modal is open, the system SHALL display the centered title "Jutsu", the running Jutsu version, and the published documentation URL `https://aliq80.github.io/jutsu/`. A version number SHALL start with exactly one `v`, whether or not the build stamp or tag includes it; a version that is not a number, such as `dev`, SHALL be shown unchanged. When a newer Jutsu release has been detected during the current session, the modal SHALL also display that release version and its published release URL. When a newer release is available, the modal SHALL additionally provide the keyboard-accessible Update and restart action and display update progress, cancellation availability, and actionable errors. Update controls SHALL fit the available terminal size without wrapping outside the modal. The modal SHALL NOT introduce icons other than its status marks, or unrelated lists, checkboxes, or controls; update key hints are permitted within the modal.

#### Scenario: Release build shows the stamped version

- **WHEN** a release build (built with `-ldflags -X main.jutsuVersion=<tag>`) opens the about modal
- **THEN** the modal shows the Jutsu version as `v1.2.3` for both the stamps `1.2.3` and `v1.2.3`, and `https://aliq80.github.io/jutsu/`

#### Scenario: Dev build without ldflag stamp, inside a jj repo with tags, shows the latest tag

- **WHEN** a development build (run via `go run .` or `go build` without the ldflag) starts inside a jj repository that has at least one tag, and the user opens the about modal
- **THEN** the runtime version-fallback has replaced the "dev" default with the latest tag (e.g. `v0.5.0` for the tag `0.5.0`) and the modal shows that value and `https://aliq80.github.io/jutsu/`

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

### Requirement: The about modal shows the working folder

The about modal SHALL show the full path of the folder Jutsu runs in, with `~` in place of the user's home folder. The path SHALL be complete whenever it fits inside the modal at the current terminal width. A path that does not fit SHALL lose its beginning, marked with `…`, and keep its end.

#### Scenario: Folder inside the home folder

- **WHEN** Jutsu runs in `/home/sam/work/app`, the home folder is `/home/sam`, and the user opens the about modal
- **THEN** the modal shows `~/work/app`

#### Scenario: Home folder itself

- **WHEN** Jutsu runs in the home folder and the user opens the about modal
- **THEN** the modal shows `~`

#### Scenario: Folder outside the home folder

- **WHEN** Jutsu runs in `/srv/work/app` or in `/home/samuel/app`, and the home folder is `/home/sam`
- **THEN** the modal shows that path unchanged

#### Scenario: Name is shortened in the help bar

- **WHEN** the help bar shortens or hides the folder name and the user opens the about modal in an 80-column terminal
- **THEN** the modal shows the complete path when its displayed form takes up to 62 columns

#### Scenario: Path is too long

- **WHEN** the displayed path is wider than the space in the modal
- **THEN** whole folders are removed from its beginning, as in `…/client/app/backend`, and the last folder stays visible

#### Scenario: Last folder alone is too long

- **WHEN** the name of the last folder does not fit by itself
- **THEN** the modal shows `…` and the end of that name on one line

### Requirement: The about modal shows the Jutsu update status

The about modal SHALL state the result of the startup release check beside the running Jutsu version: a green `✓` when it is current, and words in every other case. A check that failed or did not apply SHALL NOT be shown with `✓`.

#### Scenario: Running release is current

- **WHEN** the release check succeeds and finds no newer release for a release build
- **THEN** the modal shows a green `✓` beside the Jutsu version and no status words

#### Scenario: Newer release exists

- **WHEN** the release check finds a newer release
- **THEN** the modal says in orange that an update is available and keeps the existing update details and action

#### Scenario: Check failed

- **WHEN** the release check fails, such as when offline
- **THEN** the modal says that it could not check for updates

#### Scenario: Check still running

- **WHEN** the release check has not finished
- **THEN** the modal says that it is checking

#### Scenario: Build from source

- **WHEN** the running build has no release version to compare
- **THEN** the modal says that it is a source build and shows no `✓`

### Requirement: The about modal explains the jj status

The about modal SHALL show the installed jj version and whether it works with Jutsu: a green `✓` when it does, and words in every other case. When it does not match, the modal SHALL show a red `▲`, name the supported version and say whether the installed one is older or newer.

#### Scenario: jj matches

- **WHEN** the installed version is 0.47.0 or 0.47.1
- **THEN** the modal shows that version with a green `✓` and no status words

#### Scenario: jj is newer

- **WHEN** the installed version is 0.48.0
- **THEN** the modal shows `0.48.0` and says in red, after `▲`, that it is newer than the supported 0.47.1

#### Scenario: jj is older

- **WHEN** the installed version is 0.46.0
- **THEN** the modal shows `0.46.0` and says in red, after `▲`, that it is older than the supported 0.47.1

#### Scenario: jj version is unknown

- **WHEN** the installed version is unknown
- **THEN** the modal says that the jj version was not found and names the supported version, without `✓` or `▲`
