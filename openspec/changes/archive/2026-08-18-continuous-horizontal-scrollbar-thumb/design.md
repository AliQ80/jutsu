## Context

See proposal.md for motivation and `specs/continuous-horizontal-scrollbar-thumb/spec.md` for the visual contract. The output pane has separate vertical and horizontal scrollbar renderers. The horizontal renderer now uses `▬` to avoid gaps between narrow thumb cells; the vertical renderer should retain the original `█` thumb.

## Goals / Non-Goals

**Goals:**
- Restore `█` for vertical thumb cells and retain `▬` for horizontal thumb cells.
- Make the horizontal thumb read as a continuous bar.
- Preserve thumb sizing, position, tracks, widths, and all scrolling behavior.

**Non-Goals:**
- Do not change the `│`/`─` tracks.
- Do not add background fills, glyph composition, custom terminal drawing, or layout changes.
- Do not change horizontal scrolling math or overflow detection.

## Decisions

### Use the horizontal rectangle while preserving the vertical thumb

Keep the horizontal thumb cell glyph as `▬`. This glyph is designed to occupy the horizontal axis so adjacent cells visually join into a continuous bar. Restore the vertical thumb cell glyph to `█` so the established vertical presentation remains unchanged.

Changing the vertical glyph was rejected because only horizontal continuity is needed. Background fills were rejected because they occupy the full terminal cell height and make the thumb visually thicker. `━` was rejected because it reads as a line rather than a compact rectangle.

### Preserve the existing renderer geometry

Keep the current thumb-size and thumb-start calculations, emit `█` vertically and `▬` horizontally, and keep the existing `│`/`─` tracks and all output pane dimensions unchanged.

### Verify continuity and dimensions directly

Add focused assertions for the horizontal `─`/`▬` and preserved vertical `│`/`█` indicators, verify both widths remain unchanged, and assert the horizontal thumb has no intentional separator characters. Tests should not depend on a full-screen snapshot.

## Risks / Trade-offs

- [A terminal font still leaves slight spacing around `▬`] → Verify in the user's terminal; the glyph is the standard horizontal rectangle alternative and avoids the known narrow-rectangle side bearings.
- [The horizontal rectangle appears too tall or visually heavy] → Revert the horizontal glyph-only change; no layout or scrolling state is coupled to it.

## Migration Plan

No migration is required. Rollback consists of restoring the horizontal thumb to `▮`; the vertical `█` is retained.
