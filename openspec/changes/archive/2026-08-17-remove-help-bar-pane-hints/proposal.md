## Why

The help bar currently shows navigation hints that are not useful in the docs and input panes, adding visual noise to already constrained terminal space. Removing those pane-specific hints makes the help bar more focused without changing the available keyboard interactions.

## What Changes

- Remove the scroll hint from the help bar when the docs pane is focused.
- Remove the scroll and pan hints from the help bar when the output pane is focused.
- Remove the navigate hint from the help bar when the input pane is focused.
- Keep the underlying scrolling, panning, and input navigation behavior unchanged.
- Preserve all unrelated help-bar hints and styling.

## Capabilities

### New Capabilities

- `help-bar-pane-hints`: Defines the pane-specific help-bar hints shown for the docs and input panes.

### Modified Capabilities

<!-- No existing capability specs are present in this repository. -->

## Impact

- Affected UI rendering for the help bar, likely in `view.go`.
- Existing help-bar unit coverage should be updated or extended to assert the pane-specific hint visibility.
- No command behavior, input handling, public API, or dependencies change.
