## Why

Jutsu users currently have no in-app way to confirm which build of the app they are running. The build-time-stamped `jutsuVersion` variable (`main.go:13`, populated via `-ldflags -X main.jutsuVersion=<tag>`) already exists for exactly this purpose but is only used in goreleaser packaging and is never surfaced to the running TUI. Anyone reporting a bug or verifying they have the expected release has to drop out to a shell.

## What Changes

- Add an **about modal** opened by pressing `?` from any pane except the inputs pane (where `?` is a literal character being typed).
- The modal displays the Jutsu title, the running app version (rendered verbatim — a release build reads `jutsu v<release-tag>` and a dev build reads `jutsu dev`), and the GitHub repository link (`github.com/AliQ80/jutsu`).
- The modal closes on `esc`. `q` inside the modal quits the application (matches every other pane's behavior; `q` is reserved for quit, never for modal close).
- The help bar gains an `? about` hint in every pane where `?` is functional (all panes except `focusInputs`), keeping the binding discoverable.
- No new dependencies; no API surface change; no breaking change.

## Capabilities

### New Capabilities

- `about-modal`: The keyboard-triggered popup that surfaces the running Jutsu app's build-stamped version and GitHub link on demand.

### Modified Capabilities

None. No existing spec covers app-info UI; the change is additive.

## Impact

- `model.go` — new field on `mainModel` (`aboutModalOpen bool`), new `handleAboutModalKeys` handler, `?` case in the existing global-key switch in `Update()`.
- `view.go` — new `renderAboutModal()` method, new branch in `View()` after the existing remote-prompt modals, new `? about` entry in each pane's help-bar entry list in `renderHelpBar()`.
- `unit_*_test.go` — small tests covering open/close via `?` and `esc`, and confirming `?` does not open the modal while `focusPane == focusInputs`.
- No change to the build pipeline beyond reusing the existing `jutsuVersion` stamp; no change to other modals (they keep working as today — including the modal mutex, where a pending remote-prompt modal waits behind an open about modal).
- No new Go modules; no package.json churn; no goreleaser change.