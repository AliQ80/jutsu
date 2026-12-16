## Context

See proposal.md for the motivation and spec.md for the user-visible contract. The composer currently stores the FLAGS cursor as an index into the complete command-flag slice, while mandatory flags are ordered before optional flags and rendered as locked entries. Focus entry, vertical navigation, mouse selection, and restored snapshots can therefore target a mandatory index.

## Goals / Non-Goals

**Goals:**

- Make focus movement operate on the subset of non-mandatory command flags.
- Keep the existing full flag slice and rendering indices intact.
- Apply the same eligibility rule to keyboard, mouse, safety-clamp, and restore paths.
- Add focused unit coverage for mixed and all-mandatory flag sets.

**Non-Goals:**

- Hiding mandatory flags or changing their locked visual treatment.
- Changing flag ordering, selection, conflict handling, command construction, or validation.
- Changing focus behavior for selected global flags, which are display-only pinned rows.

## Decisions

### Use navigable indices without changing the underlying flag slice

Determine eligible positions from the current command flags and retain `flagIdx` as an index into that original slice. This avoids breaking the view's cursor and pinned-global-row offset calculations.

An alternative would be to build a filtered flag slice, but that would require translating indices throughout rendering, input handling, scrolling, and command selection.

### Normalize focus at every entry and restoration boundary

Horizontal entry, mouse entry, pane clamping, and snapshot restoration will all reject or normalize mandatory positions. This keeps the invariant intact even when a stale index originates outside normal up/down navigation.

An alternative would be to fix only up/down navigation, but stale indices from restored state or prior commands could still leave the cursor on an inert flag.

### Wrap only across eligible positions

Up/down movement will choose the previous or next non-mandatory index and wrap between the first and last eligible positions. When no eligible position exists, focus remains on the prior composer pane rather than entering FLAGS.

This is preferable to allowing focus on a mandatory row and making Space a silent no-op, which is the current confusing behavior.

## Risks / Trade-offs

- [Risk] Existing snapshots may contain a mandatory flag index. → Normalize the index when restoring focus and fall back to the previous composer pane if no optional flag exists.
- [Risk] The current catalog may not contain an all-mandatory command. → Use synthetic model fixtures in unit tests to exercise the no-focus path.
- [Risk] Pinned global rows could be mistaken for navigable flags. → Keep eligibility scoped to `currentFlags()`; global rows remain display-only and outside the cursor index.
