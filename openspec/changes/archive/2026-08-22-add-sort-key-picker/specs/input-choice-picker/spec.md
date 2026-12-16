## Purpose

Provide an efficient, discoverable way to choose finite structured command-input values while keeping the picker mechanism extensible for future input types.

## ADDED Requirements

### Requirement: Sort input picker activation

The system SHALL treat the `SORT_KEY` input as picker-only and SHALL open its choice picker when the user presses `;` while that input is focused.

#### Scenario: Open picker for sort input
- **WHEN** the focused input is a supported `--sort` input and the user presses `;`
- **THEN** the system opens the sort-key picker without inserting `;` into the input

#### Scenario: Sort input does not accept ordinary text
- **WHEN** the `SORT_KEY` input is focused and the user presses a character other than a picker control
- **THEN** the system SHALL NOT append that character as a manually entered sort value

### Requirement: Multi-key sort selection

The picker SHALL display the supported sort fields and allow the user to select multiple fields in priority order.

#### Scenario: Select multiple fields
- **WHEN** the user toggles two sort fields and confirms the picker
- **THEN** the input contains both fields in the order they were selected

#### Scenario: Selection order determines priority
- **WHEN** the user selects `author-date` before `name`
- **THEN** the generated sort value places `author-date` before `name`

#### Scenario: Display selection priority
- **WHEN** one or more sort fields are selected in the picker
- **THEN** each selected row displays its compact priority rank and direction

#### Scenario: Compact ranks after deselection
- **WHEN** a selected field is deselected
- **THEN** the remaining selected fields retain their relative order and are renumbered contiguously

#### Scenario: Re-select at lowest priority
- **WHEN** a deselected field is selected again
- **THEN** it is assigned the next lowest priority without changing the order of other selected fields

### Requirement: Sort direction cycling

Each sort field SHALL cycle through unselected, ascending, and descending states when the user presses Space on it.

#### Scenario: Toggle sort direction
- **WHEN** the user presses Space repeatedly on a sort field
- **THEN** its state changes from unselected to ascending, then descending, then unselected

#### Scenario: Encode descending direction
- **WHEN** a selected sort field is descending and the user confirms
- **THEN** the generated value adds a trailing `-` to that field

#### Scenario: Direction does not change priority
- **WHEN** the user changes a selected field between ascending and descending
- **THEN** its priority rank remains unchanged

### Requirement: Existing sort state

The picker SHALL initialize from the current known comma-separated sort value, including values restored through the existing command snapshot, and the registered sort catalog SHALL be the source of truth for selectable fields.

#### Scenario: Edit an existing sort value
- **WHEN** the input contains parseable sort fields and the user opens the picker
- **THEN** the corresponding fields and directions are shown as selected in their existing priority order

#### Scenario: Cancel picker changes
- **WHEN** the user opens the picker, changes selections, and presses Esc
- **THEN** the input value remains unchanged and focus returns to the input

### Requirement: Contextual help hints

The system SHALL show concise controls appropriate to the current sort-input context.

#### Scenario: Main help bar for sort input
- **WHEN** the `SORT_KEY` input is focused outside the picker
- **THEN** the main help bar includes `; picker`

#### Scenario: Picker help bar
- **WHEN** the sort picker is open
- **THEN** the modal help bar includes `Space toggle`, `Enter apply`, and `Esc cancel`

### Requirement: Future choice-provider compatibility

The picker mechanism SHALL support registering additional input choice providers without changing the picker interaction contract, while this change SHALL register only the `SORT_KEY` provider. Future providers MAY choose a different editing policy.

#### Scenario: Future provider remains unregistered
- **WHEN** the focused input uses an unregistered type such as a future `REVSET` or `TEMPLATE` provider
- **THEN** this change does not alter that input's existing behavior
