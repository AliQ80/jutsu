## 1. Review and classify comments

- [x] 1.1 Re-read the current `model.go` and compare each comment against the reviewed keep, shorten, and remove categories before editing.
- [x] 1.2 Confirm the cleanup remains limited to comments in `model.go`; do not alter Go statements, literals, identifiers, formatting, or generated data.

## 2. Clean up redundant comments

- [x] 2.1 Remove comments that only restate obvious fields, predicates, branches, return values, or local assignments, including the identified ranges around `InputItem`, navigation guards, flag helpers, and documentation wrappers.
- [x] 2.2 Shorten verbose comments while preserving the rationale for cloning, input focus, viewport sizing, and other non-obvious contracts.
- [x] 2.3 Consolidate repeated explanations for the `-6` layout height, pinned global flags, shared input bar behavior, and alternate spelling documentation model.
- [x] 2.4 Re-scan `model.go` for comments that became inaccurate or duplicated after the cleanup and retain an authoritative explanation for each non-obvious invariant.

## 3. Verify the documentation-only change

- [x] 3.1 Inspect the diff and confirm every production-file change is comment-only (aside from unavoidable whitespace), with no behavior or API changes.
- [x] 3.2 Run `gofmt -d model.go` and confirm it reports no formatting changes.
- [x] 3.3 Run `go test ./...` and confirm the existing test suite passes.

## 4. Clean up redundant view comments

- [x] 4.1 Re-read the current `view.go` and compare each comment against the reviewed keep, shorten, and remove categories before editing.
- [x] 4.2 Remove comments that merely restate bounds checks, branches, padding loops, or function names, including the identified ranges around lines 258, 268, 278, 462, 471, 494, 557, 678, and 854.
- [x] 4.3 Shorten verbose comments while preserving rationale for backdrop reflow, viewport dimensions, version display, ANSI clipping, sticky rows, and modal layout.
- [x] 4.4 Consolidate duplicate explanations for command/help-bar height, backdrop reflow, content-height padding, and pinned global rows without changing rendering behavior.
- [x] 4.5 Re-scan both `model.go` and `view.go` for inaccurate or duplicated comments and retain an authoritative explanation for each non-obvious invariant.

## 5. Verify the expanded documentation-only change

- [x] 5.1 Inspect the production diff and confirm changes are limited to comment text or unavoidable whitespace in `model.go` and `view.go`.
- [x] 5.2 Run `gofmt -d model.go view.go` and confirm it reports no formatting changes.
- [x] 5.3 Run `go test ./...` and confirm the existing test suite passes.

## 6. Clean up redundant multiplexer comments

- [x] 6.1 Re-read the current `mux_exec.go` and compare each comment against the reviewed keep, shorten, and remove categories before editing.
- [x] 6.2 Shorten the shell startup and environment-forwarding explanation around lines 41–50 while retaining why the terminal must open empty and why user shell configuration is authoritative.
- [x] 6.3 Shorten the duplicate `plain` handoff explanation around lines 103–107 while preserving the distinction between the multiplexer path and the pty fallback.
- [x] 6.4 Re-scan `mux_exec.go` and retain comments covering sentinel matching, real-TTY ownership, transcript scraping, cleanup ordering, subshell behavior, and fallback semantics.

## 7. Verify the terminal-handoff documentation cleanup

- [x] 7.1 Inspect the production diff and confirm changes are limited to comment text or unavoidable whitespace in `model.go`, `view.go`, and `mux_exec.go`.
- [x] 7.2 Run `gofmt -d model.go view.go mux_exec.go` and confirm it reports no formatting changes.
- [x] 7.3 Run `go test ./...` and confirm the existing test suite passes.

## 8. Clean up redundant pty comments

- [x] 8.1 Re-read the current `pty_exec.go` and compare each comment against the reviewed keep, shorten, and remove categories before editing.
- [x] 8.2 Shorten repeated trailing-output and `plainHandoff` explanations around lines 28–32, 85–88, 182–184, and 189–193.
- [x] 8.3 Remove comments that only restate field names, `cancelreader.Cancel`, wrapper methods, or the `boundedWriter` implementation around lines 74, 164, 174–177, and 216.
- [x] 8.4 Re-scan `pty_exec.go` and retain comments covering pty ownership, raw-mode setup, bounded capture, alternate-screen markers, input-forwarding cancellation, terminal restoration, and Windows/build constraints.

## 9. Verify the pty documentation cleanup

- [x] 9.1 Inspect the production diff and confirm changes are limited to comment text or unavoidable whitespace in `model.go`, `view.go`, `mux_exec.go`, and `pty_exec.go`.
- [x] 9.2 Run `gofmt -d model.go view.go mux_exec.go pty_exec.go` and confirm it reports no formatting changes.
- [x] 9.3 Run `go test ./...` and confirm the existing test suite passes.

## 10. Clean up redundant Windows pty comments

- [x] 10.1 Re-read the current `pty_exec_windows.go` and compare each comment against the reviewed keep, shorten, and remove categories before editing.
- [x] 10.2 Shorten the `executeInteractive` comment around lines 11–15 while retaining the lack of Windows pty support, the fallback cross-reference, and the `plainHandoff`/`cls &&` behavior.
- [x] 10.3 Shorten the `detachFromTTY` comment around lines 27–28 to one line while retaining the Windows `CreateProcess`/`setsid` rationale.
- [x] 10.4 Re-scan the Windows file and confirm its comments complement rather than duplicate the Unix pty implementation's rationale.

