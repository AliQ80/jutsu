## Context

The help bar builds focus-specific shortcut entries and appends working-directory and jj-version badges on the same row. See proposal.md for motivation and the delta spec for observable behavior.

## Goals / Non-Goals

**Goals:**
- Reduce persistent composer help-bar width by removing only redundant movement hints.
- Preserve all keyboard behavior and the existing status-badge placement.

**Non-Goals:**
- Rework help-bar layout, add responsive hint prioritization, or introduce a top status bar.
- Change any keybindings or help shown in non-composer panes.

## Decisions

- Remove the two movement entries only from the default composer entry list. This is the smallest change at the presentation source and leaves all key routing untouched.
- Retain the current right-aligned status badges. Moving them to a top bar would consume a permanent content row for passive diagnostic information; dropping redundant hints addresses the immediate crowding.

## Risks / Trade-offs

- [New users may not immediately infer arrow-key navigation] → The pane arrangement and conventional terminal controls make these actions discoverable; the about/help surface remains available for broader guidance.
- [Very narrow terminals may still crowd the row] → This change deliberately reduces the baseline width only; responsive overflow behavior is out of scope and can be assessed separately if needed.
