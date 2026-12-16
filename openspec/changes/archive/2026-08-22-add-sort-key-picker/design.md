## Context

The TUI already routes key presses through a focused input pane and stores command-input values separately from the command catalog. The existing `SORT_KEY` metadata identifies sort inputs, while the current input flow treats their contents as unrestricted text. See proposal.md and the input-choice-picker delta spec for the user-visible contract.

## Goals / Non-Goals

**Goals:**

- Add a modal picker that follows the existing modal/backdrop and keyboard-navigation conventions.
- Model sort choices as ordered entries with a three-state direction cycle.
- Keep picker state temporary until confirmation and restore the focused input afterward.
- Isolate provider-specific sort metadata from reusable picker navigation and activation behavior.
- Treat the registered sort catalog as authoritative and initialize it from the current known value.
- Advertise picker activation in the focused-input help bar and picker controls in the modal help bar.

**Non-Goals:**

- Discovering or validating external tools.
- Adding `REVSET` or `TEMPLATE` providers now.
- Supporting direct text entry for `SORT_KEY` or implementing jj-side validation.
- Adding drag-and-drop, mouse editing, or a general-purpose expression editor.

## Decisions

- **Make `SORT_KEY` picker-only and use `;` as activation.** The sort vocabulary is finite and represented completely by the catalog, so ordinary text editing adds ambiguity without useful capability. `;` is a single, discoverable key and is not a jj operator in the relevant input syntaxes. Alternatives were F-keys, which are less visible and less portable, and `?`, which is already assigned to the About modal.
- **Use a dedicated modal picker.** This gives the multi-key ordering and direction states enough space without distorting the input pane. A completion popup was rejected for the first version because it is less suitable for editing an ordered set.
- **Use Space as a three-state cycle.** Each row cycles unselected → ascending → descending → unselected, matching the existing flag checklist interaction. Separate add/delete/direction keys were rejected as unnecessary mode-specific controls.
- **Track selection order explicitly.** The first selected field receives the highest sort priority. Deselecting a field removes its rank; reselecting it appends it at the end. Reordering controls are deferred until actual usage demonstrates a need.
- **Show priority without moving rows.** Keep fields in stable catalog order so the cursor does not jump when Space changes a row. Display rank and direction inline, such as `[1↑] Author date` and `[2↓] Name`; after deselection, compact the remaining ranks while preserving their relative order.
- **Use an input-type provider boundary.** A provider maps an input type to choices and parse/format behavior, while the modal owns navigation, temporary state, confirmation, and cancellation. Only `SORT_KEY` is registered initially; future providers are not required to be picker-only.
- **Keep help hints contextual.** The main help bar shows only `; picker` for a focused sort input. The modal shows `Space toggle`, `Enter apply`, and `Esc cancel`; arrow navigation follows the existing list convention and does not need a hint.

## Risks / Trade-offs

- [Risk] Users may expect to type a sort value directly → Mitigation: make the picker affordance visible in the focused-input help bar and keep the catalog complete for supported jj versions.
- [Risk] Selection-order-only editing may make correcting priority cumbersome → Mitigation: make deselect-and-reselect behavior clear, and defer dedicated reorder controls until actual usage demonstrates a need.
- [Risk] Modal layout may be constrained on short terminals → Mitigation: follow existing modal sizing and ensure the picker remains navigable with scrolling or a compact layout.
