## Why

The help bar currently paints its full row with the fixed Catppuccin Mantle
color (`#181825`), creating a visible gutter and separating the bar from the
terminal’s configured background. Removing that explicit row background will
make the help bar consistent with the terminal-native rendering used elsewhere.

## What Changes

- Remove the explicit background from the help bar’s row-level presentation.
- Let the help bar and its left padding inherit the terminal’s default
  background.
- Preserve the existing help-key chip backgrounds, text colors, spacing,
  content, and width calculations.

## Capabilities

### New Capabilities

- `help-bar-presentation`: The help bar renders without imposing a full-row
  background color while retaining its existing hints and colored key chips.

### Modified Capabilities

<!-- No existing capability requirements are being modified. -->

## Impact

- Affects the help bar rendering style and focused rendering tests.
- Does not change keyboard behavior, help content, APIs, dependencies, or modal
  presentation.
- The key chips remain independently styled and may continue to use their
  existing surface background.
