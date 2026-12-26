# help-bar-hint-order Specification

## Purpose

Provides a predictable, scannable keyboard-help presentation across every main focus context without changing the underlying key bindings.

## Requirements

### Requirement: Help hints SHALL use a consistent priority order

The help bar SHALL order visible hints by semantic priority: pane-specific actions first, copy or content actions second, forward progression (`command`) third, backward navigation (`compose`) fourth, and global actions (`global`, `about`, `quit`) last. Hints that do not apply to the focused context SHALL be omitted without disturbing the relative order of the remaining hints.

#### Scenario: Composer pane hint order

- **WHEN** focus is in a composer pane with no contextual hints active
- **THEN** the hints appear in this order: `d/D docs`, `o/O output`, `tab command`, `g global`, `? about`, `q quit`

#### Scenario: Output pane hint order

- **WHEN** focus is in the output pane
- **THEN** the hints appear in this order: `O enlarge`, `c copy`, `tab command`, `esc compose`, `g global`, `? about`, `q quit`

#### Scenario: Docs pane hint order

- **WHEN** focus is in the docs pane
- **THEN** the hints appear in this order: `D enlarge`, `c copy`, `tab command`, `esc compose`, `g global`, `? about`, `q quit`

#### Scenario: Command-bar hint order

- **WHEN** focus is in the command bar
- **THEN** the hints appear in this order: `enter execute`, `c copy`, `esc compose`, `g global`, `? about`, `q quit`

#### Scenario: Inputs pane hint order

- **WHEN** focus is in the inputs pane
- **THEN** the hints appear in this order: `enter next`, `tab command`, `esc compose`

### Requirement: Contextual hints SHALL be grouped after base hints

Contextual hints SHALL appear after the base hints and a visible separator. When multiple contextual hints are available, they SHALL appear in the stable order `i inputs`, `r recall`, `spc toggle`.

#### Scenario: Multiple contextual hints are available

- **WHEN** the focused composer state supports input focus, command recall, and flag toggling
- **THEN** the base hint sequence remains unchanged, followed by `| i inputs`, `r recall`, `spc toggle`

### Requirement: Advertised hints SHALL match pane capabilities

The help bar SHALL advertise `q quit` in every non-input main focus context, including the docs pane, because quitting is available there. The inputs pane SHALL omit `q quit` because `q` is available for text entry rather than application quit in that context.

#### Scenario: Quit is advertised in the docs pane

- **WHEN** focus is in the docs pane
- **THEN** the help bar includes `q quit`

#### Scenario: Quit is not advertised while editing inputs

- **WHEN** focus is in the inputs pane
- **THEN** the help bar does not include `q quit`
