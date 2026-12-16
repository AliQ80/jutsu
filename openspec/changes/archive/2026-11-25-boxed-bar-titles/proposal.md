## Why

The input and command bars lack the explicit titles used by the other panes. Adding boxed labels on the same row as their content makes their roles clear while preserving vertical space.

## What Changes

- Add a left-hand `INPUTS` title box within the input bar and a matching `COMMAND` title box within the command bar, sharing each bar's top and bottom borders.
- Preserve existing bar heights and input-pane visibility rules.
- Keep the final command centered relative to the full command bar whenever it fits without overlapping the title box; wrap longer commands safely in the content area.
- Match existing pane title typography and focus styling, including input validation feedback.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `composer-layout`: Add same-line boxed bar titles while preserving vertical allocation and command centering.

## Impact

Rendering in `view.go`, shared styles in `styles.go`, and input width calculations in `model.go`. Existing layout tests will need focused coverage for title geometry, command centering, and width constraints. No new dependencies or command execution changes.
