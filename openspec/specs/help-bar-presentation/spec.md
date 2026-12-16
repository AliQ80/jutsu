## Purpose

Keep the help bar visually integrated with the user’s terminal by allowing its
row-level surface to inherit the terminal background while preserving readable
key hints and their intentional emphasis.

## Requirements

### Requirement: Help bar inherits the terminal background

The help bar SHALL render its row-level surface, left padding, and right padding
without an opaque application-defined background, so the terminal’s configured
background remains visible behind the help content.

#### Scenario: Help bar uses the terminal background

- **WHEN** the application renders the help bar
- **THEN** the bar’s row-level surface and left padding use the terminal’s
  default background rather than the fixed Catppuccin Mantle color

#### Scenario: Help key chips retain their emphasis

- **WHEN** the application renders a help key hint inside the help bar
- **THEN** the key chip retains its existing foreground, background, and spacing
  while the surrounding help-bar row inherits the terminal background

#### Scenario: Help bar has symmetric horizontal margins

- **WHEN** the application renders the help bar at a requested terminal width
- **THEN** its right padding reserves the same one-column margin as its left
  padding while the complete bar remains within the requested width
