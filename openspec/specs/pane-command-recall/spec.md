# pane-command-recall Specification

## Purpose
Provide a consistent keyboard path for restoring the last executed command from every navigation pane while preserving ordinary text entry in the input pane.
## Requirements
### Requirement: Recall is available from eligible navigation panes

The application SHALL allow users to press `r` to recall the last executed command when focus is on a composer, output, docs, or command-bar pane and a previous command exists.

#### Scenario: Recall from the output pane
- **WHEN** the user focuses the output pane and presses `r` after executing a command
- **THEN** the application restores the saved command selection, flags, inputs, and composer focus

#### Scenario: Recall from the docs pane
- **WHEN** the user focuses the docs pane and presses `r` after executing a command
- **THEN** the application restores the saved command state and returns focus to the saved composer pane

#### Scenario: Recall from enlarged output
- **WHEN** the user focuses the enlarged output pane and presses `r` after executing a command
- **THEN** the application restores the saved command state, closes the enlarged output view, and returns focus to the saved composer pane

#### Scenario: Recall from enlarged docs
- **WHEN** the user focuses the enlarged docs pane and presses `r` after executing a command
- **THEN** the application restores the saved command state, closes the enlarged docs view, and returns focus to the saved composer pane

#### Scenario: Recall from the command bar
- **WHEN** the user focuses the command bar and presses `r` after executing a command
- **THEN** the application restores the saved command state instead of executing or editing the current command

#### Scenario: Recall with no previous command
- **WHEN** the user presses `r` from an eligible navigation pane before any command has been executed
- **THEN** the application leaves the current state unchanged

### Requirement: Input text entry takes precedence over recall

The application SHALL NOT treat `r` as a recall shortcut while the input pane is focused, so users can type the character into active inputs.

#### Scenario: Type r in an input
- **WHEN** the user focuses an input field and presses `r`
- **THEN** the input receives `r` as ordinary text and the saved command is not restored

### Requirement: Recall help is contextual

The help bar SHALL show `r recall` when a previous command exists and focus is on an eligible navigation pane, and SHALL omit that hint while focus is on the input pane.

#### Scenario: Help hint on eligible panes
- **WHEN** a previous command exists and focus is on a composer, output, docs, or command-bar pane
- **THEN** the help bar includes the `r recall` hint

#### Scenario: Help hint omitted for inputs
- **WHEN** a previous command exists and focus is on the input pane
- **THEN** the help bar does not include the `r recall` hint

