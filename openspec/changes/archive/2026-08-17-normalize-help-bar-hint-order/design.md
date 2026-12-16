## Context

See `proposal.md` for the motivation. The help bar already builds an ordered slice of entries for each focus context, then appends conditional contextual entries. The inconsistency is therefore localized to entry declaration and conditional-entry ordering; key routing itself is already established elsewhere.

## Goals / Non-Goals

**Goals:**

- Make the visible hint sequence deterministic and consistent across focus contexts.
- Preserve each pane's existing actions and key bindings.
- Make contextual hints a separate, consistently ordered group.
- Add coverage that verifies sequence, not only presence.

**Non-Goals:**

- Redesigning key bindings or pane navigation.
- Changing help-bar styling, spacing, truncation, or responsive layout.
- Adding a generic hint-sorting abstraction that could obscure intentional priority.

## Decisions

### Keep explicit ordered entry lists

Maintain explicit per-context entry lists and arrange them according to the semantic priority defined by the spec. This is preferable to sorting by key, description, or insertion metadata: alphabetical ordering is not meaningful for interaction priority, and a generic sorter would make pane-specific exceptions harder to see.

### Use one stable contextual order

Build conditional contextual entries in the order `i inputs`, `r recall`, `spc toggle`, then append them after the base list and separator. This keeps context-sensitive additions from shifting the base action hierarchy.

### Treat docs quit as an advertised capability

Include `q quit` in the docs context's base list. The key is already handled globally outside the inputs context, so this is a help-text correction rather than a behavior change.

### Test the rendered sequence at the presentation boundary

Extend help-bar tests to extract or compare the ordered hint labels from rendered output at a sufficiently wide width. Keep existing width, padding, and style tests intact; ordering tests should fail when entries are present but rearranged, while avoiding assertions about ANSI styling or terminal background behavior.

## Risks / Trade-offs

- **[Risk]** A future pane-specific action may be inserted in the wrong priority group. → **Mitigation:** keep the semantic ordering documented in the spec and require exact sequence coverage for each focus context.
- **[Risk]** Exact rendered-string tests could become brittle when copy or styling changes. → **Mitigation:** assert ordered key/description labels rather than the complete ANSI-rendered bar or spacing.
- **[Trade-off]** Explicit lists duplicate a small amount of ordering knowledge across contexts. → **Mitigation:** accept the duplication because it keeps each context's available actions obvious and avoids speculative abstraction.
