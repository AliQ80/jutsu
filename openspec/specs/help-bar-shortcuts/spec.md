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
The help bar SHALL display the working-directory badge, when space allows, and a jj status mark without version text, right-aligned and without adding a separate top status bar. The jj status mark SHALL be visible at every terminal width of 80 columns or more.

#### Scenario: Main interface is rendered
- **WHEN** the application renders its main interface with room for the whole bar
- **THEN** the working-directory badge and, after it, the jj status mark are right-aligned in the help bar

#### Scenario: Version text is not in the bar
- **WHEN** the help bar is rendered at any width
- **THEN** it contains neither the installed nor the supported jj version number
