## Why

Horizontal panning in the output pane originally rewrote viewport content on every arrow-key press, causing visible vertical drift. After switching to native horizontal offsets, tab-indented output such as `jj diff` can still wrap unexpectedly: width measurement treats tabs differently from Lipgloss rendering, which creates extra visual rows and makes panning appear unstable. The output pane must remain horizontally scrollable without introducing wrapping that is not present in the source output.

## What Changes

- Keep the output viewport's source lines unchanged while horizontally panning.
- Make left/right navigation change only the viewport's horizontal offset.
- Keep the horizontal scrollbar thumb synchronized with the effective horizontal offset.
- Preserve the current vertical viewport position during horizontal movement.
- Normalize tabbed display output consistently before viewport width measurement and rendering so tabs cannot create incidental wrapping.
- Keep the raw output representation available for copying while using a width-consistent display representation in the viewport.
- Add regression coverage for vertical-position and visible-row stability while panning right and left.
- Add regression coverage for tab-indented, diff-style output that must remain on one visual row per source line.

## Capabilities

### New Capabilities

- `output-horizontal-panning`: Stable horizontal navigation and scrollbar behavior for wide output content.

### Modified Capabilities

<!-- No existing capability specifications are present; this change introduces the output-panning contract. -->

## Impact

- Affects the output-pane state and rendering paths in `model.go` and `view.go`.
- Affects the output display-normalization boundary and output width calculations.
- Extends output-pane unit coverage.
- Uses the horizontal scrolling behavior already provided by the Bubble viewport dependency; no new dependency or public API is required.
