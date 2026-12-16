## Why

The output pane accepts horizontal pan commands without a maximum offset, so users can pan past all command output into empty space. Long output also provides no visual indication that horizontal content is available or where the current view sits.

## What Changes

- Bound output-pane horizontal panning to the width of the widest rendered output line.
- Show a horizontal scrollbar in the output pane only while output overflows its visible width.
- Preserve the current vertical scrollbar and allow both indicators to appear together.
- Use no trailing gutter: the maximum pan position places the final output column at the viewport's right edge.

## Capabilities

### New Capabilities
- `output-horizontal-panning`: bounded horizontal navigation and overflow feedback for command output.

### Modified Capabilities
- None.

## Impact

- Affects output state and keyboard handling in `model.go`.
- Affects output-pane layout and scrollbar rendering in `view.go`.
- Requires focused unit coverage for horizontal bounds, overflow detection, and scrollbar visibility.
