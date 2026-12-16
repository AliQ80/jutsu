## Why

The input pane currently appears below the docs pane, separating command-value entry from the composer. Moving inputs directly below the composer improves the composing flow while preserving the existing input, docs, focus, validation, and enlargement behavior.

## What Changes

- Render the normal left-column panes in the order Composer, Inputs, then Docs.
- Preserve the existing composer and input sizing; let the docs pane consume the remaining vertical space.
- Keep input navigation, editing, validation flashes, docs focus, scrolling, and enlarged-docs behavior unchanged.
- Keep the output pane, command bar, and help bar unchanged.

## Capabilities

### New Capabilities
- `composer-layout`: Defines the normal pane ordering and preserved interaction behavior for command composition.

### Modified Capabilities
- None.

## Impact

- Affects the TUI's normal left-column layout and its vertical dimension calculations.
- No command execution, input semantics, docs content, output behavior, or external dependencies change.
- Existing layout and interaction tests may need coverage for the reordered panes and docs height allocation.
