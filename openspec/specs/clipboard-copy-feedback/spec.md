# clipboard-copy-feedback Specification

## Purpose

Provide dependable copy actions that place readable content on the system clipboard and accurately communicate whether copying succeeded or failed.

## Requirements

### Requirement: Copy actions SHALL report truthful results
When a user invokes copy from any supported pane, the application SHALL display success feedback only when the clipboard operation completes successfully. If the operation fails, the application SHALL not display success feedback and SHALL expose an actionable failure indication.

#### Scenario: Successful command-bar copy
- **WHEN** the user invokes copy from the command bar and the clipboard accepts the text
- **THEN** the application displays the existing success indication

#### Scenario: Failed copy
- **WHEN** the clipboard operation returns an error
- **THEN** the application does not display a success indication and reports that copying failed

### Requirement: Copied content SHALL be published as plain text
All copy actions SHALL publish their content using a UTF-8 plain-text MIME type that standard paste targets recognize, rather than relying on a generic binary MIME type.

#### Scenario: Paste copied documentation
- **WHEN** the user copies documentation and pastes into a text-capable application
- **THEN** the target recognizes the clipboard content as UTF-8 plain text and inserts the documentation

#### Scenario: Paste copied command or output
- **WHEN** the user copies a command or output and pastes into a text-capable application
- **THEN** the target recognizes the clipboard content as UTF-8 plain text and inserts the copied text

### Requirement: Docs copy SHALL contain readable documentation
Copying from the docs pane SHALL place the currently displayed documentation as readable plain text, without terminal styling or viewport-only decoration.

#### Scenario: Copy current docs
- **WHEN** the user invokes copy while focused on the docs pane
- **THEN** the clipboard contains the current documentation content in plain text, including meaningful headings, usage, arguments, and options

#### Scenario: Copy after navigation
- **WHEN** the user navigates to another command, subcommand, or flag and then invokes copy from the docs pane
- **THEN** the clipboard contains documentation for the newly selected item rather than stale content

### Requirement: Existing copy actions SHALL remain compatible
The change SHALL preserve copy shortcuts and content semantics for the output pane and command bar while applying the same truthful result handling to all copy sources.

#### Scenario: Copy output
- **WHEN** the user invokes copy from the output pane
- **THEN** the clipboard contains the output text without ANSI terminal escape sequences

#### Scenario: Copy command
- **WHEN** the user invokes copy from the command bar
- **THEN** the clipboard contains the composed command text using the existing command-bar representation
