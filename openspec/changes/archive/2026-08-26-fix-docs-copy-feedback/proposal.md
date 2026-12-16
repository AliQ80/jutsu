## Why

Copying from the docs pane displays the same green success indicator as the output pane and command bar, but the documentation text is not reliably available to paste targets. The clipboard command currently hides errors and publishes text without an explicit text MIME type, so Wayland clients may see `application/octet-stream` and ignore it even when the command exits successfully.

## What Changes

- Make clipboard copy success depend on the clipboard command completing successfully.
- Surface copy failures instead of displaying a false success indicator.
- Ensure docs-pane copy uses clean, user-readable documentation text rather than terminal-rendered styling data.
- Publish copied content as `text/plain;charset=utf-8` so ordinary paste targets recognize it as text.
- Add focused coverage for docs copy payload handling and clipboard result reporting.

## Capabilities

### New Capabilities

- `clipboard-copy-feedback`: Reliable copy behavior and truthful success/failure feedback for copy actions across the docs, output, and command panes.

### Modified Capabilities

- None.

## Impact

- Affects the Bubble Tea key handlers for docs, output, and command-bar copy actions.
- Affects the clipboard process wrapper, MIME declaration, and copy status messages.
- Adds or updates unit coverage; no external API or dependency change is expected.
