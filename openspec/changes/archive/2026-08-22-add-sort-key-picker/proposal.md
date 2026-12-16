## Why

The `--sort` input currently requires users to remember jj's sort-key names and the trailing `-` convention for descending order. A dedicated picker would make multi-key bookmark/tag sorting discoverable and eliminate unnecessary syntax entry for this finite set of choices.

## What Changes

- Make the `SORT_KEY` input picker-only, opened with `;` while it is focused.
- Allow multiple sort keys to be selected in priority order.
- Represent each selected key as ascending, descending, or unselected; pressing Space cycles through those states.
- Apply the ordered selections as jj's comma-separated sort value, using a trailing `-` for descending keys.
- Initialize the picker from the current known sort value, including values restored through Jutsu's existing command snapshot.
- Show `; picker` in the main help bar when the sort input is focused; show `Space toggle`, `Enter apply`, and `Esc cancel` in the picker modal.
- Keep the picker mechanism generic enough to support future `REVSET` and `TEMPLATE` choice providers, without adding tool discovery or `TOOL` support in this change.

## Capabilities

### New Capabilities

- `input-choice-picker`: Contextual, multi-value choice picking for supported command inputs, initially covering `--sort`.

### Modified Capabilities

- None.

## Impact

- Affects the input-pane interaction and modal rendering/state in the Bubble Tea TUI.
- Adds sort-key choice metadata and formatting logic for the existing `SORT_KEY` input type.
- Changes no jj command syntax or external dependencies; the catalog remains the source of truth for supported sort keys.
