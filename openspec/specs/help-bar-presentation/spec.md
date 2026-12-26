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

### Requirement: Help bar always takes one line

The help bar SHALL render as exactly one line that is no wider than the terminal, in every focus context and at every terminal width.

#### Scenario: Content is wider than the terminal

- **WHEN** the hints, folder name and jj status mark need more columns than the terminal has
- **THEN** the help bar still takes one line and the complete frame is no taller than the terminal

#### Scenario: Everything fits

- **WHEN** the terminal has room for the whole bar
- **THEN** all hints, the complete folder name and the jj status mark are visible

### Requirement: Folder name gives way before the hints

When space is short, the help bar SHALL shorten the folder name by replacing its middle with a single `…`, keeping its beginning and end. It SHALL hide the folder icon and name when the complete name does not fit and fewer than 7 columns remain for it. No hint SHALL be cut while the folder name is visible.

#### Scenario: Long name is shortened in the middle

- **WHEN** the folder is `jutsu-small-fixes` and 13 columns remain for the name
- **THEN** the bar shows `jutsu-…-fixes`

#### Scenario: Short name fits whole in a small space

- **WHEN** the folder is `jutsu` and 5 columns remain for the name
- **THEN** the bar shows `jutsu`

#### Scenario: Too little space for a useful name

- **WHEN** the folder name does not fit whole and 6 or fewer columns remain for it
- **THEN** the bar shows neither the folder icon nor the name

#### Scenario: Name contains wide characters

- **WHEN** a folder name with double-width characters is shortened
- **THEN** no character is split and the name takes no more than the columns available

### Requirement: Hints are cut only as a last resort

When the hints do not fit beside the jj status mark after the folder name is hidden, the help bar SHALL cut them at the right end and mark the cut with `…`. The words, order and key-chip spacing of the hints before the cut SHALL NOT change.

#### Scenario: Busiest hints at 80 columns

- **WHEN** the flags pane has focus, the inputs, recall and toggle hints are all available, and the terminal is 80 columns wide
- **THEN** the bar shows the hints from the left in their usual order, ends them with `…`, and still shows the jj status mark

#### Scenario: Busiest hints from 108 columns

- **WHEN** the same hints are available and the terminal is 108 columns wide
- **THEN** every hint is complete

### Requirement: Copy feedback stays visible

While copy feedback is shown, the help bar SHALL keep the complete feedback text visible at widths of 80 columns or more, cutting hints if needed.

#### Scenario: Copy from output at 80 columns

- **WHEN** the user copies output successfully, or the copy fails, in an 80-column terminal
- **THEN** the complete success or failure text is visible and the bar takes one line
