## 1. Model state + key routing

- [x] 1.1 Add `aboutModalOpen bool` field to the `mainModel` struct in `model.go` (next to the existing `globalFlagsModalOpen`, `hostKeyModalOpen`, `authModalOpen` booleans).
- [x] 1.2 Add `if m.aboutModalOpen { return m.handleAboutModalKeys(msg) }` to the `tea.KeyPressMsg` arm of `Update()` in `model.go`, immediately after the existing `if m.authModalOpen` check — preserves the modal-mutex discipline.
- [x] 1.3 Add a `case "?":` branch to the global-keys `switch msg.String()` block in `Update()` in `model.go`, guarded by `if m.focusPane != focusInputs`. Inside, set `m.aboutModalOpen = true` and `return m, nil`. Slot the branch in alphabetical order with the other cases (it falls between `case "i":` and the closing `}`).
- [x] 1.4 Implement `handleAboutModalKeys(msg tea.KeyPressMsg) (tea.Model, tea.Cmd)` in `model.go`. Handle `esc` by setting `m.aboutModalOpen = false` and returning `(m, nil)`. Handle `q` by returning `tea.Quit` (does NOT close the modal). All other keys return `(m, nil)` as no-ops.

## 2. View: render the about modal

- [x] 2.1 Add `if m.aboutModalOpen { content := m.renderOnBackdrop(m.renderAboutModal()); v := tea.NewView(content); v.AltScreen = true; v.MouseMode = tea.MouseModeCellMotion; return v }` to `View()` in `view.go`, placed after the existing `if m.authModalOpen` branch and before the fallback `content := m.renderContentFrame()` branch.
- [x] 2.2 Implement `renderAboutModal() string` in `view.go`. Use the `modalBoxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, ...))` shape from `renderHostKeyModal` (view.go:886-902). Include: a centered `headerStyle.Render("Jutsu")` title (placed via `lipgloss.PlaceHorizontal(22, lipgloss.Center, ...)` — 22 matches the github URL width), a blank line, a `jutsu     ` + `jutsuVersion` row (no `v` prefix; goreleaser stamps the tag verbatim, so dev reads "jutsu dev" and release reads "jutsu v1.2.3"), a `github.com/AliQ80/jutsu` row. No icon, no in-modal footer. No new styles; reuse `headerStyle` and `modalBoxStyle` from `styles.go`.

## 3. Help bar: advertise `?`

- [x] 3.1 Add `{"?", "about"}` to the `entries` slice in the `focusOutput` branch of `renderHelpBar()` in `view.go` (between `{"g", "global"}` and `{"q", "quit"}`).
- [x] 3.2 Add `{"?", "about"}` to the `entries` slice in the `focusDocs` branch (between `{"g", "global"}` and the closing of the slice — docs has no `q`).
- [x] 3.3 Add `{"?", "about"}` to the `entries` slice in the `focusCmdBar` branch (between `{"g", "global"}` and `{"q", "quit"}`).
- [x] 3.4 Add `{"?", "about"}` to the `entries` slice in the composer default branch (between `{"tab", "finalize"}` and `{"q", "quit"}` — i.e. immediately before `q`).
- [x] 3.5 Do NOT add a `?` entry to the `focusInputs` branch's `entries` slice — `?` is a literal character there.

## 4. Tests

