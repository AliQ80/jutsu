# composer-layout Specification

## Purpose

Provides a clear command-composition layout by keeping editable inputs immediately below the composer while preserving all existing pane interactions.

## Requirements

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

### Requirement: Same-line boxed bar titles
The input bar SHALL display `INPUTS` in a left-hand title box and the command bar SHALL display `COMMAND` in a matching left-hand title box. Each title box SHALL share the bar's top and bottom borders and be separated from its content by a vertical divider. Titles SHALL use the existing pane-title typography. Adding titles MUST NOT increase either bar's height or change when the input pane is shown.

#### Scenario: Bars are displayed
- **WHEN** the normal view displays active inputs and a composed command
- **THEN** the input and command bars show their respective boxed titles beside their content, use equal title-box widths, and retain their previous height allocations

#### Scenario: No inputs are active
- **WHEN** the selected command has no active inputs
- **THEN** no empty input bar or standalone INPUTS title is displayed

#### Scenario: Command bar remains visible in enlarged views
- **WHEN** output or docs is enlarged
- **THEN** the command bar retains its boxed COMMAND title and its existing height allocation

### Requirement: Full-bar command centering
The final command SHALL be horizontally centered relative to the full command bar, within one terminal cell for rounding. The title box MUST NOT shift the command's center to the right. Commands requiring wrapping SHALL wrap within a region symmetric about the full bar's center and clear of the title box, divider, and outer borders.

#### Scenario: Short command
- **WHEN** the final command fits on one line
- **THEN** its displayed text is centered relative to the full bar rather than the remaining area beside the title

#### Scenario: Long command
- **WHEN** the final command requires multiple lines
- **THEN** the command wraps inside the symmetric safe region without overwriting the title or borders and without adding decorative title rows

### Requirement: Bar title state styling and content bounds
Bar title boxes SHALL follow the pane's focused and unfocused border styling. Input validation feedback SHALL apply to the title box as well as the input content border. Input fields SHALL fit the reduced content width without creating unintended wrapped rows.

#### Scenario: Focus changes
- **WHEN** focus enters or leaves the input or command bar
- **THEN** the title box and content border consistently reflect that bar's focus state

#### Scenario: Required input is missing
- **WHEN** existing required-input validation flashes the input bar red
- **THEN** the INPUTS box and content border both show the validation flash

#### Scenario: Edit or resize inputs
- **WHEN** an input is edited, scrolled horizontally, or resized with the terminal
- **THEN** its field stays inside the content area beside the title without expanding the bar through unintended wrapping
