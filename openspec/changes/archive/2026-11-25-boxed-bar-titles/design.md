## Context

See proposal.md for motivation. `renderInputPanes` currently renders a single bordered group of fields; `renderCommandBar` renders centered, pre-wrapped command text in a five-row bar. Other pane titles use separate title boxes. This change uses a horizontal title/content arrangement to preserve the vertical allocation.

Lip Gloss width settings wrap rather than clip. Input widths are calculated in `layoutViewports`, including a one-cell allowance for the known textinput overflow issue. Command bars appear in normal and enlarged views.

## Goals / Non-Goals

**Goals:** Keep title and content geometry consistent between both bars, calculate widths before rendering, and preserve full-bar command centering.

**Non-Goals:** Redesign other pane titles, change navigation or execution, or change the existing policy for commands exceeding the bar's content-row capacity.

## Decisions

### Shared horizontal box geometry

Use a fixed title interior width sized for COMMAND plus padding, with INPUTS centered in the same width. Center each title vertically within its existing bar. Use one outer frame with a vertical divider and matching top/bottom junctions, avoiding doubled adjacent borders. Keep style definitions in `styles.go` and share geometry calculations between rendering and input sizing.

Separate title rows were rejected because they consume vertical space. Border-embedded labels were rejected during exploration because the user prefers a boxed title consistent with the pane design.

### Center commands within a symmetric safe region

Reserve the title box and divider on the left and an equal invisible inset on the right. Pre-wrap command text to this symmetric content region and center each resulting line within it. Its midpoint equals the midpoint of the full bar, subject to single-cell rounding. This preserves true full-bar centering for both short and wrapped commands. Centering in all remaining space beside the title was rejected because it shifts the command right.

For widths too small to fit the fixed title geometry plus a content cell, bound all measurements and use a compact title allocation that clips labels rather than wrapping them. Preserve full-bar centering wherever a symmetric content cell fits; at degenerate widths, prioritize bounded rendering and intact frame height. This fallback does not introduce a new supported minimum terminal size.

### Preserve row allocations and state feedback

Keep existing `paneRows` and command-bar height allocations. Reduce only input field widths to account for the title/divider while retaining the textinput safety margin. Preserve labels and input ordering. Apply focus and validation border styles to the entire frame including title and junctions. Avoid extending the existing inline input style construction; place new shared styles in `styles.go`.

## Risks / Trade-offs

- [Symmetric insets reduce command wrapping width] → Accept earlier wrapping to retain full-bar centering; check representative long commands against existing overflow behavior.
- [Width-dependent wrapping grows fixed boxes] → Calculate display-cell widths before applying styles; verify input scrolling and short terminals.
- [Normal and enlarged views diverge] → Keep all title rendering inside the shared command-bar renderer and verify both enlarged modes.
- [ANSI or wide characters distort measurements] → Use terminal display-cell measurements rather than byte counts; test a wide-character command.

## Migration Plan

No data migration or dependency changes. Ship with the normal binary update; reverting the rendering and sizing changes restores the previous presentation.
