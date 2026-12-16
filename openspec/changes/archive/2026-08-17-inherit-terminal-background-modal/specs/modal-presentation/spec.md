## Purpose

Keep modal surfaces visually consistent with the terminal-native application by
letting them inherit the terminal’s configured background instead of forcing a
fixed application color.

## ADDED Requirements

### Requirement: Modal surfaces inherit the terminal background

Modal surfaces covered by the shared modal presentation SHALL render without an
opaque application-defined background, so the terminal’s default background is
visible within the modal surface.

#### Scenario: About modal uses the terminal background

- **WHEN** the user opens the About modal
- **THEN** the modal interior uses the terminal’s default background rather than
  the fixed Catppuccin Base color

#### Scenario: Other shared-style modals remain visually consistent

- **WHEN** the user opens an authentication or SSH host-key modal that uses the
  shared modal presentation
- **THEN** its interior also uses the terminal’s default background while its
  border, padding, text, and controls remain visible
