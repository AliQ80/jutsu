## Context

The current command snapshot and restore operation already provide the required behavior. Keyboard handling is split by focus pane, while the help bar independently chooses contextual hints. The change must keep `r` available as input text and avoid duplicating restore logic across handlers.

## Goals / Non-Goals

**Goals:**

- Route recall from all eligible non-input panes through the existing restore operation.
- Keep the command bar, output, and docs navigation behavior intact for other keys.
- Align the help-bar condition with the actual shortcut scope.
- Add focused regression coverage for routing and hint visibility.

**Non-Goals:**

- Changing snapshot contents or recall semantics.
- Adding command history beyond the existing last-command snapshot.
- Changing input-pane key handling or help text unrelated to recall.

## Decisions

- **Handle recall at the shared key-routing boundary.** The top-level keypress dispatch already knows whether focus is in the input pane. Handling `r` there for all non-input panes avoids repeating the same case in composer, output, docs, and command-bar handlers. The alternative—adding a case to each handler—is more repetitive and risks inconsistent behavior.
- **Use the existing `restoreLastCmd` operation.** It already restores selection, flags, values, indices, layout, docs, and command text. No second restoration path or new state is needed.
- **Define eligibility as non-input focus with an existing snapshot.** This includes normal and enlarged output/docs views and the command bar, while excluding the input pane where `r` is data. The help bar will use the same condition so the UI does not advertise unavailable actions.
- **Close enlarged views as part of recall.** When recall is triggered from enlarged output or docs, clear the corresponding enlargement state before restoring focus and recalculating layout. This makes the visible result match the saved composer focus instead of leaving an enlarged view active without focus.
- **Test behavior at the model level.** Keypress tests should verify state restoration from representative non-composer panes and verify that input focus preserves text entry. Help-bar tests should cover the expanded hint scope.

## Risks / Trade-offs

- [Global routing precedence] → The shared shortcut must run after modal/picker guards and before pane-specific handlers, so modal inputs and sort-key entry retain priority.
- [Command-bar semantics] → Pressing `r` will recall rather than insert/edit text there; this is intentional because the command bar is a navigation/action pane and does not accept free-form text input.
- [Enlarged-view state] → Restoring focus without clearing enlargement could leave the layout inconsistent; clear enlargement state before the restore operation rebuilds layout.
- [Hint drift] → Future panes could be added without updating the eligibility condition; keep the shortcut and hint checks adjacent or covered by pane-scope tests.
