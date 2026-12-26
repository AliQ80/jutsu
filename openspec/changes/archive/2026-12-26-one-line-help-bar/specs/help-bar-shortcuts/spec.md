# Spec Delta

## MODIFIED Requirements

### Requirement: Status badges remain in the help bar
The help bar SHALL display the working-directory badge, when space allows, and a jj status mark without version text, right-aligned and without adding a separate top status bar. The jj status mark SHALL be visible at every terminal width of 80 columns or more.

#### Scenario: Main interface is rendered
- **WHEN** the application renders its main interface with room for the whole bar
- **THEN** the working-directory badge and, after it, the jj status mark are right-aligned in the help bar

#### Scenario: Version text is not in the bar
- **WHEN** the help bar is rendered at any width
- **THEN** it contains neither the installed nor the supported jj version number