## 11. Verify the platform-specific documentation cleanup

- [x] 11.1 Inspect the production diff and confirm changes are limited to comment text or unavoidable whitespace in all five scoped files.
- [x] 11.2 Run `gofmt -d model.go view.go mux_exec.go pty_exec.go pty_exec_windows.go` and confirm it reports no formatting changes.
- [x] 11.3 Run `go test ./...` and confirm the existing test suite passes.

## 12. Clean up and organize the live mux integration test

- [x] 12.1 Re-read the current `live_mux_test.go` and compare each comment against the reviewed keep, shorten, and remove categories before editing.
- [x] 12.2 Shorten the failure-path comment around lines 50–51 by removing assertion narration while retaining the wrapper/subshell hang rationale.
- [x] 12.3 Re-scan the live test and retain comments explaining its opt-in side effects, multiplexer-owned behavior, `$EDITOR` environment constraint, and integration-test purpose.
- [x] 12.4 Rename `live_mux_test.go` to `unit_z_mux_integration_test.go` without changing its package, test function, build behavior, or runtime behavior.

## 13. Verify the live integration-test documentation cleanup

- [x] 13.1 Inspect the production diff and confirm changes are limited to comment text or unavoidable whitespace in all six scoped files, plus the planned test-file rename.
- [x] 13.2 Run `gofmt -d model.go view.go mux_exec.go pty_exec.go pty_exec_windows.go unit_z_mux_integration_test.go` and confirm it reports no formatting changes.
- [x] 13.3 Run `go test ./...` and confirm the existing test suite still passes, with the live mux test remaining opt-in.

## 14. Clean up styles comments and dead code

- [x] 14.1 Re-read the current `styles.go` and compare each comment against the reviewed keep, shorten, and remove categories before editing.
- [x] 14.2 Remove redundant style comments around `fingerprintStyle` and `hostAccentStyle` (the reviewed lines 231 and 235).
- [x] 14.3 Shorten the repeated focused-style comment around line 172 while preserving the visual-state meaning.
- [x] 14.4 Remove the unreferenced `commandTextLongStyle` definition and confirm no Go source references it.
- [x] 14.5 Re-scan `styles.go` and retain comments explaining palette identity, visual state semantics, modal/help-bar background contracts, and `jj --help` style parity.

## 15. Verify the styles cleanup

- [x] 15.1 Inspect the production diff and confirm changes are limited to comment text, unavoidable whitespace, the planned test-file rename, and removal of the unused style definition.
- [x] 15.2 Run `gofmt -d model.go view.go mux_exec.go pty_exec.go pty_exec_windows.go unit_z_mux_integration_test.go styles.go` and confirm it reports no formatting changes.
- [x] 15.3 Run `go test ./...` and confirm the existing test suite passes.

## 16. Clean up herdr backend comments

- [x] 16.1 Re-read the current `herdr_exec.go` and compare each comment against the reviewed keep, shorten, and remove categories before editing.
- [x] 16.2 Remove the duplicate empty-terminal/environment header explanation around lines 14–17, keeping the shared explanation in `mux_exec.go`.
- [x] 16.3 Shorten the stale timeout comment around lines 24–26 to retain only the legitimate multi-hour editor-session rationale.
- [x] 16.4 Re-scan `herdr_exec.go` and retain comments explaining herdr CLI contracts, pane/tab geometry, prompt-vs-editor behavior, explicit focus restoration, JSON error semantics, and known timeout limitations.

## 17. Clean up tmux backend comments

- [x] 17.1 Re-read the current `tmux_exec.go` and compare each comment against the reviewed keep, shorten, and remove categories before editing.
- [x] 17.2 Shorten the duplicate empty-terminal explanation around lines 77–79 while retaining the unique `-d`/focus behavior.
- [x] 17.3 Re-scan `tmux_exec.go` and retain comments explaining wait-for latches, prompt readiness, transcript capture, focus/disposal ordering, and failure behavior.

## 18. Clean up command-execution comments

- [x] 18.1 Re-read the current `commands_exec.go` and compare each comment against the reviewed keep, shorten, and remove categories before editing.
- [x] 18.2 Remove the decorative host-key section banner around line 168.
- [x] 18.3 Shorten the redundant comments around lines 196–197, 211–212, 235–236, 259–263, and 300–301 while preserving non-obvious fallback, parsing, SSH, and retry rationale.
- [x] 18.4 Re-scan `commands_exec.go` and retain security-sensitive host-key comments, TTY-detachment rationale, external `jj` output contracts, and remote failure classification semantics.

## 19. Verify backend comment cleanup

- [x] 19.1 Inspect the production diff and confirm changes are limited to comment text or unavoidable whitespace in all ten scoped files, plus the planned test-file rename and dead-style removal.
- [x] 19.2 Run `gofmt -d model.go view.go mux_exec.go pty_exec.go pty_exec_windows.go unit_z_mux_integration_test.go styles.go herdr_exec.go tmux_exec.go commands_exec.go` and confirm it reports no formatting changes.
- [x] 19.3 Run `go test ./...` and confirm the existing test suite passes.
