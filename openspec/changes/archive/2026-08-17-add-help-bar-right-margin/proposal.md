## Why

The help bar currently has a one-column left padding but no matching right
margin, so its content reaches the terminal edge asymmetrically. Adding an equal
right margin will give the bar balanced horizontal spacing without changing its
content or key-chip emphasis.

## What Changes

- Add a one-column right margin to match the existing one-column left padding.
- Adjust the help bar’s available-width calculation so both margins fit within
  the requested terminal width.
- Preserve help hints, right-side badges, key-chip styling, and overall bar
  width.

## Capabilities

### New Capabilities

<!-- No new capability is introduced. -->

### Modified Capabilities

- `help-bar-presentation`: The help bar gains symmetric one-column horizontal
  margins while retaining its existing terminal-background behavior and
  content styling.

## Impact

- Affects help bar layout styling and its width/alignment tests.
- No changes to keyboard behavior, help content, APIs, dependencies, or other
  application panes.
