## Why

The About modal currently paints an opaque `#1e1e2e` background, which can
conflict with the terminal theme and differs from the rest of the interface.
Making the shared modal surface inherit the terminal background will keep the
modal visually consistent with the application’s terminal-native presentation.

## What Changes

- Remove the explicit background color from the shared modal box style.
- Allow the About modal, and the other modals using that shared style, to
  inherit the terminal’s default background.
- Preserve the existing modal borders, padding, foreground colors, content,
  and backdrop behavior.

## Capabilities

### New Capabilities

- `modal-presentation`: Modal surfaces inherit the terminal background instead
  of imposing an opaque application background.

### Modified Capabilities

<!-- No existing capability specs are present in this repository. -->

## Impact

- Affects the shared `modalBoxStyle` used by the About, authentication, and SSH
  host-key modals.
- No API, dependency, command behavior, or persistence changes.
- The change is limited to terminal rendering and may alter the appearance of
  all three shared-style modals.
