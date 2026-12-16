# output-horizontal-panning Specification

## Purpose

Keep output-pane horizontal navigation within available command output and make horizontal overflow visible.

## ADDED Requirements

### Requirement: Horizontal pan is bounded by output width

The system MUST limit the output pane's horizontal offset to the range from zero through the difference between the widest output line and the visible output width. When output fits within the visible width, the horizontal offset MUST be zero and right-pan input MUST not change the displayed output.

#### Scenario: User pans right through wide output

- **WHEN** the output pane contains a line wider than its visible content width
- **THEN** right-pan input advances the horizontal offset only until the final output column is visible at the right edge
- **AND** further right-pan input does not change the offset or display

#### Scenario: Output fits the viewport

- **WHEN** every output line fits within the visible content width
- **THEN** the horizontal offset is zero
- **AND** right-pan input leaves the output unchanged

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
