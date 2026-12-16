## Why

Lowercase `o` and `d` currently leave enlarged output and docs views entirely, even though they naturally represent the normal-pane destinations. Users need a way to return from an enlarged view to its normal pane without losing the current pane context; uppercase `O` and `D` should remain the explicit exits back to composer panes.

## What Changes

- Make lowercase `o` from enlarged output return to the normal output pane.
- Make lowercase `d` from enlarged docs return to the normal docs pane.
- Preserve uppercase `O` and `D` as exits from enlarged panes to the composer panes.
- Keep existing navigation, scrolling, and pane enlargement behavior unchanged outside these cases.

## Capabilities

### New Capabilities

- `enlarged-pane-navigation`: Distinct keyboard transitions between enlarged panes, normal panes, and composer panes.

### Modified Capabilities

- None.

## Impact

- Affected area: Bubble Tea key routing and enlarged-pane focus state in `model.go`.
- Existing output/docs rendering and viewport layout are reused; no new dependencies or public APIs are required.
- Unit coverage should be added for the four enlarged-pane key transitions.
