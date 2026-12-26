# help-bar-pane-hints Specification

## Purpose

Provide concise, pane-specific help-bar content so users see only the most useful contextual hints while working in the TUI.

## Requirements

### Requirement: Docs help bar omits scrolling guidance

When the docs pane is focused, the help bar MUST omit the scroll hint while retaining the other applicable docs-pane hints.

#### Scenario: Docs pane help bar is rendered

- **WHEN** focus is on the docs pane
- **THEN** the help bar does not display the `scroll` hint
- **AND** the docs, enlarge, copy, command, compose, global, and about hints remain available when applicable

### Requirement: Output help bar omits viewport movement guidance

When the output pane is focused, the help bar MUST omit both the scroll and pan hints while retaining the other applicable output-pane hints.

#### Scenario: Output pane help bar is rendered

- **WHEN** focus is on the output pane
- **THEN** the help bar does not display the `scroll` or `pan` hints
- **AND** the enlarge, copy, compose, command, global, about, and quit hints remain available when applicable

### Requirement: Input help bar omits row navigation guidance

When the input pane is focused, the help bar MUST omit the navigate hint while retaining the remaining input-pane hints.

#### Scenario: Input pane help bar is rendered

- **WHEN** focus is on the input pane
- **THEN** the help bar does not display the `navigate` hint
- **AND** the next, command, and compose hints remain available
