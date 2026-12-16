## Context

The help bar’s row-level style already owns the one-column left padding and is
rendered at the requested terminal width. The renderer’s gap calculation
currently reserves that one padding column before positioning the right-side
badges.

## Goals / Non-Goals

**Goals:**

- Add a one-column right padding to mirror the existing left padding.
- Reserve both padding columns in the available content-width calculation.
- Keep the complete rendered help bar within the requested width, with the
  right-side badges shifted inward by one column.
- Preserve the terminal-background inheritance and key-chip styling.

**Non-Goals:**

- Do not change help text, key bindings, badge content, or chip colors.
- Do not add margin to the command bar, panes, or other application regions.
- Do not introduce a separate wrapper or new layout abstraction.

## Decisions

- Add `PaddingRight(1)` to the existing help-bar style. This reuses the style
  that already owns left padding and keeps the symmetry in one place.
- Change the gap budget to reserve two columns instead of one. The style’s
  requested width remains the terminal width, while the content area accounts
  for both the left and right padding columns.
- Keep the existing minimum internal gap behavior so the left hints and
  right-side badges remain separated even at narrower widths.
- Extend the focused help-bar rendering test to assert the full width and that
  the right-side content stops one column before the terminal edge, while the
  left padding remains one column.

The alternative of appending a raw trailing space to the rendered string was
rejected because it would bypass the style’s width accounting and become
fragile when the terminal width changes.

## Risks / Trade-offs

- [Narrow terminals may leave little room for content] → Preserve the existing
  minimum gap and verify the standard and constrained widths do not overflow.
- [Right-side badges move inward by one column] → Treat this as the intended
  symmetric-margin behavior and cover it with width/alignment assertions.
- [Terminal renderers may trim trailing spaces] → Assert logical rendered width
  and badge positioning rather than relying only on visible trailing spaces.
