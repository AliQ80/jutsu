## Context

The global key router currently handles `o`/`O` and `d`/`D` before dispatching keys to pane-specific handlers. Enlarged state is represented separately from focus, and existing exit helpers restore `lastFocusPane`, which is correct for uppercase exits but too broad for lowercase transitions to the normal pane.

## Goals / Non-Goals

**Goals:**

- Preserve the existing global shortcut structure.
- Make lowercase keys clear only the relevant enlarged flag while retaining focus on the corresponding normal pane.
- Reuse existing layout and docs-refresh behavior.
- Add focused unit coverage for enlarged and non-enlarged transitions.

**Non-Goals:**

- Changing pane rendering, viewport dimensions, scrolling, mouse behavior, or command execution.
- Introducing a new navigation abstraction or changing key names.

## Decisions

- **Branch in the existing global key cases.** The transition is owned by the same router that currently distinguishes lowercase and uppercase shortcuts, so no new dispatch layer is needed.
- **Lowercase enlarged exits retain focus.** For enlarged output, clear `outputEnlarged` and keep `focusPane == focusOutput`; for enlarged docs, clear `docsEnlarged` and keep `focusPane == focusDocs`. This lets the existing layout path render the normal pane immediately.
- **Uppercase exits continue using the existing composer exit behavior.** `O` and `D` will continue to call the existing helpers, preserving `lastFocusPane` semantics and docs refresh behavior.
- **Relayout after each lowercase transition.** Clearing enlarged state changes viewport dimensions, so the normal `layoutViewports()` path must run before returning. Docs will also refresh after returning to the normal docs context, matching the existing docs exit path.
- **Tests target observable model state.** Unit tests will send key messages through `Update`, assert focus/enlargement state, and confirm the four enlarged transitions plus unchanged normal shortcuts.

Alternative considered: routing lowercase keys through `handleOutputKeys`/`handleDocsKeys`. Rejected because the global router already owns these shortcuts and the enlarged-state distinction must happen before normal pane handlers.

## Risks / Trade-offs

- **[Risk]** A future shortcut change could accidentally bypass the enlarged-state branches. → Keep regression tests at the `Update` boundary for both panes and both key cases.
- **[Risk]** Docs content could remain wrapped for the enlarged width after returning. → Invoke the existing docs refresh after relayout, consistent with the current docs exit path.

## Migration Plan

No data or deployment migration is required. Implement the key-routing adjustment, run the focused and full Go test suites, and revert the small routing/test diff if needed.
