# enlarged-pane-navigation Specification

## Purpose
Provide predictable keyboard navigation between enlarged panes, their normal views, and the composer without making users lose their current context.
## Requirements
### Requirement: Lowercase pane keys return to the normal enlarged pane

The application MUST treat lowercase `o` and `d` as transitions from an enlarged output or docs view to that pane's normal view, respectively.

#### Scenario: Return from enlarged output to normal output

- **WHEN** the output view is enlarged and the user presses lowercase `o`
- **THEN** the output remains focused, enlargement is cleared, and the normal output pane is displayed

#### Scenario: Return from enlarged docs to normal docs

- **WHEN** the docs view is enlarged and the user presses lowercase `d`
- **THEN** the docs pane remains focused, enlargement is cleared, and the normal docs pane is displayed

### Requirement: Uppercase pane keys return from enlarged views to the composer

The application MUST treat uppercase `O` and `D` as transitions from an enlarged output or docs view to the previously active composer pane.

#### Scenario: Exit enlarged output to composer

- **WHEN** the output view is enlarged and the user presses uppercase `O`
- **THEN** focus returns to the previously active composer pane and the output is no longer enlarged

#### Scenario: Exit enlarged docs to composer

- **WHEN** the docs view is enlarged and the user presses uppercase `D`
- **THEN** focus returns to the previously active composer pane and the docs view is no longer enlarged

### Requirement: Existing pane shortcuts remain unchanged outside enlarged views

The application MUST preserve the current behavior of lowercase and uppercase pane shortcuts when the relevant pane is not enlarged.

#### Scenario: Lowercase output shortcut from another normal pane

- **WHEN** the user presses lowercase `o` while focus is outside the inputs pane and no docs view is enlarged
- **THEN** focus moves to the normal output pane

#### Scenario: Lowercase docs shortcut from another normal pane

- **WHEN** the user presses lowercase `d` while no output view is enlarged and focus is outside the inputs pane
- **THEN** focus moves to the normal docs pane

