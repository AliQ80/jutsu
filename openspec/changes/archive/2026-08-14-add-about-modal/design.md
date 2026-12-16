## Context

Jutsu is a Bubble Tea v2 TUI. The `mainModel` (model.go:21) already carries modal-state fields for three existing modals — `globalFlagsModalOpen`, `hostKeyModalOpen`, `authModalOpen` — each backed by a freeze/restore pattern (`freezeBackdrop()`, view.go:128 `renderOnBackdrop()`, view.go:246 `overlay()`) and rendered via a single branch in `View()` (view.go:30). The build-time-stamped `jutsuVersion` variable (main.go:13) is the value to display; it already exists and is set by the goreleaser ldflag stamp. The dispatch model in `Update()` (model.go:592-680) has a "global keys" tier that runs before per-pane handlers and is the home for the new `?` case. The `renderHelpBar()` method (view.go:683) already iterates per-pane entry lists and is the right place for the new help-bar hint.

The change is local to `model.go` and `view.go`, additive only, no new dependencies, no architectural shift.

## Goals / Non-Goals

**Goals:**

- Add a single-key popup (`?` to open, `esc` to close) that shows the running Jutsu version and a GitHub link.
- Reuse the existing modal infrastructure (`renderOnBackdrop`, `overlay`, `dimBackdrop`, `modalBoxStyle`, `modalFrameStyle`) so the visual treatment matches the other modals.
- Surface the `?` binding in the help bar so it is discoverable.
- Keep the modal-mutex discipline intact: `?` is blocked when another modal is open; opening the about modal blocks the other modal-open paths until it is closed.

**Non-Goals:**

- No interactive content inside the modal (no scrollable docs, no flags, no selection cursor, no copy button). The modal is read-only by design.
- No new dependency on the version (jj version, cwd, build hash, commit SHA) — only the existing `jutsuVersion` variable and the static GitHub link.
- No change to the `jutsuVersion` stamping pipeline (goreleaser ldflag) — it is sufficient.
- No change to the other three modals' code paths.

## Decisions

### D1: Use a single boolean field `aboutModalOpen` on `mainModel`, not a struct of modal state

The other modals each carry one boolean plus their own payload field (e.g. `hostKeyModalOpen` + `hostKeyPrompt hostKeyFetchedMsg`). The about modal carries no payload — the version and link are constants. One bool is the right shape.

Alternatives considered:
- A shared `activeModal` enum field. Rejected — the existing pattern of `*ModalOpen bool` per modal is the established style; consolidating would refactor working code for no gain.
- A generic `Modal` struct with an `Open bool`, `Payload any`, `Render func() string`. Rejected — speculative abstraction for one new case; the per-modal bool pattern is already proven in three places.

### D2: Do NOT call `freezeBackdrop()` when opening the about modal

`freezeBackdrop()` (model.go:97) snapshots a deep copy of the categories, global flags, text inputs, and output lines so the dim backdrop can't be silently rewritten by background mutations while a modal is open. The global-options modal needs it (toggling a flag mutates a shared flag's `Selected` field); the host-key and auth modals also need it (modal lives over a possibly in-flight command).

The about modal is read-only — there is no key sequence inside it that mutates state, so the snapshot's invariants are not at risk. Skipping `freezeBackdrop()` saves a deep copy of every category / command / subcommand / flag / text input on every open. The `renderOnBackdrop()` helper already handles `backdrop == nil` (view.go:128-141) by rendering the live `m` as the dim layer, which is correct for a read-only modal.

Alternatives considered:
- Always call `freezeBackdrop()` for consistency. Rejected — unnecessary cloning overhead and the consistency is misleading (the other modals need it because they mutate; the about does not).

### D3: `?` is gated only by `focusPane != focusInputs` — no enlarged-view guard

Other global keys (`g`, `o`, `O`, `d`, `D`, `i`) have compound guards like `m.focusPane != focusInputs && !m.outputEnlarged && !m.docsEnlarged`. The enlarged-view portion of those guards exists because in enlarged mode the inputs pane is not visible, so `i` (and others) would be ambiguous or unsafe. For `?`, that is irrelevant: `?` is a navigation/popup key, not an inputs key; it is harmless to receive while focus is in enlarged views.

The user explicitly confirmed this — only `focusInputs` actually accepts keystrokes as characters; every other pane either ignores unknown keys harmlessly or already has a binding for them.

Alternative considered:
- Match the existing compound guard exactly for visual symmetry with `g`/`o`/`d`. Rejected — adds a condition that does not protect anything; user explicitly preferred the simpler guard.

### D4: Help-bar hint goes in the per-pane `entries` list (not contextual)

`renderHelpBar()` already builds `entries` (the always-shown key list) and `contextual` (the conditional extras like `r` for recall and `spc` for toggle in flag editing). The `?` binding is always available in every pane where it works, so it belongs in `entries`. Placing it there means the per-pane entry lists for `focusOutput`, `focusDocs`, `focusCmdBar`, and the composer panes each gain one entry.

The `focusInputs` pane's entry list is unchanged — `?` does not advertise there because the spec says it is a literal character there.

### D5: `q` inside the about modal quits; only `esc` closes

