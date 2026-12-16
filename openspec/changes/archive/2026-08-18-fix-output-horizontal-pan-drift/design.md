## Context

See proposal.md for the motivation and specs/output-horizontal-panning/spec.md for the observable contract. The output pane now uses native horizontal offsets, but its fixed-width rendering path still wraps tabbed text inconsistently. The viewport measures a tab as zero display cells while Lipgloss expands it during rendering, so tab-indented `jj diff` lines can become wider after measurement and wrap into extra rows. The raw output is also used for copying and must remain available independently of the normalized display form.

## Goals / Non-Goals

**Goals:**

- Keep raw output lines as the single source of truth while changing only the viewport's horizontal position.
- Keep raw output available for copying while deriving a stable display representation for the viewport.
- Preserve vertical offset and visible row identity during horizontal navigation.
- Keep horizontal overflow detection, scrollbar sizing, and thumb position based on the same source content and effective viewport offset.
- Prevent tabs from creating a mismatch between measured and rendered line widths.
- Clamp the horizontal offset after viewport resizing and when content is replaced.
- Cover ANSI-styled text, wide Unicode text, vertical scrolling, boundaries, and right/left round trips with regression tests.

**Non-Goals:**

- Adding clickable horizontal-scrollbar controls; this change covers the existing keyboard left/right navigation path and its visual scrollbar.
- Changing output formatting, vertical scrolling increments, pane layout, or the output history model.
- Adding a dependency or changing the public API.

## Decisions

### Use the viewport's native horizontal offset

Horizontal navigation will update the output viewport's built-in horizontal offset rather than rewriting each output line. The viewport already performs cell-aware slicing and understands ANSI escape sequences and wide characters. This removes the duplicated slicing logic and prevents content replacement from triggering row re-measurement.

The alternative—continuing to call a custom ANSI-skipping function and replacing viewport content—was rejected because it duplicates dependency behavior, creates two representations of the same output, and is the source of the observed vertical drift. Manually slicing during rendering was also rejected because it would duplicate cell-width and escape-sequence handling in the view layer.

### Keep raw output as the viewport content

When command output changes, the raw lines will remain available for clipboard copying, while a normalized display projection will be installed into the viewport once and the horizontal offset will be reset to the beginning. The same normalized display lines will determine output width and overflow layout, while the thumb position will derive from the viewport's effective horizontal offset. Every path that replaces visible output must update both representations together.

### Normalize tabs before measurement

Tabs in display lines will be expanded to the fixed four-space representation already used by Lipgloss's default tab rendering before the lines reach viewport width measurement or slicing. This keeps the measured and rendered widths identical while preserving the current visual indentation convention.

Changing only a Lipgloss `TabWidth` setting was rejected because the viewport performs width measurement and slicing before the outer style renders tabs; it would leave the two stages inconsistent or remove tabs without guaranteeing stable rows. Disabling all fixed-width styling was also rejected because the output pane still needs its borders, padding, scrollbar columns, and reserved horizontal-scrollbar row.

### Re-clamp after layout changes

Viewport width can change when the terminal is resized or the output pane is enlarged. After setting the new dimensions, the existing horizontal offset will be reapplied through the viewport's clamping API so an offset that was valid at the old width cannot expose blank or invalid content.

### Test behavior at the model and rendering boundaries

Regression tests will record the vertical offset and visible output rows, perform right/left navigation, and assert that only the horizontal slice changes. Separate assertions will cover offset limits, scrollbar thumb movement, ANSI/wide-character content, tab-indented diff-style lines, and the absence of a horizontal scrollbar when content fits.

## Risks / Trade-offs

- [Viewport behavior is tied to the pinned Bubble dependency version] → Use its public horizontal-offset API and test against the repository's current dependency version; do not rely on internal fields.
- [Terminal resizing can invalidate a previously valid horizontal offset] → Reapply the existing offset after width changes so the dependency clamps it to the new maximum.
- [The visible horizontal step remains an implementation detail of the current key handling] → Preserve the existing step size while changing only the offset mechanism.
- [Expanding tabs to four spaces differs from terminal tab-stop semantics in unusual column positions] → Match the existing Lipgloss display convention consistently; do not introduce a second tab-stop model in this change.

## Migration Plan

No persisted data or external API is involved. Add the display normalization at every output replacement boundary, run the focused output-pane tests and the full Go test suite, then manually verify right/left navigation from the top and from a vertically scrolled position using both `jj diff` and `jj log`. Rollback is a source revert if the regression tests or manual verification expose a compatibility issue.
