## Purpose

Provides predictable horizontal navigation for output that is wider than the visible output pane without disturbing vertical reading position.

## ADDED Requirements

### Requirement: Horizontal navigation preserves vertical position

When output is wider than the visible pane, horizontal navigation MUST change the visible columns without changing the currently visible output rows or the vertical scrollbar position.

#### Scenario: Panning right from the top

- **WHEN** the user focuses wide output at the top and presses the right navigation key
- **THEN** the output shifts horizontally while the first visible row remains the first visible row
- **AND** the vertical scrollbar remains at the same position

#### Scenario: Panning while vertically scrolled

- **WHEN** the user horizontally navigates output after scrolling vertically
- **THEN** the same vertical slice of output remains visible while the horizontal slice changes

#### Scenario: Panning back left

- **WHEN** the user moves right and then navigates left by the same number of steps
- **THEN** the original horizontal slice and vertical slice are restored

### Requirement: Horizontal navigation is bounded

Horizontal navigation MUST stop at the beginning and end of the available output width, without exposing content outside the output or changing vertical navigation state.

#### Scenario: At the left boundary

- **WHEN** the horizontal position is already at the beginning and the user navigates left
- **THEN** the output position remains unchanged

#### Scenario: At the right boundary

- **WHEN** the horizontal position is already at the maximum available offset and the user navigates right
- **THEN** the output position remains unchanged

### Requirement: Horizontal scrollbar reflects the output position

When horizontal overflow exists, the horizontal scrollbar MUST be visible and its thumb MUST correspond to the current horizontal position. It MUST NOT alter the vertical scrollbar or consume additional output rows beyond the reserved scrollbar row.

#### Scenario: Wide output shows horizontal progress

- **WHEN** the output is wider than the visible pane and the user navigates horizontally
- **THEN** the horizontal scrollbar thumb moves in the same direction as the output view
- **AND** the vertical scrollbar remains independently positioned

#### Scenario: Output fits horizontally

- **WHEN** all output lines fit within the visible pane
- **THEN** no horizontal scrollbar is shown
- **AND** horizontal navigation does not change the output

### Requirement: Output formatting remains intact during panning

Horizontal navigation MUST preserve the output's visible text and formatting semantics, including styled text and wide Unicode characters, while changing only the displayed horizontal slice.

#### Scenario: Styled or wide output is panned

- **WHEN** the user horizontally navigates output containing ANSI styling or wide Unicode characters
- **THEN** the displayed slice remains correctly aligned and the output does not acquire vertical drift

### Requirement: Output lines do not wrap because of tab formatting

The output pane MUST keep each source line on one visual row unless the source contains an explicit newline. Tab characters MUST be represented consistently for width measurement and rendering so tab-indented output cannot create additional wrapped rows.

#### Scenario: Tab-indented diff output is displayed

- **WHEN** the output contains tab-indented diff-style lines
- **THEN** each source line occupies one visual row in the output pane
- **AND** the output remains horizontally scrollable when a line exceeds the visible width

#### Scenario: Tab-indented output is panned

- **WHEN** the user navigates horizontally across tab-indented output
- **THEN** the number and identity of visible rows remain stable
- **AND** the horizontal position changes without introducing or removing wrapped rows

#### Scenario: Styled tab-indented output is displayed

- **WHEN** tab-indented output also contains ANSI styling
- **THEN** styling remains intact and the tab representation does not cause fixed-width wrapping
