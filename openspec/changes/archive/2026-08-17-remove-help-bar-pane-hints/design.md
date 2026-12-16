## Context

The help bar is assembled by `renderHelpBar` from a pane-specific list of key/description entries. The current output list includes `scroll` and `pan`, the docs list includes `scroll`, and the input list includes `navigate`. See the proposal and `specs/help-bar-pane-hints/spec.md` for the intended user-visible behavior.

## Goals / Non-Goals

**Goals:**

- Keep help-bar content pane-specific while removing the requested low-value hints.
- Preserve the ordering, styling, sizing, and behavior of all remaining entries.
- Add focused unit coverage for the three affected pane states.

**Non-Goals:**

- Do not change keyboard handling, scrolling, panning, or input navigation.
- Do not change help-bar layout, colors, badges, or global hints.
- Do not add a new abstraction or configuration layer for hint visibility.

## Decisions

- **Remove entries at their pane-specific source lists.** Delete only the affected entries from the output, docs, and input branches of `renderHelpBar`. This is preferable to a generic filtering mechanism because the behavior is static, local, and limited to three existing lists.
- **Test rendered text by focus pane.** Extend the existing help-bar unit tests to assert that each removed description is absent and representative retained descriptions remain present. This verifies the observable contract without coupling tests to internal entry types.

## Risks / Trade-offs

- [Risk] Existing help-bar snapshots or width assumptions could depend on the removed entries. → Mitigation: run the existing Go test suite and retain the current width and padding assertions.
- [Trade-off] The controls remain usable but are no longer advertised in these panes. → This is intentional and matches the requested reduction in visual noise.

## Migration Plan

No migration is required. The change is limited to local TUI rendering and can be reverted by restoring the removed help-bar entries.
