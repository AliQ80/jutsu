## Context

See proposal.md for motivation and `specs/output-horizontal-panning/spec.md` for required behavior. The output pane retains unshifted ANSI-styled source lines in `outputLines`, then `applyXOffset()` creates the viewport content by skipping `xOffset` visible characters. Right-pan currently increments that offset without measuring output width. `renderRightPane()` independently renders a vertical scrollbar beside the viewport.

## Goals / Non-Goals

**Goals:**
- Derive one maximum horizontal offset from ANSI-aware rendered widths and the output viewport width.
- Keep output content and both scrollbar indicators inside the existing fixed-size output box.
- Reuse the existing scrollbar appearance and thumb-position model where practical.

**Non-Goals:**
- Add mouse horizontal scrolling, a configurable gutter, or horizontal scrolling to docs and modal viewports.
- Change output copy behavior or wrap long command output.

## Decisions

### Measure source output, not shifted viewport content

Calculate the widest visible output line from `outputLines` before applying `xOffset`, ignoring ANSI escape sequences and using terminal display-cell widths. The maximum offset is `max(0, widest - visibleWidth)`, then the current offset is clamped whenever either input changes.

This prevents shifted content from shrinking the calculated limit and correctly handles coloured output. Rune counts were rejected because wide characters can occupy multiple terminal columns.

### Make scrollbar layout conditional

Determine horizontal overflow before sizing the output viewport. Reserve the bottom content row only when the horizontal scrollbar is needed; reserve the existing right-side scrollbar column independently for vertical overflow. When both overflow, render a single corner cell where the indicators meet.

Always reserving the bottom row was rejected because it would reduce normal output capacity without an indicator, violating the requirement that the row remain available when no horizontal pan exists.

### Reapply the offset after every relevant layout or output change

Centralize offset clamping with the existing content-shift operation. Invoke it after output content replacement, pane layout changes, terminal resizing, and enlarged-pane changes as well as after left/right key input.

This is preferable to relying only on key handling because a formerly valid offset can become invalid after a wider viewport or shorter command output.

### Reuse indicator semantics

Give the horizontal thumb the same proportional sizing and offset mapping used by the vertical scrollbar, transposed across the available row. Render neither an indicator nor its reserved dimension unless its axis overflows.

## Risks / Trade-offs

- [ANSI/control-sequence parsing disagrees with terminal rendering] → Reuse or extend the existing ANSI-aware output traversal and add tests for styled and wide-character lines.
- [Conditional bars create width/height feedback] → Calculate overflow and final content dimensions in a stable order, then test neither/each/both-overflow layouts.
- [Narrow terminal leaves too little content space] → Clamp calculated dimensions to at least one cell, matching the current viewport layout safeguards.

## Migration Plan

No data or compatibility migration is required. The behavior is local to the TUI; rollback is reverting the code change.
