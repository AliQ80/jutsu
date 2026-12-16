## Context

The About modal already renders through the shared modal-backdrop path, and the model has a deep-copied backdrop snapshot used by the other modal flows. However, the `?` key path opens the About modal without capturing that snapshot, so rendering can fall back to live state. The existing modal content also uses the repository URL and sizes its title against that shorter line.

## Goals / Non-Goals

**Goals:**

- Reuse the existing backdrop snapshot mechanism when the About modal opens.
- Ensure the snapshot remains independent of subsequent model mutations and is cleared when the modal closes.
- Display the full published documentation URL without clipping or wrapping the modal unexpectedly.
- Add focused unit coverage for the open/close lifecycle, snapshot stability, and modal content.

**Non-Goals:**

- Changing the About modal key bindings, version fallback behavior, modal styling, or mutual-exclusion rules.
- Adding link-opening behavior; the URL remains display-only.
- Changing the documentation site or its deployment configuration.

## Decisions

- **Capture state at the existing `?` transition.** Call the established backdrop snapshot operation immediately before marking the About modal open. This keeps capture semantics aligned with the other modal types and avoids inventing a second rendering or string-cache path.
  - *Alternative considered:* cache the already-rendered terminal string. Rejected because the existing snapshot can be reflowed on terminal resize and preserves the model's established layout behavior.

- **Keep the snapshot immutable through deep copies.** Continue relying on the snapshot's copied mutable slices/maps so command results and other updates to the live model cannot change what the modal displays.
  - *Alternative considered:* block all background state updates while the modal is open. Rejected because it would interfere with asynchronous command completion and is broader than the visual requirement.

- **Use the documentation-site URL as the modal's sole project link.** Replace the repository text in the existing content list and size the title against the new widest line so the modal remains a compact, centered box.
  - *Alternative considered:* show both repository and documentation links. Rejected because the requirement calls for the docs site and the modal intentionally has no extra affordances.

- **Test behavior at the model/render boundary.** Extend the existing About modal and modal-backdrop unit tests: open through `Update`, assert the docs URL, mutate live state while open, assert the rendered backdrop remains based on the original state, then close and assert the snapshot is released.

## Risks / Trade-offs

- [Longer URL increases modal width] → Derive the title alignment width from the documentation URL (or otherwise size against the widest displayed line) and assert the rendered modal width in tests.
- [A future mutable field could be added without snapshot copying] → Keep the snapshot test mutating representative live state and review new mutable model fields against the existing deep-copy contract.

## Migration Plan

No migration is required. The change ships with the next binary; existing users see the new URL and stable backdrop when they open the About modal. Reverting the code change restores the prior display and opening behavior.
