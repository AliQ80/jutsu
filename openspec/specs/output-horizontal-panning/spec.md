# output-horizontal-panning Specification

## Purpose

Keep output-pane horizontal navigation within available command output and make horizontal overflow visible.

## Requirements

### Requirement: Horizontal pan is bounded by output width

The system MUST limit the output pane's horizontal offset to the range from zero through the difference between the widest output line and the visible output width. When output fits within the visible width, the horizontal offset MUST be zero and horizontal navigation MUST not change the displayed output or vertical navigation state.

#### Scenario: User pans right through wide output

- **WHEN** the output pane contains a line wider than its visible content width
- **THEN** right-pan input advances the horizontal offset only until the final output column is visible at the right edge
- **AND** further right-pan input does not change the offset or display

#### Scenario: Output fits the viewport

- **WHEN** every output line fits within the visible content width
- **THEN** the horizontal offset is zero
- **AND** right-pan input leaves the output unchanged

#### Scenario: User pans left at the origin

- **WHEN** the horizontal offset is zero and the user provides left-pan input
- **THEN** the horizontal offset remains zero
- **AND** the vertical position remains unchanged

#### Scenario: Viewport or output width changes

- **WHEN** terminal resizing, enlarged-pane toggling, or new command output reduces the maximum valid horizontal offset
- **THEN** the system clamps the current horizontal offset to the new maximum before rendering

### Requirement: Horizontal overflow is indicated only when needed

The system MUST render a horizontal scrollbar in the output pane only when output is wider than the visible content area. The indicator MUST represent the visible portion and current horizontal offset of the widest output line. It MUST not reserve a row when no horizontal overflow exists.

#### Scenario: Wide output is displayed

- **WHEN** the widest output line exceeds the visible content width
- **THEN** the output pane displays a horizontal scrollbar at its bottom edge
- **AND** the scrollbar thumb position reflects the current horizontal offset

#### Scenario: Output has no horizontal overflow

- **WHEN** every output line fits within the visible content width
- **THEN** the output pane does not display a horizontal scrollbar
- **AND** the output content retains the row that would otherwise hold the scrollbar

### Requirement: Horizontal and vertical overflow coexist

The system MUST support horizontal and vertical scrollbars simultaneously when output exceeds both dimensions, without overlapping output content or either indicator.

#### Scenario: Output exceeds both dimensions

- **WHEN** output is both wider and taller than the visible content area
- **THEN** the output pane renders both scrollbar indicators
- **AND** each indicator remains within the output pane boundary

### Requirement: Horizontal navigation preserves vertical position

The system MUST change the visible columns without changing the currently visible output rows or the vertical scrollbar position.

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

### Requirement: Output formatting remains intact during panning

The system MUST preserve the output's visible text and formatting semantics, including styled text and wide Unicode characters, while changing only the displayed horizontal slice.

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
