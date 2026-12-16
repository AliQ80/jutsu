## Why

The horizontal scrollbar needs the continuous `▬` glyph to avoid the dashed appearance caused by repeated narrow rectangles. The vertical scrollbar should retain its original solid `█` thumb rather than adopting the narrower rectangle style.

## What Changes

- Restore the vertical thumb glyph to `█`.
- Keep the horizontal thumb as the continuous horizontal rectangle `▬`.
- Keep the `│` and `─` tracks, proportional sizing, offset positioning, overflow behavior, and pane layout unchanged.

## Capabilities

### New Capabilities
- `continuous-horizontal-scrollbar-thumb`: continuous horizontal thumb rendering while preserving the original vertical scrollbar presentation.

### Modified Capabilities
- None.

## Impact

- Affects the scrollbar thumb renderers in `view.go`.
- Updates focused rendering coverage for the horizontal thumb and preserved vertical glyph.
- No keyboard behavior, track rendering, layout dimensions, or dependencies change.
