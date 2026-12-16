# flag-focus-navigation Specification

## Purpose

This capability keeps keyboard and mouse focus aligned with the flags users can actually change, while continuing to show mandatory flags as locked-on context.

## Requirements

### Requirement: Only selectable flags receive focus

The FLAGS pane SHALL allow focus only on non-mandatory command flags.

#### Scenario: Entering a mixed FLAGS pane

- **WHEN** the current command has both mandatory and non-mandatory flags and the user enters the FLAGS pane
- **THEN** focus SHALL land on a non-mandatory flag

#### Scenario: Moving through mixed flags

- **WHEN** the user moves up or down within a FLAGS pane containing mandatory flags
- **THEN** focus SHALL skip every mandatory flag and land on a non-mandatory flag

#### Scenario: Wrapping through mixed flags

- **WHEN** movement reaches either end of the navigable flags
- **THEN** focus SHALL wrap to the opposite non-mandatory flag without stopping on a mandatory flag

### Requirement: All-mandatory FLAGS panes are not focusable

The FLAGS pane SHALL not receive focus when every command flag is mandatory or when the command has no non-mandatory flags.

#### Scenario: Horizontal entry with no selectable flags

- **WHEN** the user moves right toward the FLAGS pane and the current command has only mandatory flags
- **THEN** focus SHALL remain on the current composer pane instead of entering FLAGS

#### Scenario: Mouse entry with no selectable flags

- **WHEN** the user clicks the FLAGS pane and the current command has no non-mandatory flags
- **THEN** focus SHALL remain on the previous composer pane

### Requirement: Mandatory flags remain visible and locked

Mandatory flags SHALL remain visible in the FLAGS pane, retain their selected locked presentation, and SHALL NOT be toggled by navigation or selection input.

#### Scenario: Viewing mandatory flags beside selectable flags

- **WHEN** the FLAGS pane contains mandatory and non-mandatory flags
- **THEN** mandatory flags SHALL remain listed as locked-on entries while focus moves only among non-mandatory entries

#### Scenario: Restoring composer state on a mandatory index

- **WHEN** restoring saved composer state would place the cursor on a mandatory flag
- **THEN** the restored focus SHALL be normalized to a non-mandatory flag, or the FLAGS pane SHALL be unfocused when none exists
