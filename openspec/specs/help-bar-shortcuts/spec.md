# help-bar-shortcuts Specification

## Purpose

Provides compact, context-aware shortcut guidance without redundant movement hints.

## Requirements

### Requirement: Composer help omits redundant movement hints
When a composer pane is focused, the help bar SHALL omit the `↑↓ navigate` and `←→ pane` shortcut hints while retaining the other applicable composer and contextual shortcut hints.

#### Scenario: Composer category pane is focused
- **WHEN** the categories, commands, subcommands, or flags pane has focus
- **THEN** the help bar does not display `↑↓ navigate` or `←→ pane`

#### Scenario: Contextual composer actions are available
- **WHEN** a composer pane has a recallable command, toggleable flag, or available inputs
- **THEN** the help bar continues to display the applicable recall, toggle, and inputs hints

### Requirement: Status badges remain in the help bar
The help bar SHALL continue to display the working-directory and jj-version status badges without adding a separate top status bar.

#### Scenario: Main interface is rendered
- **WHEN** the application renders its main interface
- **THEN** the working-directory and jj-version badges remain right-aligned in the help bar
