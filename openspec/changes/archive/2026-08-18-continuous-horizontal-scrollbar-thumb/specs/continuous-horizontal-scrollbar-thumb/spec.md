# continuous-horizontal-scrollbar-thumb Specification

## Purpose

Make the horizontal output scrollbar thumb appear as one continuous bar while preserving the original vertical scrollbar, tracks, and all scrolling behavior.

## ADDED Requirements

### Requirement: Existing vertical scrollbar presentation is preserved

When the output has vertical overflow, the vertical scrollbar MUST retain its `│` track and render its proportional thumb cells with the original `█` glyph.

#### Scenario: Output is vertically scrollable

- **WHEN** output contains more lines than the visible output height
- **THEN** the vertical track remains rendered with `│`
- **AND** the vertical thumb uses `█`
- **AND** thumb size and position continue to represent visible content and vertical offset

### Requirement: Horizontal thumb is continuous

When the output has horizontal overflow, the horizontal scrollbar MUST retain its `─` track and render its proportional thumb cells with the `▬` horizontal rectangle glyph so adjacent thumb cells form a visually continuous bar.

#### Scenario: Output is horizontally scrollable

- **WHEN** an output line is wider than the visible output width
- **THEN** the horizontal track remains rendered with `─`
- **AND** the thumb uses `▬`
- **AND** adjacent thumb cells have no intentional separator or gap
- **AND** thumb size and position continue to represent visible content and horizontal offset

### Requirement: Existing scrollbar behavior is preserved

Changing the horizontal thumb glyph MUST NOT change the `│` and `─` tracks, vertical `█` thumb, scrollbar dimensions, overflow detection, offset bounds, proportional sizing, or combined-axis layout.

#### Scenario: Output exceeds both dimensions

- **WHEN** output exceeds both visible width and visible height
- **THEN** the horizontal thumb uses `▬`
- **AND** the vertical thumb uses `█`
- **AND** both indicators remain within the established output-pane layout