This matches the rest of the app's `q` semantics (`q` always means quit, never close). It also matches the global-options modal which has the same dual-binding. Adding `q`-to-close would be a third semantic for `q` and was explicitly rejected by the user.

### D6: Reuse `modalBoxStyle` (same as the host-key modal), not `modalFrameStyle`

`modalFrameStyle` is the chrome around the two-column global-options modal; `modalBoxStyle` is the single-column wrapper used by the host-key and auth modals. The about modal is single-column static content; `modalBoxStyle` is the right fit and the layout work is already done.

### D7: Modal content is rendered as a `lipgloss.JoinVertical` of the existing `headerStyle` style

This is the same recipe the host-key modal uses (view.go:886-902) and gives the visual language the user already has in their eye. No new styles needed in `styles.go`.

### D8: Render the title as the plain word "Jutsu", centered, with no icon

The wordmark is just "Jutsu" — no emoji, no logo glyph. The visual treatment of an icon next to the title felt out of proportion in a single-column popup; a plain wordmark centered across the modal's inner width (22 columns, the width of the GitHub link line) reads cleanly without ornament. Centered via `lipgloss.PlaceHorizontal(22, lipgloss.Center, headerStyle.Render("Jutsu"))`.

### D9: Render the version verbatim — no unconditional `v` prefix

`jutsuVersion` is whatever `goreleaser` stamps via `-X main.jutsuVersion={{.Version}}` ({{.Version}} is the tag, which includes its `v` for tagged releases like `v1.2.3`). Prepending a hard-coded "v" produces `jutsu vv1.2.3` on release builds — a real bug. For dev builds the default value is `"dev"`, which read as `jutsu vdev` and meant nothing. Render the variable verbatim: `jutsu     ` + `jutsuVersion`. Dev reads "jutsu dev"; release reads "jutsu v1.2.3".

### D10: No in-modal footer — the close binding is documented in the global help bar

The original render included an "esc close" line at the bottom of the modal. The footer crowded a small popup and duplicated information already present in the global help bar's `esc` entry. Drop it; users discover `esc` from the help bar (which already shows it on every pane).

### D11: Help-bar `?` entry sits immediately before `q quit`

In panes that have a `q quit` entry, the new `? about` entry is placed immediately before it — that groups the two navigation verbs ("about the app", "quit the app") at the tail of the bar and visually balances the help bar's right edge. In panes without `q` (the docs pane), `?` sits at the end of the entry list.

### D12: Runtime fallback in main.go queries the latest jj tag when jutsuVersion is "dev"

At startup (alongside `fetchJJVersion()`), the model issues a second jj command to resolve the latest tag in the working directory. If `jutsuVersion == "dev"` (the default value when no ldflag stamp was set), the runtime fetch result overrides it before the about modal is rendered. If jj is unavailable, the directory is not a jj repo, or the repo has no tags, the fallback is a no-op and "dev" remains.

This helps the `go run .` / `go build` / `go install` source-build workflows specifically — those flows bypass the goreleaser `-ldflags` stamp and end up with `jutsuVersion = "dev"`. Note that `install.sh` (which downloads pre-built binaries) needs no change — goreleaser already stamps those binaries at release time.

Alternatives considered:
- Mutate the package-level `jutsuVersion` var at runtime. Rejected — `jutsuVersion` is a build-time constant set by `-ldflags`; runtime mutation would race the linker stamp and produce non-deterministic behavior. The override must be a render-time substitution, not a write to the var.
- Query `git describe --tags` instead of `jj`. Rejected — jutsu's hard dependency is jj, and jj is always on PATH for any user running the app; assuming git would add a second dependency for marginal benefit. Also, jj tags are the project's source of truth for releases.
- Modify `install.sh` to add a source-build path. Rejected — install.sh downloads pre-built binaries that goreleaser already stamps; adding a `go install` branch would be a feature add (and a small one) for an audience that is already served by the runtime fallback.

## Risks / Trade-offs

- **Help bar gets one entry longer in every pane.** Some panes' entry lists are already at the edge of fitting in narrow terminals. → Mitigation: the entry is a single character + short label (`? about`); if a width check shows it doesn't fit, the existing overflow behavior in `renderHelpBar` (gap = max(1, ...)) already tolerates it. If a specific pane shows visible breakage, drop the entry from the smallest-context pane first (most likely candidate: `focusCmdBar`, which has the shortest list).
- **`jutsuVersion` defaults to `"dev"`.** `go run .` users see `jutsu dev`; release builds see `jutsu v<release-tag>` (the tag includes its `v`). The value is rendered verbatim, so a release build never reads `jutsu vv…` (a double-`v` bug we explicitly avoided).
- **The about modal does not freeze the backdrop, so a flag toggle in the background would not be reflected in the dim layer.** → Mitigation: there is no key sequence in the about modal that can mutate state, so no flag toggle can happen while it is open. The non-frozen backdrop is correct.
- **The existing `?` case is unused in any focus mode**, so there is no keybinding collision. Verified by reading model.go:592-680.

## Migration Plan

None. The change is additive; no existing behavior changes; no flag flips, no schema migrations, no release notes required beyond the help-bar's new `? about` hint being discoverable in-app.

## Open Questions

None. The twelve design choices above are settled by the spec + user-confirmed decisions; no deferrable unknowns remain.