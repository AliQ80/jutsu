## Why

The single-row help bar is crowded, making the most useful shortcuts harder to scan. Navigation and pane-switching hints describe intuitive, universal controls while consuming persistent space.

## What Changes

- Remove the `↑↓ navigate` and `←→ pane` hints from the composer help bar.
- Retain context-specific and less discoverable shortcut hints, including docs, output, global flags, finalize, about, quit, recall, toggle, and inputs where applicable.
- Keep the working-directory and jj-version status badges in the help bar; do not add a top status bar.

## Capabilities

### New Capabilities
- `help-bar-shortcuts`: Display concise, context-aware shortcut guidance that omits redundant navigation hints.

### Modified Capabilities

- None.

## Impact

- Affects `renderHelpBar` in `view.go` and the help bar's rendered content.
- No CLI, persistence, dependency, or keybinding behavior changes.
