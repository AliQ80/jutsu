## Why

Input values entered in Jutsu's Inputs Pane are currently interpolated into a shell command string. Values containing spaces or shell syntax can therefore be split, expanded, or executed instead of being passed literally to `jj`. This affects ordinary commands and the interactive terminal handoff paths, so command execution needs a structured argument representation while retaining the existing readable command display.

## What Changes

- Represent each composed `jj` invocation with both a display command and literal executable arguments.
- Execute normal non-interactive commands with direct process arguments instead of `sh -c`.
- Execute interactive pty commands with direct process arguments while preserving TTY handoff and captured output behavior.
- Generate tmux/herdr wrapper scripts from structured arguments using shell-safe quoting at the unavoidable shell boundary.
- Preserve `--color=always`, remote Git retry and authentication handling, command recall, readable command-bar/output text, and existing commit-message behavior.
- Add focused tests proving spaces, dollar signs, quotes, semicolons, and backslashes remain part of one argument.

## Capabilities

### New Capabilities

- `literal-command-arguments`: Execute composed Jujutsu commands with input values preserved as literal arguments across normal, pty, and multiplexer handoff paths.

### Modified Capabilities

<!-- No existing OpenSpec capabilities are present in this repository. -->

## Impact

- Affects command construction and snapshots in `model.go`.
- Affects normal execution in `commands_exec.go`.
- Affects interactive process construction in `pty_exec.go` and its Windows fallback.
- Affects wrapper-script generation shared by `mux_exec.go`, `herdr_exec.go`, and `tmux_exec.go`.
- Requires execution-focused unit tests; no new dependencies are expected.
