## Purpose

Provides a clear command-composition layout by keeping editable inputs immediately below the composer while preserving all existing pane interactions.

## ADDED Requirements

### Requirement: Normal left-column pane order
In the normal, non-enlarged application view, the left column MUST render the composer first, the input pane second, and the docs pane third when inputs are present.

#### Scenario: Command has active inputs
- **WHEN** the application is displaying the normal composer view for a command with one or more active inputs
- **THEN** the input pane appears immediately below the composer and the docs pane appears below the input pane

#### Scenario: Command has no active inputs
- **WHEN** the application is displaying the normal composer view for a command with no active inputs
- **THEN** the composer remains at the top and the docs pane occupies the available docs position without an empty input pane

### Requirement: Preserve pane behavior after reordering
Reordering the panes MUST NOT change input editing, input focus navigation, required-input validation, docs scrolling, docs focus, or enlarged-docs behavior.

#### Scenario: Edit an input after layout change
- **WHEN** the user focuses an input pane field and types, navigates between fields, or leaves the input pane
- **THEN** the same field updates, focus transitions, and validation rules apply as before the layout change

#### Scenario: Focus and enlarge docs
- **WHEN** the user focuses or enlarges the docs pane in the normal view
- **THEN** docs focus, scrolling, content sizing, and enlarged-docs rendering continue to work without displaying the normal input pane in the enlarged view

### Requirement: Preserve vertical sizing allocation
The composer and input pane heights MUST remain based on their existing sizing rules, and the docs pane MUST absorb the remaining vertical space in the normal view.

#### Scenario: Resize or change active inputs
- **WHEN** the terminal is resized or the set of active inputs changes
- **THEN** the composer and input areas retain their existing sizing behavior and the docs area receives the remaining available height
