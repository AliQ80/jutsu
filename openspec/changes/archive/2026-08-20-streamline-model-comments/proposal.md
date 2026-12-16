## Why

`model.go`, `view.go`, `mux_exec.go`, `pty_exec.go`, `pty_exec_windows.go`, `live_mux_test.go`, `styles.go`, `herdr_exec.go`, `tmux_exec.go`, and `commands_exec.go` contain substantial comment coverage, including repeated explanations and comments that merely narrate nearby code. This cleanup will make the TUI's state, rendering, terminal-handoff, live integration-test, styling, and command-execution code easier to scan while preserving comments that explain non-obvious behavior, layout math, ownership, ordering, ANSI handling, shell/TTY constraints, pty lifecycle, cancellation, platform divergence, visual semantics, security, or compatibility constraints.

## What Changes

- Remove comments that only narrate obvious control flow, field names, or function bodies.
- Shorten verbose comments where the rationale is useful but the implementation description is redundant.
- Consolidate repeated explanations of layout constants, pinned global flags, shared input behavior, and rendering dimensions.
- Rename `live_mux_test.go` to `unit_z_mux_integration_test.go` so it remains grouped with the unit test files while clearly identifying its integration-test role.
- Remove the unused `commandTextLongStyle` definition from `styles.go`.
- Remove or shorten redundant comments in the herdr, tmux, and command-execution backends while preserving CLI, TTY, SSH, and failure-classification rationale.
- Preserve comments documenting aliasing hazards, deep-copy guarantees, TTY/modal handoffs, navigation edge cases, viewport sizing, ANSI clipping, sticky rows, shell startup, sentinel completion, transcript scraping, cleanup ordering, fallback behavior, pty ownership, bounded capture, alternate-screen markers, cancelreader shutdown, Windows pty limitations, and other non-obvious invariants.
- Do not change runtime behavior, public interfaces, dependencies, or generated command data.

## Capabilities

### New Capabilities

None. This is a documentation-only refactor.

### Modified Capabilities

None. No user-visible or system-level requirements change.

## Impact

- Affects comments in `model.go`, `view.go`, `mux_exec.go`, `pty_exec.go`, `pty_exec_windows.go`, `live_mux_test.go`, `styles.go`, `herdr_exec.go`, `tmux_exec.go`, and `commands_exec.go`, plus removal of the unused style definition; the live test file is also renamed to `unit_z_mux_integration_test.go`.
- No production behavior, tests, APIs, dependencies, or generated files should change; removing the unreferenced style has no runtime effect.
- Verification should confirm that the resulting diff is comment-only and that the existing Go test suite still passes.
