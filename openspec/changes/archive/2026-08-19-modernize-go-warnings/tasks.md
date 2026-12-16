## 1. Modernize command parsing

- [x] 1.1 Replace the eligible `strings.SplitN` and `strings.Index` parsing in `commands_exec.go` with `strings.Cut`, preserving first-line, tag, and SSH host parsing behavior.
- [x] 1.2 Replace the `strings.Split` loop in `commands_exec.go` with `strings.SplitSeq` where the iteration semantics are equivalent.

## 2. Clean up model helpers and string construction

- [x] 2.1 Confirm there are no references to `currentDescription` or `currentName`, then remove both unused private methods.
- [x] 2.2 Remove the user-defined `max` helper and use Go's built-in `max` at its call sites.
- [x] 2.3 Replace the eligible membership-search loop with `slices.Contains`, preserving selection and required-flag behavior.
- [x] 2.4 Refactor the usage string assembly loop to avoid repeated `string += string` while preserving spacing, brackets, variadic markers, and ordering.
- [x] 2.5 Split concatenated arguments passed to `strings.Builder.WriteString` in the model rendering/documentation paths, preserving exact rendered text.
- [x] 2.6 Replace the eight remaining eligible lower-bound conditionals with built-in `max` calls: the docs-enlarged height, pane content height, and help-bar gap in `view.go`; and the bottom, composer budget, docs-enlarged height, and sticky-row height clamps in `model.go`, preserving every existing floor.
- [x] 2.7 Replace the remaining output-scroll offset lower-bound conditional in `model.go` with a built-in `max` call, preserving the zero floor for `pgup` navigation.

## 3. Modernize PTY synchronization

- [x] 3.1 Convert the two existing `WaitGroup` goroutine registrations in `pty_exec.go` to `WaitGroup.Go` without changing cancellation, stream ownership, or wait ordering.

## 4. Modernize view rendering

- [x] 4.1 Replace the eligible `strings.Split` iteration in `view.go` with `strings.SplitSeq` without changing ANSI foreground-state handling.
- [x] 4.2 Replace Lipgloss style `.Copy()` calls with direct value assignment before applying returned style transformations.
- [x] 4.3 Convert the eligible indexed loop in `view.go` to `range` over an integer while preserving its bounds and layout behavior.

## 5. Validate the cleanup

- [x] 5.1 Run `gofmt` on the modified Go files and inspect the diff for unintended output or layout changes.
- [x] 5.2 Run `go test ./...`, `go vet ./...`, and `go build -o jutsu .`.
- [x] 5.3 Re-run the Go modernization diagnostics and confirm the reported warnings, including the output-scroll `max` suggestion, are resolved or documented as intentionally retained.