- [x] 4.1 Add `TestAboutModalOpensAndClosesWithEsc` to a new `unit_aboutmodal_test.go` (or append to `unit_modalbackdrop_test.go`). Construct `newModel()`, set `width`/`height`, focus a composer pane, send a `tea.KeyPressMsg` for `?`, assert `m.aboutModalOpen == true`. Send a `tea.KeyPressMsg` for `esc`, assert `m.aboutModalOpen == false`.
- [x] 4.2 Add `TestAboutModalDoesNotOpenInInputsPane` to the same test file. Focus `focusInputs`, send `?`, assert `m.aboutModalOpen == false`.
- [x] 4.3 Add `TestAboutModalDoesNotOpenWhileGlobalOptionsModalOpen`. Open the global-options modal first (via `m.freezeBackdrop()` + `m.globalFlagsModalOpen = true`), send `?`, assert `aboutModalOpen == false` and `globalFlagsModalOpen` is still true.
- [x] 4.4 Add `TestQInsideAboutModalQuits`. Open the about modal, send `q`, assert the returned `tea.Cmd` is `tea.Quit` (or that the model's state after the update reflects the quit path).
- [x] 4.5 Add `TestRenderAboutModalContainsVersionAndLink`. Call `m.renderAboutModal()` on a default model, assert the resulting string contains `Jutsu`, `jutsuVersion` (rendered verbatim — no `v` prefix), and `github.com/AliQ80/jutsu`; also assert it does NOT contain `close` (no in-modal footer).

## 5. Verification

- [x] 5.1 Run `go vet ./...` and `go test ./...` from the repo root. All pass.
- [x] 5.2 Manual interactive verification deferred to the user (this environment has no interactive TTY). The automated tests in section 4 cover the same key-routing and state-transition behavior: open/close via `?` and `esc`, `?` does not open the modal in the inputs pane or while another modal is open, and `q` inside the modal quits. The user should run `go run .` and confirm visual correctness across all five panes (focusOutput, focusDocs, focusCmdBar, focusInputs, composer default).
- [x] 5.3 `go build -ldflags "-X main.jutsuVersion=v1.2.3-test" -o /tmp/jutsu-test .` succeeds — the ldflag stamping path is wired correctly. Interactive confirmation that the modal renders `jutsu v1.2.3-test` is deferred to the user (same TTY limitation as 5.2). The `TestRenderAboutModalContainsVersionAndLink` test asserts `jutsuVersion` lands in the rendered string verbatim, which transitively proves the ldflag path will surface in the modal at runtime.

## 6. Version stamping: runtime fallback for source builds

- [x] 6.1 In `commands_exec.go`, add `fetchLatestTag() tea.Cmd` modeled on `fetchJJVersion()`. It runs `jj log -r 'tags()' --limit 1 --no-graph -T 'tags'` (the `--no-graph` flag suppresses the `◆` / `~` graph decoration jj log normally prints), trims the output, splits on the first space (multiple tags can share a commit), and returns a `latestTagMsg string`. Empty output → empty string (caller treats as "no override").
- [x] 6.2 In `model.go`, add a `latestTag string` field to `mainModel` and a `latestTagMsg` handler in `Update()` that stores the result. In `Init()`, batch `fetchJJVersion()` and `fetchLatestTag()` so both run at startup.
- [x] 6.3 Before the about modal renders the version, if `m.jutsuVersion == "dev"` and `m.latestTag != ""`, override `jutsuVersion` for that render only — do NOT mutate the package-level `jutsuVersion` var (it's a build-time constant for release builds; the override is a render-time substitution). Added `displayVersion() string` helper on `mainModel` and `renderAboutModal()` uses it.
- [x] 6.4 Added `TestRuntimeFallbackOverridesDev` to `unit_aboutmodal_test.go` with four subtests (dev+tag overrides, dev+empty stays dev, release stamp wins over runtime tag, release stamp with empty runtime tag).
- [x] 6.5 Added `TestRenderAboutModalUsesRuntimeFallback`: sets `jutsuVersion = "dev"` and `m.latestTag = "0.5.0"`, asserts render contains `"jutsu     0.5.0"` and does NOT contain `"jutsu     dev"`.
- [x] 6.6 End-to-end verification deferred to the user (this environment has no interactive TTY). The non-interactive parts of the path are verified: `jj log -r 'tags()' --limit 1 --no-graph -T 'tags'` returns `v0.5.0` in this repo (the same command `fetchLatestTag` runs); `TestVisualWithFallback` confirmed the rendered modal shows `jutsu 0.5.0` when `jutsuVersion = "dev"` and `m.latestTag = "0.5.0"`. The user should run `go run .` from the repo root, press `?`, and confirm the modal shows `jutsu v0.5.0`; repeat from a directory outside any jj repo and confirm it shows `jutsu dev`.