## Context

See `proposal.md` for motivation and scope. `model.go` mixes inline field annotations, short implementation comments, and long rationale comments. `view.go` similarly mixes layout annotations, rendering narration, and important explanations of ANSI composition, viewport sizing, sticky rows, and modal dimensions. `mux_exec.go` is comment-dense because it documents multiplexer lifecycle, shell startup, real-TTY ownership, sentinel completion, transcript scraping, cleanup ordering, and fallback behavior. `pty_exec.go` documents pty ownership, alternate-screen capture, bounded output, raw-mode setup, input-forwarding cancellation, and terminal restoration. `pty_exec_windows.go` documents the platform-specific fallback, the lack of real Windows pty support, `plainHandoff` screen clearing, and the no-op TTY detachment. `live_mux_test.go` documents why the opt-in integration test exists, which multiplexer behavior it exercises, and the environment/setup constraints it protects. `styles.go` contains palette and focus-state comments that explain visual semantics, plus one unreferenced command-text style definition. `herdr_exec.go` and `tmux_exec.go` document backend-specific CLI semantics, pane lifecycle, prompt readiness, transcript handling, and focus/disposal ordering. `commands_exec.go` documents external `jj` contracts, TTY detachment, SSH failure classification, and security-sensitive host-key behavior. The reviews identified a small number of redundant or overly historical blocks while retaining useful maintenance context in all ten files.

## Goals / Non-Goals

**Goals:**

- Keep comments that explain behavior, rendering constraints, terminal-handoff failure modes, pty lifecycle/cancellation constraints, platform divergence, live integration-test hazards, visual semantics, backend CLI behavior, security decisions, or external-command contracts a reader cannot reliably infer from the surrounding code.
- Remove or shorten comments that duplicate identifiers, conditions, return values, or obvious control flow.
- Consolidate repeated explanations without moving comments away from the code they clarify.
- Keep the resulting patch easy to audit as documentation-only.

**Non-Goals:**

- No refactoring of Go logic, renaming, formatting changes, or behavior changes.
- No changes to package-level documentation, generated command descriptions, or comments outside `model.go`, `view.go`, `mux_exec.go`, `pty_exec.go`, `pty_exec_windows.go`, `live_mux_test.go`, `styles.go`, `herdr_exec.go`, `tmux_exec.go`, and `commands_exec.go`.
- No attempt to reduce the comment percentage to a predetermined target.

## Decisions

1. **Use a rationale-first standard across all ten files.** Retain comments for invariants, aliasing/lifetime constraints, ordering requirements, magic-number derivations, terminal handoffs, user interaction contracts, ANSI composition, clipping, viewport/layout measurements, shell startup, sentinel coordination, transcript scraping, cleanup ordering, pty ownership, raw-mode setup, alternate-screen capture, cancellation, platform-specific fallbacks, live-test side effects, visual semantics, backend CLI semantics, security decisions, and external-command contracts. Remove comments that merely translate syntax into English or repeat project-level documentation without adding local context.
   - Alternative considered: delete all comments and rely on code structure. Rejected because the files contain subtle snapshot, viewport, TTY, ANSI, shell, multiplexer, pty, cancellation, Windows, live-integration, styling, backend, security, and navigation constraints that are not self-evident.

2. **Prefer local consolidation over new abstractions.** For repeated explanations such as the `-6` command/help-bar height, pinned global-flag indexing, backdrop reflow, content-height padding, shell environment forwarding, the `plain` handoff mode, trailing-output recovery, and bounded capture, retain the explanation at the most central helper or first relevant use and shorten or remove duplicates.
   - Alternative considered: introduce constants/helpers solely to eliminate comments. Rejected because this change is documentation-only and should not alter production code.

3. **Preserve useful detail in high-risk areas.** Do not simplify comments describing shallow-copy hazards, textinput buffer ownership, focus/layout ordering, interactive command detection, remote prompt recovery, ANSI-aware overlay/clipping, sticky-row mapping, viewport sizing, real-TTY ownership, shell startup, sentinel matching, transcript trimming, cleanup ordering, fallback semantics, bounded capture, alternate-screen markers, raw-mode setup, cancelreader shutdown, Windows pty limitations, or `plainHandoff` screen clearing unless the same rationale remains explicit.
   - Alternative considered: apply a uniform one-line limit. Rejected because important rationale sometimes needs more than one line to prevent future regressions.

4. **Use a descriptive integration-test filename without changing test classification.** Rename `live_mux_test.go` to `unit_z_mux_integration_test.go` for file-browser grouping; retain “integration” in the name so the opt-in test is not mistaken for a unit test, and make no behavioral changes to the test.

5. **Remove only demonstrably dead style code.** Delete `commandTextLongStyle` because it has no references anywhere in the Go sources; do not replace it or alter the live command-bar styling.
   - Alternative considered: wire the style into the command bar. Rejected for this cleanup because that would change visual behavior and requires a separate design decision.

6. **Validate the diff as documentation/dead-code cleanup.** Review the final diff for changes outside comment text, the planned test-file rename, and removal of the unreferenced style definition; run the existing Go tests plus formatting checks.
   - Alternative considered: rely only on visual review. Rejected because even a comment-only edit can accidentally alter string literals or syntax.

7. **Keep backend comments local to backend-specific behavior.** Retain herdr/tmux comments that explain their distinct CLI contracts, wait/prompt/transcript/focus semantics, and shorten only the shared or stale explanations. Preserve `commands_exec.go` safety and external-command rationale, especially SSH host-key handling and TTY detachment.
   - Alternative considered: consolidate all backend comments into `mux_exec.go`. Rejected because the failure modes and command semantics differ by backend and are easiest to maintain at their call sites.

## Risks / Trade-offs

- [Removing a comment that captures a non-obvious state, rendering, terminal-handoff, pty-lifecycle, platform, live-test, or visual-semantic constraint] → Use the reviewed keep lists and inspect surrounding callers before deleting; preserve rationale over narration.
- [Duplicate explanations remain] → Search for the known repeated topics after editing and keep one authoritative local explanation.
- [Comment/dead-code edits accidentally change behavior] → Confirm the production diff contains only comment/whitespace changes in the seven existing scoped files and three backend files, plus the planned rename and removal of the unreferenced style; then run `go test ./...`.
