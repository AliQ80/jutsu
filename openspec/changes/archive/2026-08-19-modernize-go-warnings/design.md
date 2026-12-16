## Context

The affected code is a Go 1.25 Bubble Tea application. The modernization diagnostics span command parsing, model helpers and rendering, PTY goroutine setup, and Lipgloss style handling. The current behavior is already correct; the work should remain a mechanical cleanup rather than introduce a new abstraction or dependency.

## Goals / Non-Goals

**Goals:**

- Apply standard-library and dependency-recommended equivalents where they preserve behavior.
- Remove confirmed dead private methods and the redundant `max` helper.
- Preserve exact command strings, rendered output, terminal handoffs, and cross-platform build behavior.
- Keep the change reviewable by grouping edits by file and validating after each logical group.

**Non-Goals:**

- No user-facing feature or interaction changes.
- No changes to command catalogs, PTY semantics, layout calculations, or warning policy beyond the reported diagnostics.
- No new dependencies, broad refactors, or speculative uses for currently unused methods.

## Decisions

### Prefer direct standard-library replacements

Use `strings.Cut`, `strings.SplitSeq`, `slices.Contains`, integer ranges, and built-in `max` where the existing operation has the same boundary and empty-input semantics. This includes manual lower-bound conditionals that clamp layout dimensions, pane heights, gaps, row counts, or scroll offsets; each existing floor must remain unchanged. The module targets Go 1.25, so compatibility does not require preserving older language/library versions.

Alternatives considered: leave the diagnostics in place, or add compatibility helpers. Leaving them increases maintenance noise; compatibility helpers would duplicate APIs already guaranteed by the module's Go version.

### Remove unused private methods instead of creating callers

Delete `currentDescription` and `currentName` after confirming they have no references. They are unexported and do not contribute to runtime behavior. Adding callers solely to silence the analyzer would add unnecessary behavior and coupling.

### Preserve output while simplifying string construction

For `strings.Builder.WriteString` diagnostics, split concatenated arguments into separate writes or use the builder directly. For the usage string assembled in a loop, use a builder or equivalent append strategy while preserving spacing, brackets, variadic markers, and ordering exactly.

Alternatives considered: leave performance hints unresolved because the strings are usually small. The cleanup is low-risk, but it should be validated with existing output-focused tests and a build rather than treated as a functional redesign.

### Use `WaitGroup.Go` only as a mechanical wrapper change

Replace the two `Add`/`go`/`Done` patterns with `WaitGroup.Go` without changing the functions' readers, writers, cancellation, or wait ordering. Keep the existing synchronization structure intact.

Alternatives considered: retain the explicit form because it is familiar. Go 1.25 provides the clearer equivalent, and the change is isolated to goroutine registration.

### Replace Lipgloss `Copy` with value assignment

Assign the existing `lipgloss.Style` values directly before applying returned styles such as `BorderForeground`, `Width`, and `Height`. Lipgloss style methods return new values, so direct assignment preserves the local-copy behavior while removing deprecated API use.

## Risks / Trade-offs

- **[String output changes]** → Keep all separators and ordering unchanged; compare existing tests and run the full test suite.
- **[Incorrect dead-code removal]** → Confirm references with structural search before deleting the private methods; do not remove exported APIs.
- **[Concurrency regression]** → Limit `WaitGroup.Go` changes to the two existing goroutines and run PTY-related tests/build checks, including the platform-specific compilation path where available.
- **[Analyzer suggestions vary by toolchain]** → Validate with the repository's Go 1.25 toolchain rather than relying only on the editor diagnostics.

## Migration Plan

No data or runtime migration is required. Apply the cleanup, run formatting, tests, vet, and build checks, then revert the change as a single patch if any behavior or validation regresses.
