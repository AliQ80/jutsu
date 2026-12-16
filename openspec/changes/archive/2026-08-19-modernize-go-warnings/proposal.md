## Why

The Go modernization analyzers report a set of cleanup opportunities across the command execution, model, PTY, and view code. Addressing them will remove dead code and deprecated APIs while making existing intent clearer and avoiding avoidable allocations, without changing Jutsu's behavior.

## What Changes

- Modernize eligible string parsing and iteration patterns in `commands_exec.go` and `view.go`.
- Remove the unused `currentDescription` and `currentName` methods from `model.go`.
- Replace the custom `max` helper with Go's built-in `max`.
- Simplify membership checks, string building, and `WaitGroup` goroutine setup where the analyzer's equivalent is behavior-preserving.
- Replace deprecated Lipgloss style copying with direct style assignment.
- Preserve command output, terminal handoff behavior, rendering, and supported Go version.

## Capabilities

### New Capabilities

None. This is a pure code-quality and maintenance change; `skip_specs: true` is set for the change.

### Modified Capabilities

None. No user-facing requirements or runtime behavior are intended to change.

## Impact

- Affects `commands_exec.go`, `model.go`, `pty_exec.go`, and `view.go`.
- Uses APIs already available under the module's Go 1.25 requirement.
- Requires the existing unit test, formatting, vetting, and build checks; no new runtime dependency is expected.
