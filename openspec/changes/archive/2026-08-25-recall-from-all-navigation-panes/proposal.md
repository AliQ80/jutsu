## Why

The `r` recall action currently works only from composer panes, even though the same previously executed command can be recalled while the user is focused on other navigational panes. This makes the shortcut inconsistent with the rest of the pane navigation model and hides a useful action from users.

## What Changes

- Allow `r` to recall the last command from the output, docs, and command-bar panes.
- Keep `r` available for normal text entry when the input pane is focused.
- Show the `r recall` help hint on every eligible non-input pane when a command is available to recall.
- Preserve the existing recall behavior, including restoring the saved composer selection and inputs.

## Capabilities

### New Capabilities

- `pane-command-recall`: Recall the last executed command consistently from eligible navigation panes.

### Modified Capabilities

<!-- No existing OpenSpec capabilities are present in this repository. -->

## Impact

- Affects keyboard routing and contextual help rendering in the Bubble Tea model/view layer.
- No external APIs, dependencies, command formats, or persisted data change.
- Input-pane typing behavior remains unchanged.
